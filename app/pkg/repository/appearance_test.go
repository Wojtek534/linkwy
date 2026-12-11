package repository_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/userappearance"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database: a user's appearance starts on its defaults and is that user's alone — whatever a
// second user sets leaves the first's as it was.
func TestAppearanceRepository_KeepsEachUsersOwn(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	ctx := t.Context()
	appearance := c.Repository.AppearanceRepository
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)

	first, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.AppearanceModeSystem, first.Mode)
	assert.Equal(t, domain.DefaultTheme, first.Theme)
	assert.Equal(t, domain.DefaultIconPack, first.IconPack)
	assert.Empty(t, first.Snippets)
	again, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID, "the row is made once")

	require.NoError(t, appearance.SetMode(ctx, other.ID, domain.AppearanceModeDark))
	require.NoError(t, appearance.SetTheme(ctx, other.ID, "Night"))
	require.NoError(t, appearance.SetQuick(ctx, other.ID, domain.AppearanceParams{AccentColor: "#3e5fdd", FontInterface: "Inter", FontText: "Source Serif 4", FontMonospace: "Fira Code", FontSize: 18}))
	require.NoError(t, appearance.SetSnippets(ctx, other.ID, []string{"wide.css", "compact.css"}))
	require.NoError(t, appearance.SetIconPack(ctx, other.ID, "Outline"))

	theirs, err := appearance.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.AppearanceModeDark, theirs.Mode)
	assert.Equal(t, "Night", theirs.Theme)
	assert.Equal(t, "#3e5fdd", theirs.AccentColor)
	assert.Equal(t, "Inter", theirs.FontInterface)
	assert.Equal(t, "Source Serif 4", theirs.FontText)
	assert.Equal(t, "Fira Code", theirs.FontMonospace)
	require.NotNil(t, theirs.FontSize)
	assert.Equal(t, 18, *theirs.FontSize)
	assert.Equal(t, []string{"wide.css", "compact.css"}, theirs.Snippets, "in the order given")
	assert.Equal(t, "Outline", theirs.IconPack)

	mine, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.AppearanceModeSystem, mine.Mode)
	assert.Equal(t, domain.DefaultTheme, mine.Theme)
	assert.Empty(t, mine.AccentColor)
	assert.Nil(t, mine.FontSize)
	assert.Empty(t, mine.Snippets)
	assert.Equal(t, domain.DefaultIconPack, mine.IconPack)

	require.NoError(t, appearance.SetQuick(ctx, other.ID, domain.AppearanceParams{}))
	cleared, err := appearance.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Empty(t, cleared.AccentColor)
	assert.Empty(t, cleared.FontInterface)
	assert.Nil(t, cleared.FontSize, "a reset clears all five")
}

// It needs the database: a note's display settings start empty, are that user's alone, and return to their starts
// when set to them or reset.
func TestAppearanceRepository_KeepsEachUsersNoteDisplay(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	ctx := t.Context()
	appearance := c.Repository.AppearanceRepository
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)

	first, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.NoteWidthNormal, first.NoteWidth)
	assert.Equal(t, domain.NoteSpacingNormal, first.NoteSpacing)
	assert.Equal(t, domain.NoteHeadingsNormal, first.NoteHeadings)
	assert.Equal(t, domain.NoteCodeFramed, first.NoteCode)

	require.NoError(t, appearance.SetNote(ctx, other.ID, domain.NoteDisplay{Width: domain.NoteWidthWide, Spacing: domain.NoteSpacingLoose, Headings: domain.NoteHeadingsSmall, Code: domain.NoteCodePlain}))
	theirs, err := appearance.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.NoteWidthWide, theirs.NoteWidth)
	assert.Equal(t, domain.NoteSpacingLoose, theirs.NoteSpacing)
	assert.Equal(t, domain.NoteHeadingsSmall, theirs.NoteHeadings)
	assert.Equal(t, domain.NoteCodePlain, theirs.NoteCode)

	mine, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Empty(t, mine.NoteWidth, "the second user's choice leaves the first's as it was")
	assert.Empty(t, mine.NoteSpacing)
	assert.Empty(t, mine.NoteHeadings)
	assert.Empty(t, mine.NoteCode)

	require.NoError(t, appearance.SetNote(ctx, other.ID, domain.NoteDisplay{Width: domain.NoteWidthFull}))
	partly, err := appearance.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.NoteWidthFull, partly.NoteWidth)
	assert.Empty(t, partly.NoteSpacing, "a setting at its start is cleared")
	assert.Empty(t, partly.NoteCode)

	require.NoError(t, appearance.SetNote(ctx, other.ID, domain.NoteDisplay{}))
	var stored []struct {
		Width    *string `sql:"note_width"`
		Spacing  *string `sql:"note_spacing"`
		Headings *string `sql:"note_headings"`
		Code     *string `sql:"note_code"`
	}
	require.NoError(t, c.ORM.UserAppearance.Query().
		Where(userappearance.UserID(other.ID)).
		Select(userappearance.FieldNoteWidth, userappearance.FieldNoteSpacing, userappearance.FieldNoteHeadings, userappearance.FieldNoteCode).
		Scan(ctx, &stored))
	require.Len(t, stored, 1)
	assert.Nil(t, stored[0].Width, "a reset leaves the column empty, not a word")
	assert.Nil(t, stored[0].Spacing)
	assert.Nil(t, stored[0].Headings)
	assert.Nil(t, stored[0].Code)
}

// It needs the database: a value the schema or a stylesheet could not take is refused before anything is written.
func TestAppearanceRepository_RefusesWhatItCannotKeep(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	ctx := t.Context()
	appearance := c.Repository.AppearanceRepository
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	long := make([]byte, domain.AppearanceNameMax+1)
	for i := range long {
		long[i] = 'a'
	}
	many := make([]string, 51)
	for i := range many {
		many[i] = "a.css"
	}

	require.ErrorIs(t, appearance.SetMode(ctx, owner.ID, "sepia"), repository.ErrAppearanceMode)
	require.ErrorIs(t, appearance.SetTheme(ctx, owner.ID, ""), repository.ErrAppearanceValue)
	require.ErrorIs(t, appearance.SetTheme(ctx, owner.ID, string(long)), repository.ErrAppearanceValue)
	require.ErrorIs(t, appearance.SetIconPack(ctx, owner.ID, ""), repository.ErrAppearanceValue)
	require.ErrorIs(t, appearance.SetSnippets(ctx, owner.ID, []string{"a.css", ""}), repository.ErrAppearanceValue)
	require.ErrorIs(t, appearance.SetSnippets(ctx, owner.ID, many), repository.ErrAppearanceSnippets)
	require.ErrorIs(t, appearance.SetQuick(ctx, owner.ID, domain.AppearanceParams{AccentColor: "red; }"}), domain.ErrAccentColor)
	require.ErrorIs(t, appearance.SetQuick(ctx, owner.ID, domain.AppearanceParams{FontSize: 99}), domain.ErrFontSize)
	require.ErrorIs(t, appearance.SetNote(ctx, owner.ID, domain.NoteDisplay{Width: domain.NoteWidthWide, Code: "boxed"}), domain.ErrNoteCode)

	kept, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.AppearanceModeSystem, kept.Mode)
	assert.Equal(t, domain.DefaultTheme, kept.Theme)
	assert.Empty(t, kept.AccentColor)
	assert.Empty(t, kept.NoteWidth, "a refused display writes none of its four")
}
