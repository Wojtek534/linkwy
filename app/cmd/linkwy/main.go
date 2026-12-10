// Package main is the linkwy command: the program that serves Linkwy and runs its own commands.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/handlers"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// version is the build's version: a release build sets it through the linker, any other build keeps "dev".
var version = "dev"

const (
	usage = "usage: linkwy [serve | health | version | admin | backup {file} | restore {file}]"

	healthTimeout = 3 * time.Second // how long health waits for the running program's answer
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}

// command is one of the program's commands: how many words it takes after its name, and what it does.
type command struct {
	arguments int
	run       func(ctx context.Context, arguments []string) error
}

// run carries out the command the arguments name and returns the program's exit code: 0 when it went well,
// 1 when the program could not start, stopped on an error or does not answer, 2 when the arguments name no
// command or give one more or fewer words than it takes.
func run(ctx context.Context, args []string) int {
	commands := map[string]command{
		"admin":   {run: func(ctx context.Context, _ []string) error { return admin(ctx) }},
		"serve":   {run: func(ctx context.Context, _ []string) error { return serve(ctx) }},
		"health":  {run: func(ctx context.Context, _ []string) error { return health(ctx) }},
		"version": {run: func(ctx context.Context, _ []string) error { return printVersion(ctx) }},
		"backup":  {arguments: 1, run: func(ctx context.Context, arguments []string) error { return backup(ctx, arguments[0]) }},
		"restore": {arguments: 1, run: func(ctx context.Context, arguments []string) error { return restore(ctx, arguments[0]) }},
	}
	name, rest := "serve", args
	if len(args) > 0 {
		name, rest = args[0], args[1:]
	}
	chosen, known := commands[name]
	if !known || len(rest) != chosen.arguments {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := chosen.run(ctx, rest); err != nil {
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		return 1
	}
	return 0
}

// backup copies the whole database to the file named, while the server may be running: every account's
// library as one moment had it. The encryption key is no part of the copy.
func backup(ctx context.Context, path string) error {
	c, err := config.Load()
	if err != nil {
		return err
	}
	dir, err := c.DataDir()
	if err != nil {
		return err
	}
	if err := services.CopyDatabase(ctx, dir, path); err != nil {
		return err
	}
	fmt.Println("linkwy: the database is copied to", path)
	fmt.Println("linkwy: the encryption key, linkwy.key, is not in the copy. Keep a copy of it too, apart from this one: without it the keys Linkwy stores cannot be read.")
	return nil
}

// restore puts the file named in the database's place. It refuses while a Linkwy answers on the port the
// settings name, a file that is no Linkwy database and one a newer Linkwy wrote; the database that stood
// is set aside beside it, never removed.
func restore(ctx context.Context, path string) error {
	c, err := config.Load()
	if err != nil {
		return err
	}
	if health(ctx) == nil {
		return fmt.Errorf("a Linkwy answers on port %d: stop it, then restore", c.Port())
	}
	dir, err := c.DataDir()
	if err != nil {
		return err
	}
	aside, err := services.RestoreDatabase(ctx, dir, path, migrations.Files, time.Now())
	if err != nil {
		return err
	}
	fmt.Println("linkwy: the database is restored from", path)
	if aside != "" {
		fmt.Println("linkwy: the database that stood is set aside as", aside)
	}
	fmt.Println("linkwy: what was sealed with another linkwy.key than this folder's cannot be read: put that key back too.")
	return nil
}

// printVersion prints the build's version.
func printVersion(context.Context) error {
	fmt.Println("linkwy", version)
	return nil
}

// serve answers requests until the program is told to stop or the server fails, then closes what it opened.
func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Edition == domain.EditionDesktop && (version != "dev" || cfg.Port() != 8456 || cfg.Data.Dir == "") {
		return errors.New("use the Linkwy desktop app, or make run with a development data folder on port 8456")
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := server.Start(ctx, version)
	if err != nil {
		return err
	}
	select {
	case err = <-s.Failed():
	case <-ctx.Done():
	}
	return errors.Join(err, s.Stop(ctx))
}

// health asks the Linkwy running on this computer whether it answers, on the port the settings name; it is
// what a container's health check runs, in an image that holds no other program to ask with.
func health(ctx context.Context) error {
	c, err := config.Load()
	if err != nil {
		return err
	}
	address := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(c.Port())) + handlers.PathUp
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return fmt.Errorf("asking %s: %w", address, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("asking %s: %w", address, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("asking %s: it answered %d", address, response.StatusCode)
	}
	return nil
}
