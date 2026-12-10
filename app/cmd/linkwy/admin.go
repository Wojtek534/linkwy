package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/term"

	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

type operatorPrompt func(string) (string, error)

// admin takes all input from a private terminal and never accepts credentials as arguments.
func admin(ctx context.Context) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("linkwy admin requires an interactive terminal")
	}
	prompt := func(label string) (string, error) {
		fmt.Fprint(os.Stderr, label, ": ")
		value, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", fmt.Errorf("reading the terminal: %w", err)
		}
		defer clear(value)
		return string(value), nil
	}
	return runAdmin(ctx, prompt, os.Stderr)
}

// runAdmin opens only the database. Recovery also works while the server is stopped.
func runAdmin(ctx context.Context, prompt operatorPrompt, out io.Writer) (err error) {
	c, err := config.Load()
	if err != nil {
		return err
	}
	if c.Edition != domain.EditionServer {
		return errors.New("linkwy admin is available only in the server edition")
	}
	dir, err := c.DataDir()
	if err != nil {
		return err
	}
	db, err := services.OpenDatabase(ctx, dir, migrations.Files)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	accounts := services.NewOperatorAccounts(db.DB)
	open, err := accounts.SetupOpen(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Terminal input is hidden.")
	var id uuid.UUID
	var action string
	if open {
		action = "create"
		fmt.Fprintln(out, "Create the first administrator.")
		name, err := prompt("Name")
		if err != nil {
			return err
		}
		email, err := prompt("Email")
		if err != nil {
			return err
		}
		password, err := confirmedPassword(prompt)
		if err != nil {
			return err
		}
		id, err = accounts.CreateFirst(ctx, name, email, password)
		if err != nil {
			return err
		}
	} else {
		action, err = prompt("Recover an administrator. Type password or factor")
		if err != nil {
			return err
		}
		action = strings.TrimSpace(action)
		if action != "password" && action != "factor" {
			return errors.New("select password or factor")
		}
		email, err := prompt("Administrator email")
		if err != nil {
			return err
		}
		if action == "password" {
			password, readErr := confirmedPassword(prompt)
			if readErr != nil {
				return readErr
			}
			id, err = accounts.ResetPassword(ctx, email, password)
		} else {
			confirm, readErr := prompt("Type RESET to remove the authenticator and its recovery codes")
			if readErr != nil {
				return readErr
			}
			if confirm != "RESET" {
				return errors.New("factor reset cancelled")
			}
			id, err = accounts.ResetFactor(ctx, email)
		}
		if err != nil {
			return err
		}
	}
	logx.New(out, logx.FormatJSON, slog.LevelInfo).Info("operator account action", "actor", "local operator", "source", "terminal", "action", action, "user", id, "outcome", "success")
	switch action {
	case "create":
		fmt.Fprintln(out, "Administrator created. First-admin setup is closed.")
	case "password":
		fmt.Fprintln(out, "Password reset. Existing sessions have ended.")
	case "factor":
		fmt.Fprintln(out, "Authenticator and recovery codes removed. Existing sessions have ended. Enrol a new authenticator to enter the app.")
	}
	return nil
}

func confirmedPassword(prompt operatorPrompt) (string, error) {
	password, err := prompt("New password (at least 15 characters)")
	if err != nil {
		return "", err
	}
	again, err := prompt("Confirm password")
	if err != nil {
		return "", err
	}
	if password != again {
		return "", errors.New("the passwords do not match")
	}
	return password, nil
}
