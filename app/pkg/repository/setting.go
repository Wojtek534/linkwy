package repository

import (
	"context"
	"fmt"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/usersetting"
)

// UserSettingRepository reads and writes a user's own switches and keys through Ent.
type UserSettingRepository struct {
	orm *ent.Client
}

// NewUserSettingRepository returns a UserSettingRepository on the given client.
func NewUserSettingRepository(orm *ent.Client) *UserSettingRepository {
	return &UserSettingRepository{orm: orm}
}

// GetUserSetting returns the user's settings. A user who has set nothing yet is given the row of defaults here.
func (r *UserSettingRepository) GetUserSetting(ctx context.Context, userID int) (*ent.UserSetting, error) {
	setting, err := r.orm.UserSetting.Query().Where(usersetting.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		setting, err = r.orm.UserSetting.Create().SetUserID(userID).Save(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("getting the settings of user %d: %w", userID, err)
	}
	return setting, nil
}

// SetIconService says whether an icon may be asked of the icon service where a site gives none.
func (r *UserSettingRepository) SetIconService(ctx context.Context, userID int, use bool) error {
	setting, err := r.GetUserSetting(ctx, userID)
	if err != nil {
		return err
	}
	if err := r.orm.UserSetting.UpdateOne(setting).SetUseIconService(use).Exec(ctx); err != nil {
		return fmt.Errorf("setting the icon service of user %d: %w", userID, err)
	}
	return nil
}

// SetSafeBrowsingKey keeps the user's Safe Browsing key as it was sealed; an empty one takes the key away.
func (r *UserSettingRepository) SetSafeBrowsingKey(ctx context.Context, userID int, sealed []byte) error {
	setting, err := r.GetUserSetting(ctx, userID)
	if err != nil {
		return err
	}
	update := r.orm.UserSetting.UpdateOne(setting)
	if len(sealed) == 0 {
		update.ClearSafeBrowsingKey()
	} else {
		update.SetSafeBrowsingKey(sealed)
	}
	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf("setting the Safe Browsing key of user %d: %w", userID, err)
	}
	return nil
}

// SetBackupDir keeps the desktop's checked backup folder; empty disables backups.
func (r *UserSettingRepository) SetBackupDir(ctx context.Context, userID int, dir string) error {
	setting, err := r.GetUserSetting(ctx, userID)
	if err != nil {
		return err
	}
	if err := r.orm.UserSetting.UpdateOne(setting).SetBackupDir(dir).Exec(ctx); err != nil {
		return fmt.Errorf("setting the backup folder of user %d: %w", userID, err)
	}
	return nil
}
