package services

import (
	"context"
	"fmt"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// EnsureLocalUser returns the desktop's one user, making it on the first start. It is a user like any other —
// every row has its owner in either edition — and its own admin; it has no password, since nobody signs in.
func EnsureLocalUser(ctx context.Context, orm *ent.Client) (*ent.User, error) {
	local, err := orm.User.Query().Where(user.Email(domain.LocalUserEmail)).Only(ctx)
	if err == nil {
		return local, nil
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("finding the local user: %w", err)
	}
	// The address is unique, so of two starts at once only one makes the user; the other finds it on its next try.
	local, err = orm.User.Create().
		SetEmail(domain.LocalUserEmail).
		SetUserRole(domain.UserRoleAdmin).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("making the local user: %w", err)
	}
	return local, nil
}
