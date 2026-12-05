package adapter

import (
	"context"

	"github.com/wojtek534/linkwy/app/ent"
)

// UserSettingRepository is what handlers and services may ask of a user's own switches and keys.
type UserSettingRepository interface {
	// GetUserSetting returns the user's settings, made with their defaults where the user has none yet.
	GetUserSetting(ctx context.Context, userID int) (*ent.UserSetting, error)
	// SetBackupDir keeps the desktop’s checked backup folder; empty disables backups.
	SetBackupDir(ctx context.Context, userID int, dir string) error
	// SetIconService says whether an icon may be asked of the icon service where a site gives none.
	SetIconService(ctx context.Context, userID int, use bool) error
	// SetSafeBrowsingKey keeps the user's Safe Browsing key as it was sealed; an empty one takes the key away.
	SetSafeBrowsingKey(ctx context.Context, userID int, sealed []byte) error
}
