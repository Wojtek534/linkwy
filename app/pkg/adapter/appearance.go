package adapter

import (
	"context"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// AppearanceRepository is what handlers and services may ask of how a user made Linkwy look.
type AppearanceRepository interface {
	// GetAppearance returns the user's appearance, made with its defaults where the user has none yet.
	GetAppearance(ctx context.Context, userID int) (*ent.UserAppearance, error)
	// SetMode keeps whether the interface shows light, dark or as the system does.
	SetMode(ctx context.Context, userID int, mode domain.AppearanceMode) error
	// SetTheme keeps the theme's name; the caller has found the theme.
	SetTheme(ctx context.Context, userID int, name string) error
	// SetQuick keeps the quick settings; a zero value clears them all.
	SetQuick(ctx context.Context, userID int, params domain.AppearanceParams) error
	// SetNote keeps a note's display settings; a zero value returns all four to their starts.
	SetNote(ctx context.Context, userID int, display domain.NoteDisplay) error
	// SetSnippets keeps the snippets switched on, by file name, in the order they load.
	SetSnippets(ctx context.Context, userID int, names []string) error
	// SetIconPack keeps the icon pack's name; the caller has found the pack.
	SetIconPack(ctx context.Context, userID int, name string) error
}
