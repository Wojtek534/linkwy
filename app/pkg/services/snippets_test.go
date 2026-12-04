package services_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database and temporary files: all reads and writes stay in the authenticated identity.
func TestSnippets_OrderingVersionsRemovalAndOwnership(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	mine := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, owner)
	theirs := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, other)
	for _, name := range []string{"wide", "compact.css", "off"} {
		_, err := mine.Create(t.Context(), owner.ID, name)
		require.NoError(t, err)
	}
	list, err := mine.List(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []services.Snippet{{Name: "compact.css"}, {Name: "off.css"}, {Name: "wide.css"}}, list)
	source, version, err := mine.Source(t.Context(), owner.ID, "wide.css")
	require.NoError(t, err)
	assert.Empty(t, source)
	saved, err := mine.Save(t.Context(), owner.ID, "wide.css", ".lw-row { min-height: 2rem; }\n", version)
	require.NoError(t, err)
	assert.NotEqual(t, version, saved)
	_, err = mine.Save(t.Context(), owner.ID, "wide.css", ".lost {}", version)
	require.ErrorIs(t, err, services.ErrSnippetStale)
	for _, text := range []string{"\n@import 'https://example.com/a.css';", ".a {background:url(//example.com/a.png)}"} {
		_, err := mine.Save(t.Context(), owner.ID, "wide.css", text, saved)
		require.ErrorIs(t, err, services.ErrCSS)
	}
	source, version, err = mine.Source(t.Context(), owner.ID, "wide.css")
	require.NoError(t, err)
	assert.Equal(t, ".lw-row { min-height: 2rem; }\n", source)
	assert.Equal(t, saved, version)
	require.NoError(t, mine.SetEnabled(t.Context(), owner.ID, "wide.css", true))
	require.NoError(t, mine.SetEnabled(t.Context(), owner.ID, "compact.css", true))
	require.NoError(t, mine.SetEnabled(t.Context(), owner.ID, "compact.css", true))
	require.NoError(t, mine.SetOrder(t.Context(), owner.ID, []string{"compact.css", "wide.css"}))
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"compact.css", "wide.css"}, kept.Snippets)
	for _, invalid := range [][]string{{"wide.css"}, {"wide.css", "wide.css"}, {"off.css", "wide.css"}} {
		require.ErrorIs(t, mine.SetOrder(t.Context(), owner.ID, invalid), services.ErrSnippetOrder)
	}
	_, err = theirs.List(t.Context(), owner.ID)
	require.ErrorIs(t, err, fs.ErrNotExist, "a bound scope cannot use another database identity")
	otherList, err := theirs.List(t.Context(), other.ID)
	require.NoError(t, err)
	assert.Empty(t, otherList)
	_, _, err = theirs.Source(t.Context(), other.ID, "wide.css")
	require.ErrorIs(t, err, fs.ErrNotExist)
	_, err = theirs.Save(t.Context(), other.ID, "wide.css", ".taken {}", saved)
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.ErrorIs(t, theirs.SetEnabled(t.Context(), other.ID, "wide.css", true), fs.ErrNotExist)
	require.ErrorIs(t, theirs.SetOrder(t.Context(), other.ID, []string{"wide.css"}), fs.ErrNotExist)
	require.ErrorIs(t, theirs.Remove(t.Context(), other.ID, "wide.css"), fs.ErrNotExist)
	require.NoError(t, mine.Remove(t.Context(), owner.ID, "compact.css"))
	kept, err = c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"wide.css"}, kept.Snippets)
	_, _, err = mine.Source(t.Context(), owner.ID, "compact.css")
	require.ErrorIs(t, err, fs.ErrNotExist)
	_, err = mine.Create(t.Context(), owner.ID, "wide")
	require.ErrorIs(t, err, services.ErrSnippetExists)
	for _, name := range []string{"../outside", ".hidden", "bad/name", "../../another-user"} {
		_, err := mine.Create(t.Context(), owner.ID, name)
		require.ErrorIs(t, err, services.ErrAppearanceName)
	}
	// An outside edit is scanned before enabling, and removing a file outside the app removes its listing.
	require.NoError(t, c.Appearance.WriteFile(c.Appearance.Own(owner.UUID), services.AppearanceSnippets, []byte("@import 'remote.css';"), "off.css"))
	require.ErrorIs(t, mine.SetEnabled(t.Context(), owner.ID, "off.css", true), services.ErrCSS)
	require.NoError(t, c.Appearance.Remove(c.Appearance.Own(owner.UUID), services.AppearanceSnippets, "wide.css"))
	list, err = mine.List(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []services.Snippet{{Name: "off.css"}}, list)
}

// It needs the database: the pre-existing stylesheet cap is explained before any enabled order changes.
func TestSnippets_EnabledLimitPreservesTheExistingOrder(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	service := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, owner)
	for i := range domain.AppearanceSnippetsMax + 1 {
		name, err := service.Create(t.Context(), owner.ID, fmt.Sprintf("file-%02d", i))
		require.NoError(t, err)
		err = service.SetEnabled(t.Context(), owner.ID, name, true)
		if i == domain.AppearanceSnippetsMax {
			require.ErrorIs(t, err, services.ErrSnippetLimit)
		} else {
			require.NoError(t, err)
		}
	}
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Len(t, kept.Snippets, domain.AppearanceSnippetsMax)
}

// Recreating an externally deleted file must not inherit its old switch, even after a failed write.
func TestSnippets_RecreatedFileStartsDisabledAfterRetry(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	service := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, owner)
	for _, name := range []string{"Before", "Review", "After"} {
		file, err := service.Create(t.Context(), owner.ID, name)
		require.NoError(t, err)
		require.NoError(t, service.SetEnabled(t.Context(), owner.ID, file, true))
	}
	_, err = service.Create(t.Context(), owner.ID, "Review")
	require.ErrorIs(t, err, services.ErrSnippetExists)
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Before.css", "Review.css", "After.css"}, kept.Snippets)
	scope := c.Appearance.Own(owner.UUID)
	require.NoError(t, c.Appearance.Remove(scope, services.AppearanceSnippets, "Review.css"))
	blocker := filepath.Join(c.Appearance.Dir(scope, services.AppearanceSnippets), ".Review.css.part")
	require.NoError(t, os.Mkdir(blocker, 0700))
	_, err = service.Create(t.Context(), owner.ID, "Review")
	require.Error(t, err, "the temporary file cannot replace a directory")
	kept, err = c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Before.css", "After.css"}, kept.Snippets, "the missing name is disabled before any replacement is written")
	require.NoError(t, os.Remove(blocker))
	name, err := service.Create(t.Context(), owner.ID, "Review")
	require.NoError(t, err)
	assert.Equal(t, "Review.css", name)
	source, _, err := service.Source(t.Context(), owner.ID, name)
	require.NoError(t, err)
	assert.Empty(t, source)
	list, err := service.List(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []services.Snippet{{Name: "Before.css", Enabled: true}, {Name: "After.css", Enabled: true}, {Name: "Review.css"}}, list)
}
