package services

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func themeEntries(t *testing.T, name, source string) []ZipEntry {
	t.Helper()
	manifest, err := json.Marshal(Manifest{Name: name, Version: "1.2.3", Author: "A theme author"})
	require.NoError(t, err)
	return []ZipEntry{{Name: ThemeManifest, Data: manifest}, {Name: ThemeStylesheet, Data: []byte(source)}}
}

func TestThemes_InstallCreateSaveAndRemoveAreScoped(t *testing.T) {
	shipped := fstest.MapFS{
		"Aurora/manifest.json": {Data: []byte(`{"name":"Aurora","version":"1.0"}`)},
		"Aurora/theme.css":     {Data: []byte(`.theme-light { --color-surface: #fff; }`)},
	}
	store, err := NewAppearanceStore(t.TempDir(), domain.EditionServer, shipped)
	require.NoError(t, err)
	service, admin := NewThemes(store, false), NewThemes(store, true)
	owner, other := uuid.New(), uuid.New()
	ctx := t.Context()
	_, err = admin.Install(ctx, other, themeEntries(t, "Shared", ".theme-dark {}"))
	require.NoError(t, err)
	name, err := service.Install(ctx, owner, themeEntries(t, "Private", ".theme-dark { --color-surface: #123456; }"))
	require.NoError(t, err)
	assert.Equal(t, "Private", name)
	_, err = service.Create(ctx, owner, "My theme")
	require.NoError(t, err)
	list, err := service.List(ctx, owner)
	require.NoError(t, err)
	names := make([]string, 0, len(list))
	for _, theme := range list {
		names = append(names, theme.Name)
	}
	assert.Equal(t, []string{"Aurora", "Linkwy", "Shared", "My theme", "Private"}, names)
	otherList, err := service.List(ctx, other)
	require.NoError(t, err)
	assert.Len(t, otherList, 3)
	for _, private := range []string{"Private", "My theme"} {
		_, _, _, err := service.Source(ctx, other, private)
		require.ErrorIs(t, err, fs.ErrNotExist)
		_, err = service.Save(ctx, other, private, "stale", ".x {}")
		require.ErrorIs(t, err, fs.ErrNotExist)
		require.ErrorIs(t, service.Remove(ctx, other, private), fs.ErrNotExist)
	}
	theme, source, version, err := service.Source(ctx, owner, "My theme")
	require.NoError(t, err)
	assert.True(t, service.Writable(owner, theme))
	assert.Contains(t, source, ".theme-light {")
	assert.Contains(t, source, ".theme-dark {")
	assert.Contains(t, source, "--color-code-comment:")
	assert.NotContains(t, source, "var(", "a starter uses Linkwy's resolved colours")
	require.NoError(t, ScanCSS(source))
	changed := ".theme-dark { --color-surface: #abcdef; }\n"
	next, err := service.Save(ctx, owner, "My theme", version, changed)
	require.NoError(t, err)
	assert.NotEqual(t, version, next)
	_, err = service.Save(ctx, owner, "My theme", version, ".overwritten {}")
	require.ErrorIs(t, err, ErrThemeStale)
	_, err = service.Save(ctx, owner, "My theme", next, "\n@import 'https://example.com/a.css';")
	require.ErrorIs(t, err, ErrCSS)
	_, kept, _, err := service.Source(ctx, owner, "My theme")
	require.NoError(t, err)
	assert.Equal(t, changed, kept)
	for _, readOnly := range []string{"Linkwy", "Aurora", "Shared"} {
		theme, _, version, err := service.Source(ctx, owner, readOnly)
		require.NoError(t, err)
		assert.False(t, service.Writable(owner, theme))
		_, err = service.Save(ctx, owner, readOnly, version, ".x {}")
		require.ErrorIs(t, err, fs.ErrNotExist)
		require.ErrorIs(t, service.Remove(ctx, owner, readOnly), fs.ErrNotExist)
	}
	require.NoError(t, service.Remove(ctx, owner, "Private"))
	_, err = service.Find(ctx, owner, "Private")
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestThemes_RefusedInstallsWriteNothing(t *testing.T) {
	tests := []struct {
		name   string
		change func([]ZipEntry) []ZipEntry
		want   error
	}{
		{name: "missing manifest", change: func(entries []ZipEntry) []ZipEntry { return entries[1:] }, want: ErrManifest},
		{name: "missing stylesheet", change: func(entries []ZipEntry) []ZipEntry { return entries[:1] }, want: ErrThemeInstall},
		{name: "remote import", change: func(entries []ZipEntry) []ZipEntry {
			entries[1].Data = []byte("\n@import 'https://example.com/a.css';")
			return entries
		}, want: ErrCSS},
		{name: "script", change: func(entries []ZipEntry) []ZipEntry {
			return append(entries, ZipEntry{Name: "run.js", Data: []byte("alert(1)")})
		}, want: ErrThemeInstall},
		{name: "another remote stylesheet", change: func(entries []ZipEntry) []ZipEntry {
			return append(entries, ZipEntry{Name: "extra.css", Data: []byte("a{background:url(//example.com/a)}")})
		}, want: ErrCSS},
		{name: "a failed write rolls back earlier files", change: func(entries []ZipEntry) []ZipEntry {
			return append(entries, ZipEntry{Name: "zz.png", Data: []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", AppearanceFileMax))})
		}, want: ErrAppearanceTooLarge},
		{name: "a page named as a picture", change: func(entries []ZipEntry) []ZipEntry {
			return append(entries, ZipEntry{Name: "logo.png", Data: []byte("<html><script>alert(1)</script></html>")})
		}, want: ErrAppearanceContent},
		{name: "a drawing that is none", change: func(entries []ZipEntry) []ZipEntry {
			return append(entries, ZipEntry{Name: "mark.svg", Data: []byte("<html></html>")})
		}, want: ErrAppearanceContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, err := NewAppearanceStore(t.TempDir(), domain.EditionServer, nil)
			require.NoError(t, err)
			owner := uuid.New()
			_, err = NewThemes(store, false).Install(t.Context(), owner, tt.change(themeEntries(t, "Refused", ".theme-light {}")))
			require.ErrorIs(t, err, tt.want)
			entries, err := store.List(store.Own(owner), AppearanceThemes)
			require.NoError(t, err)
			assert.Empty(t, entries)
		})
	}
}

func TestThemes_DuplicateNamesNeverReplaceAccessibleThemes(t *testing.T) {
	store, err := NewAppearanceStore(t.TempDir(), domain.EditionServer, nil)
	require.NoError(t, err)
	owner := uuid.New()
	service := NewThemes(store, false)
	_, err = NewThemes(store, true).Create(t.Context(), owner, "Shared")
	require.NoError(t, err)
	_, err = service.Create(t.Context(), owner, "Own")
	require.NoError(t, err)
	for _, name := range []string{"Linkwy", "Shared", "Own"} {
		_, err := service.Install(t.Context(), owner, themeEntries(t, name, ".taken {}"))
		require.ErrorIs(t, err, ErrThemeExists)
		_, err = service.Create(t.Context(), owner, name)
		require.ErrorIs(t, err, ErrThemeExists)
	}
}

func TestThemes_AFolderKeepsOnlySoManyThemes(t *testing.T) {
	store, err := NewAppearanceStore(t.TempDir(), domain.EditionServer, nil)
	require.NoError(t, err)
	owner, other := uuid.New(), uuid.New()
	service := NewThemes(store, false)
	for i := range domain.AppearanceThemesMax {
		_, err := service.Create(t.Context(), owner, fmt.Sprintf("Theme %d", i))
		require.NoError(t, err)
	}
	_, err = service.Create(t.Context(), owner, "One more")
	require.ErrorIs(t, err, ErrAppearanceFull)
	_, err = service.Install(t.Context(), owner, themeEntries(t, "Installed", ".theme-light {}"))
	require.ErrorIs(t, err, ErrAppearanceFull)
	_, err = service.Create(t.Context(), other, "One more")
	require.NoError(t, err, "another account's folder has its own room")
}
