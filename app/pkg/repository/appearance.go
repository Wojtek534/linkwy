package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/userappearance"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// The refusals of a write to a user's appearance.
var (
	// ErrAppearanceMode says the mode is none of the three.
	ErrAppearanceMode = errors.New("the mode is system, light or dark")
	// ErrAppearanceValue says a theme's, a snippet's or a pack's name is empty or longer than the schema keeps.
	ErrAppearanceValue = errors.New("the name is empty or longer than 150 bytes")
	// ErrAppearanceSnippets says more snippets are switched on than one user may have.
	ErrAppearanceSnippets = errors.New("at most 50 snippets can be switched on")
)

// AppearanceRepository reads and writes how a user made Linkwy look through Ent.
type AppearanceRepository struct {
	orm *ent.Client
}

// NewAppearanceRepository returns an AppearanceRepository on the given client.
func NewAppearanceRepository(orm *ent.Client) *AppearanceRepository {
	return &AppearanceRepository{orm: orm}
}

// GetAppearance returns the user's appearance. A user who has set nothing yet is given the row of defaults here.
func (r *AppearanceRepository) GetAppearance(ctx context.Context, userID int) (*ent.UserAppearance, error) {
	appearance, err := r.orm.UserAppearance.Query().Where(userappearance.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		appearance, err = r.orm.UserAppearance.Create().SetUserID(userID).Save(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("getting the appearance of user %d: %w", userID, err)
	}
	return appearance, nil
}

// SetMode keeps whether the interface shows light, dark or as the system does.
func (r *AppearanceRepository) SetMode(ctx context.Context, userID int, mode domain.AppearanceMode) error {
	if !mode.IsValid() {
		return ErrAppearanceMode
	}
	return r.update(ctx, userID, "mode", func(update *ent.UserAppearanceUpdateOne) {
		update.SetMode(mode)
	})
}

// SetTheme keeps the theme's name.
func (r *AppearanceRepository) SetTheme(ctx context.Context, userID int, name string) error {
	if name == "" || len(name) > domain.AppearanceNameMax {
		return ErrAppearanceValue
	}
	return r.update(ctx, userID, "theme", func(update *ent.UserAppearanceUpdateOne) {
		update.SetTheme(name)
	})
}

// SetQuick keeps the quick settings, each checked first; an empty one is cleared.
func (r *AppearanceRepository) SetQuick(ctx context.Context, userID int, params domain.AppearanceParams) error {
	if err := params.Validate(); err != nil {
		return fmt.Errorf("checking the quick settings of user %d: %w", userID, err)
	}
	return r.update(ctx, userID, "quick settings", func(update *ent.UserAppearanceUpdateOne) {
		update.SetAccentColor(params.AccentColor).
			SetFontInterface(params.FontInterface).
			SetFontText(params.FontText).
			SetFontMonospace(params.FontMonospace)
		if params.FontSize == 0 {
			update.ClearFontSize()
		} else {
			update.SetFontSize(params.FontSize)
		}
	})
}

// SetNote keeps a note's display settings, each checked first; one at its start is cleared, so a column holds
// nothing for its start and a reset clears all four.
func (r *AppearanceRepository) SetNote(ctx context.Context, userID int, display domain.NoteDisplay) error {
	if err := display.Validate(); err != nil {
		return fmt.Errorf("checking the note display of user %d: %w", userID, err)
	}
	return r.update(ctx, userID, "note display", func(update *ent.UserAppearanceUpdateOne) {
		if display.Width == domain.NoteWidthNormal {
			update.ClearNoteWidth()
		} else {
			update.SetNoteWidth(display.Width)
		}
		if display.Spacing == domain.NoteSpacingNormal {
			update.ClearNoteSpacing()
		} else {
			update.SetNoteSpacing(display.Spacing)
		}
		if display.Headings == domain.NoteHeadingsNormal {
			update.ClearNoteHeadings()
		} else {
			update.SetNoteHeadings(display.Headings)
		}
		if display.Code == domain.NoteCodeFramed {
			update.ClearNoteCode()
		} else {
			update.SetNoteCode(display.Code)
		}
	})
}

// SetSnippets keeps the snippets switched on, in the order given.
func (r *AppearanceRepository) SetSnippets(ctx context.Context, userID int, names []string) error {
	if len(names) > domain.AppearanceSnippetsMax {
		return ErrAppearanceSnippets
	}
	for _, name := range names {
		if name == "" || len(name) > domain.AppearanceNameMax {
			return ErrAppearanceValue
		}
	}
	return r.update(ctx, userID, "snippets", func(update *ent.UserAppearanceUpdateOne) {
		update.SetSnippets(names)
	})
}

// SetIconPack keeps the icon pack's name.
func (r *AppearanceRepository) SetIconPack(ctx context.Context, userID int, name string) error {
	if name == "" || len(name) > domain.AppearanceNameMax {
		return ErrAppearanceValue
	}
	return r.update(ctx, userID, "icon pack", func(update *ent.UserAppearanceUpdateOne) {
		update.SetIconPack(name)
	})
}

// update changes the one row of the user, made first where the user has none.
func (r *AppearanceRepository) update(ctx context.Context, userID int, what string, set func(*ent.UserAppearanceUpdateOne)) error {
	appearance, err := r.GetAppearance(ctx, userID)
	if err != nil {
		return err
	}
	update := r.orm.UserAppearance.UpdateOne(appearance)
	set(update)
	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf("setting the %s of user %d: %w", what, userID, err)
	}
	return nil
}
