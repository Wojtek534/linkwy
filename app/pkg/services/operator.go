package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

var (
	// ErrSetupClosed reports a database that has already had an account.
	ErrSetupClosed = errors.New("first-admin setup is closed")
	// ErrOperatorAccount reports that the requested address does not identify one active admin.
	ErrOperatorAccount = errors.New("no unique active server administrator has that email")
)

// CredentialFieldError is safe to show beside the input that needs correcting.
type CredentialFieldError struct {
	Field   string
	Message string
}

func (e *CredentialFieldError) Error() string { return e.Message }

// OperatorAccounts owns server bootstrap and recovery on the installation database.
type OperatorAccounts struct{ db *sql.DB }

// NewOperatorAccounts binds the host's account operations to one database.
func NewOperatorAccounts(db *sql.DB) *OperatorAccounts { return &OperatorAccounts{db: db} }

// The users table uses AUTOINCREMENT. Its high-water mark persists across removal of all users.
const unusedInstallation = `NOT EXISTS (SELECT 1 FROM users)
	AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name='users' AND seq>0)`

// SetupOpen reports whether to offer setup. The creation statement independently checks the same predicate.
func (a *OperatorAccounts) SetupOpen(ctx context.Context) (bool, error) {
	var open bool
	err := a.db.QueryRowContext(ctx, "SELECT "+unusedInstallation).Scan(&open)
	if err != nil {
		return false, fmt.Errorf("reading first-admin setup state: %w", err)
	}
	return open, nil
}

// AccountEmail normalizes and validates a server account address.
func AccountEmail(input string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(input))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 || email == domain.LocalUserEmail {
		return "", &CredentialFieldError{Field: "email", Message: "Enter a server account email address."}
	}
	return email, nil
}

// HashAccountPassword enforces the password policy on a new permanent credential.
func HashAccountPassword(password string) (string, error) {
	hash, err := newPasswordHash(password)
	if errors.Is(err, errPasswordLength) || errors.Is(err, errCommonPassword) {
		return "", &CredentialFieldError{Field: "password", Message: err.Error()}
	}
	return hash, err
}

// CreateFirst spends the empty installation in a single conditional insert shared by the web and CLI.
func (a *OperatorAccounts) CreateFirst(ctx context.Context, name, email, password string) (uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return uuid.Nil, &CredentialFieldError{Field: "name", Message: "Enter a name of at most 100 UTF-8 bytes."}
	}
	email, err := AccountEmail(email)
	if err != nil {
		return uuid.Nil, err
	}
	hash, err := HashAccountPassword(password)
	if err != nil {
		return uuid.Nil, err
	}
	id, now := uuid.New(), time.Now().UTC()
	const insert = `INSERT INTO users(uuid, created_at, updated_at, name, email, password, user_role)
		SELECT ?, ?, ?, ?, ?, ?, ? WHERE ` + unusedInstallation + ` RETURNING uuid`
	err = a.db.QueryRowContext(ctx, insert, id, now, now, name, email, hash, domain.UserRoleAdmin).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrSetupClosed
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("creating first admin: %w", err)
	}
	return id, nil
}

// ResetPassword installs a permanent operator password and unlocks password sign-in.
func (a *OperatorAccounts) ResetPassword(ctx context.Context, email, password string) (uuid.UUID, error) {
	hash, err := HashAccountPassword(password)
	if err != nil {
		return uuid.Nil, err
	}
	return a.recover(ctx, email, hash)
}

// ResetFactor clears the factor and its recovery codes, requiring the admin to enrol again.
func (a *OperatorAccounts) ResetFactor(ctx context.Context, email string) (uuid.UUID, error) {
	return a.recover(ctx, email, "")
}

// recover serializes account checks, the credential change and session revocation in one immediate transaction.
func (a *OperatorAccounts) recover(ctx context.Context, email, hash string) (uuid.UUID, error) {
	email, err := AccountEmail(email)
	if err != nil {
		return uuid.Nil, err
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, fmt.Errorf("starting operator recovery: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // a committed transaction is already closed
	var id int
	var account uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id, uuid FROM users WHERE email=? COLLATE NOCASE
		AND is_active AND user_role=? AND (SELECT count(*) FROM users WHERE email=? COLLATE NOCASE)=1`, email, domain.UserRoleAdmin, email).Scan(&id, &account)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrOperatorAccount
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("reading operator account: %w", err)
	}
	now := time.Now().UTC()
	if hash != "" {
		_, err = tx.ExecContext(ctx, `UPDATE users SET password=?, failed_sign_ins=0, last_failed_sign_in_at=NULL,
			must_change_password=false, updated_at=? WHERE id=?`, hash, now, id)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE users SET second_factor_secret=NULL, second_factor_confirmed_at=NULL, second_factor_last_step=-1,
			updated_at=? WHERE id=?`, now, id)
		if err == nil {
			_, err = tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id=?`, id)
		}
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("changing operator credentials: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id=?`, id); err != nil {
		return uuid.Nil, fmt.Errorf("revoking operator sessions: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return uuid.Nil, fmt.Errorf("committing operator recovery: %w", err)
	}
	return account, nil
}
