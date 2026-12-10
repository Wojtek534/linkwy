package repository

import (
	"context"
	"fmt"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/user"
)

// UserRepository reads and clears a user's first-run flag.
type UserRepository struct{ orm *ent.Client }

// NewUserRepository returns the user store on the given client.
func NewUserRepository(orm *ent.Client) *UserRepository { return &UserRepository{orm: orm} }

// NeedsFirstRun reads persisted state rather than a desktop session's original user snapshot.
func (r *UserRepository) NeedsFirstRun(ctx context.Context, userID int) (bool, error) {
	record, err := r.orm.User.Query().Where(user.ID(userID)).Only(ctx)
	if err != nil {
		return false, fmt.Errorf("reading first-run flag: %w", err)
	}
	return record.IsFirstLogin, nil
}

// EndFirstRun idempotently clears the flag for the given user alone.
func (r *UserRepository) EndFirstRun(ctx context.Context, userID int) error {
	n, err := r.orm.User.Update().Where(user.ID(userID)).SetIsFirstLogin(false).Save(ctx)
	if err != nil {
		return fmt.Errorf("ending first run: %w", err)
	}
	if n != 1 {
		return &ent.NotFoundError{}
	}
	return nil
}

// ProfileName reads the current name, including changes made since the desktop started.
func (r *UserRepository) ProfileName(ctx context.Context, owner int) (string, error) {
	record, err := r.orm.User.Query().Where(user.ID(owner)).Select(user.FieldName).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("reading the account name: %w", err)
	}
	return record.Name, nil
}

// SetProfileName changes only the named owner's profile.
func (r *UserRepository) SetProfileName(ctx context.Context, owner int, name string) error {
	if err := r.orm.User.UpdateOneID(owner).SetName(name).Exec(ctx); err != nil {
		return fmt.Errorf("saving the account name: %w", err)
	}
	return nil
}
