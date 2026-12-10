package services

import (
	"context"
	"errors"
	"time"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/apikey"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// LastEnrolledAdmin reports whether removing this active admin would leave no enrolled administrator.
func LastEnrolledAdmin(ctx context.Context, db *ent.Client, u *ent.User) (bool, error) {
	if u.UserRole != domain.UserRoleAdmin || !u.IsActive {
		return false, nil
	}
	other, err := db.User.Query().Where(user.IDNEQ(u.ID), user.UserRoleEQ(domain.UserRoleAdmin), user.IsActive(true), user.SecondFactorConfirmedAtNotNil(), user.SecondFactorSecretNEQ([]byte{}), user.MustEnrolFactor(false), user.EmailNEQ(domain.LocalUserEmail)).Exist(ctx)
	return !other, err
}

// DeactivateAccount ends access in the caller's write transaction. The 30-day clock starts here.
func DeactivateAccount(ctx context.Context, db *ent.Client, u *ent.User, now time.Time) error {
	last, err := LastEnrolledAdmin(ctx, db, u)
	if err != nil {
		return err
	}
	if last {
		return domain.NewAuthorizationError("Another active administrator must enrol an authenticator first.")
	}
	if err := db.User.UpdateOneID(u.ID).SetIsActive(false).SetDeactivatedAt(now.UTC()).ClearScheduledDeletionAt().Exec(ctx); err != nil {
		return err
	}
	if err := db.APIKey.Update().Where(apikey.UserID(u.ID), apikey.StatusEQ(domain.APIKeyStatusActive)).SetStatus(domain.APIKeyStatusRevoked).SetRevokedAt(now.UTC()).Exec(ctx); err != nil {
		return err
	}
	_, err = db.Session.Delete().Where(session.UserID(u.ID)).Exec(ctx)
	return err
}

// SetAccountDeletion records or cancels an active account's seven-day notice under the caller's write lock.
func SetAccountDeletion(ctx context.Context, db *ent.Client, u *ent.User, cancel bool, now time.Time) error {
	if !u.IsActive {
		return domain.NewAuthorizationError("This account is deactivated.")
	}
	if cancel {
		if u.ScheduledDeletionAt == nil {
			return nil
		}
		if !now.Before(*u.ScheduledDeletionAt) {
			return domain.NewValidationError("The cancellation period has ended.")
		}
		return db.User.UpdateOneID(u.ID).ClearScheduledDeletionAt().Exec(ctx)
	}
	last, err := LastEnrolledAdmin(ctx, db, u)
	if err != nil {
		return err
	}
	if last {
		return domain.NewAuthorizationError("Another active administrator must enrol an authenticator first.")
	}
	if u.ScheduledDeletionAt != nil {
		return nil
	}
	return db.User.UpdateOneID(u.ID).SetScheduledDeletionAt(now.UTC().AddDate(0, 0, 7)).Exec(ctx)
}

// RunAccountRetention catches up all due accounts, retaining the actual deactivation instant across retries.
func (c *Container) RunAccountRetention(ctx context.Context, now time.Time) error {
	if c.Config.Edition != domain.EditionServer {
		return nil
	}
	now = now.UTC()
	ids, err := c.ORM.User.Query().Where(user.Or(user.And(user.IsActive(true), user.ScheduledDeletionAtLTE(now)), user.And(user.IsActive(false), user.DeactivatedAtLTE(now.AddDate(0, 0, -30))))).IDs(ctx)
	if err != nil {
		return err
	}
	var failed error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return errors.Join(failed, err)
		}
		failed = errors.Join(failed, c.retainAccount(ctx, id, now))
	}
	return failed
}

func (c *Container) retainAccount(ctx context.Context, id int, now time.Time) error {
	unlock, err := c.Backups.lockAccount(ctx, id)
	if err != nil {
		return err
	}
	defer unlock()
	tx, err := c.ORM.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	db := tx.Client()
	u, err := db.User.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var event string
	switch {
	case u.IsActive && u.ScheduledDeletionAt != nil && !u.ScheduledDeletionAt.After(now):
		last, err := LastEnrolledAdmin(ctx, db, u)
		if err != nil {
			return err
		}
		if last {
			event = "deletion cancelled to retain the last administrator"
			if err = db.User.UpdateOneID(id).ClearScheduledDeletionAt().Exec(ctx); err != nil {
				return err
			}
		} else {
			event = "scheduled account deactivated"
			if err = DeactivateAccount(ctx, db, u, now); err != nil {
				return err
			}
		}
	case !u.IsActive && u.DeactivatedAt != nil && !u.DeactivatedAt.After(now.AddDate(0, 0, -30)):
		event = "account data purged"
		if err := c.purgeAccount(ctx, db, u); err != nil {
			return err
		}
	default:
		return nil
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	logx.Info("account retention", "event", event, "actor", "scheduler", "account", u.UUID)
	return nil
}
