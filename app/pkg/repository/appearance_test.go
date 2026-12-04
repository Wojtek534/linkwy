package repository_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	kept, err := appearance.GetAppearance(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.AppearanceModeSystem, kept.Mode)
	assert.Equal(t, domain.DefaultTheme, kept.Theme)
	assert.Empty(t, kept.AccentColor)
}
