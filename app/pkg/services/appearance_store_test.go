package services

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestCheckAppearanceName_TakesOnePathElementAlone(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "a plain name", value: "Night"},
		{name: "a name with a space and an accent", value: "Rosé Pine Moon"},
		{name: "a name with a combining accent", value: "Rosé Pine"},
		{name: "a file's name", value: "theme.css"},
		{name: "underscores, hyphens and digits", value: "my_theme-2.woff2"},
		{name: "empty", value: "", wantErr: true},
		{name: "the folder itself", value: ".", wantErr: true},
		{name: "the folder above", value: "..", wantErr: true},
		{name: "a climb", value: "../linkwy.key", wantErr: true},
		{name: "a slash", value: "a/b", wantErr: true},
		{name: "a backslash", value: `a\b`, wantErr: true},
		{name: "a leading dot", value: ".hidden", wantErr: true},
		{name: "a dot at its end", value: "name.", wantErr: true},
		{name: "a space at its end", value: "name ", wantErr: true},
		{name: "a space at its start", value: " name", wantErr: true},
		{name: "a NUL", value: "a\x00b", wantErr: true},
		{name: "a line break", value: "a\nb", wantErr: true},
		{name: "a colon", value: "C:name", wantErr: true},
		{name: "markup", value: "<b>bold</b>", wantErr: true},
		{name: "a percent sign", value: "a%2e%2eb", wantErr: true},
		{name: "a device of Windows", value: "NUL", wantErr: true},
		{name: "a device of Windows with an ending", value: "com1.css", wantErr: true},
		{name: "not UTF-8", value: "a\xffb", wantErr: true},
		{name: "151 bytes", value: strings.Repeat("a", domain.AppearanceNameMax+1), wantErr: true},
		{name: "150 bytes", value: strings.Repeat("a", domain.AppearanceNameMax)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckAppearanceName(tt.value)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrAppearanceName)
				return
			}
			require.NoError(t, err)
		})
	}
}

// It writes into a temporary folder: a file is kept, read back, listed, stamped and removed in its folder.
func TestAppearanceStore_KeepsAFileInsideItsFolder(t *testing.T) {
	dir := t.TempDir()
	store, err := NewAppearanceStore(dir, domain.EditionDesktop, nil)
	require.NoError(t, err)
	shared := store.Shared()
	for _, kind := range []string{"themes", "snippets", "icons"} {
		assert.DirExists(t, filepath.Join(dir, kind))
	}

	require.NoError(t, store.WriteFile(shared, AppearanceThemes, []byte(".theme-dark{}"), "Night", ThemeStylesheet))
	require.NoError(t, store.WriteFile(shared, AppearanceThemes, []byte(`{"name":"Night","version":"1.0.0","author":"Me","authorUrl":"https://example.com"}`), "Night", ThemeManifest))
	require.NoError(t, store.WriteFile(shared, AppearanceSnippets, []byte(".a{}"), "wide.css"))
	assert.FileExists(t, filepath.Join(dir, "themes", "Night", "theme.css"))

	content, _, err := store.ReadFile(shared, AppearanceThemes, CSSMaxBytes, "Night", ThemeStylesheet)
	require.NoError(t, err)
	assert.Equal(t, ".theme-dark{}", string(content))

	themes, err := store.List(shared, AppearanceThemes)
	require.NoError(t, err)
	require.Len(t, themes, 1)
	assert.Equal(t, "Night", themes[0].Name)
	assert.True(t, themes[0].Folder)
	files, err := store.List(shared, AppearanceThemes, "Night")
	require.NoError(t, err)
	require.Len(t, files, 2, "the file a write went through is not left behind")
	assert.Equal(t, ThemeManifest, files[0].Name)

	manifest, err := store.ReadManifest(shared, AppearanceThemes, "Night")
	require.NoError(t, err)
	assert.Equal(t, Manifest{Name: "Night", Version: "1.0.0", Author: "Me", AuthorURL: "https://example.com"}, manifest)

	before, err := store.Stamp(shared, AppearanceThemes, "Night")
	require.NoError(t, err)
	require.NoError(t, store.WriteFile(shared, AppearanceThemes, []byte("x"), "Night", "paper.png"))
	after, err := store.Stamp(shared, AppearanceThemes, "Night")
	require.NoError(t, err)
	assert.NotEqual(t, before, after, "a new file moves the stamp")

	_, _, err = store.ReadFile(shared, AppearanceThemes, 4, "Night", ThemeStylesheet)
	require.ErrorIs(t, err, ErrAppearanceTooLarge)
	_, _, err = store.ReadFile(shared, AppearanceThemes, CSSMaxBytes, "Night", "none.css")
	require.ErrorIs(t, err, fs.ErrNotExist)
	_, err = store.Stamp(shared, AppearanceThemes, "Nobody")
	require.ErrorIs(t, err, fs.ErrNotExist)

	require.NoError(t, store.Remove(shared, AppearanceThemes, "Night"))
	assert.NoDirExists(t, filepath.Join(dir, "themes", "Night"))
	require.NoError(t, store.Remove(shared, AppearanceThemes, "Night"), "what is gone is no error")
	require.NoError(t, store.Remove(shared, AppearanceSnippets, "wide.css"))
	assert.NoFileExists(t, filepath.Join(dir, "snippets", "wide.css"))
}

// It writes into a temporary folder: no name and no link leads out of a folder of the store.
func TestAppearanceStore_NothingLeadsOutOfItsFolder(t *testing.T) {
	dir := t.TempDir()
	store, err := NewAppearanceStore(dir, domain.EditionDesktop, nil)
	require.NoError(t, err)
	shared := store.Shared()
	secret := filepath.Join(dir, "linkwy.key")
	require.NoError(t, os.WriteFile(secret, []byte("the key"), 0o600))

	for _, names := range [][]string{
		{"..", "linkwy.key"}, {"../linkwy.key"}, {"Night", "../../linkwy.key"}, {".hidden"}, {"a\x00b"}, {"a/b"}, {`a\b`}, {}, {"a", "b", "c"},
	} {
		_, _, err := store.ReadFile(shared, AppearanceThemes, CSSMaxBytes, names...)
		require.ErrorIs(t, err, ErrAppearanceName, "reading %q", names)
		require.ErrorIs(t, store.WriteFile(shared, AppearanceThemes, []byte("x"), names...), ErrAppearanceName, "writing %q", names)
	}
	require.ErrorIs(t, store.Remove(shared, AppearanceThemes, ".."), ErrAppearanceName)
	_, err = store.Stamp(shared, AppearanceThemes, "../linkwy.key")
	require.ErrorIs(t, err, ErrAppearanceName)
	_, err = store.List(shared, AppearanceThemes, "..")
	require.ErrorIs(t, err, ErrAppearanceName)

	// A link out of the folder, as a file and as a theme's folder, and a link that stays inside.
	require.NoError(t, store.WriteFile(shared, AppearanceThemes, []byte("real"), "Night", ThemeStylesheet))
	require.NoError(t, os.Symlink(secret, filepath.Join(dir, "themes", "Night", "key.css")))
	require.NoError(t, os.Symlink(dir, filepath.Join(dir, "themes", "Out")))
	require.NoError(t, os.Symlink(filepath.Join(dir, "themes", "Night", "theme.css"), filepath.Join(dir, "themes", "Night", "inside.css")))
	for _, names := range [][]string{{"Night", "key.css"}, {"Out", "linkwy.key"}, {"Night", "inside.css"}} {
		_, _, err := store.ReadFile(shared, AppearanceThemes, CSSMaxBytes, names...)
		require.Error(t, err, "reading %q", names)
		require.NotErrorIs(t, err, ErrAppearanceName)
	}
	_, err = store.Stamp(shared, AppearanceThemes, "Out")
	require.Error(t, err)
	themes, err := store.List(shared, AppearanceThemes)
	require.NoError(t, err)
	require.Len(t, themes, 1, "a link is no theme")
	files, err := store.List(shared, AppearanceThemes, "Night")
	require.NoError(t, err)
	require.Len(t, files, 1, "a link is no file of a theme")
	require.Error(t, store.WriteFile(shared, AppearanceThemes, []byte("x"), "Out", "written.css"))
	assert.NoFileExists(t, filepath.Join(dir, "written.css"))

	content, err := os.ReadFile(secret)
	require.NoError(t, err)
	assert.Equal(t, "the key", string(content))
}

// It writes into a temporary folder: on a server a user's own files are that user's, the installation's are
// everyone's, and the program's are nobody's to change.
func TestAppearanceStore_KeepsEachUsersOwn(t *testing.T) {
	dir := t.TempDir()
	shipped := fstest.MapFS{
		"Nord/theme.css":     {Data: []byte(".theme-dark{}")},
		"Nord/manifest.json": {Data: []byte(`{"name":"Nord"}`)},
	}
	store, err := NewAppearanceStore(dir, domain.EditionServer, shipped)
	require.NoError(t, err)
	first, second := uuid.New(), uuid.New()

	require.NoError(t, store.WriteFile(store.Own(first), AppearanceThemes, []byte("first"), "Mine", ThemeStylesheet))
	require.NoError(t, store.WriteFile(store.Own(first), AppearanceSnippets, []byte("first"), "wide.css"))
	require.NoError(t, store.WriteFile(store.Shared(), AppearanceThemes, []byte("shared"), "Office", ThemeStylesheet))
	require.NoError(t, store.WriteFile(store.Shared(), AppearanceSnippets, []byte("shared"), "admin.css"))
	assert.FileExists(t, filepath.Join(dir, "users", first.String(), "themes", "Mine", "theme.css"))

	listed, err := store.List(store.Own(second), AppearanceThemes)
	require.NoError(t, err)
	assert.Empty(t, listed, "a user's folder never lists another's")
	_, _, err = store.ReadFile(store.Own(second), AppearanceThemes, CSSMaxBytes, "Mine", ThemeStylesheet)
	require.ErrorIs(t, err, fs.ErrNotExist)

	for _, tt := range []struct {
		kind        AppearanceKind
		name        string
		user        uuid.UUID
		wantFound   bool
		wantShipped bool
		wantShared  bool
	}{
		{kind: AppearanceThemes, name: "Mine", user: first, wantFound: true},
		{kind: AppearanceThemes, name: "Mine", user: second},
		{kind: AppearanceThemes, name: "Office", user: second, wantFound: true, wantShared: true},
		{kind: AppearanceThemes, name: "Nord", user: second, wantFound: true, wantShipped: true},
		{kind: AppearanceThemes, name: "../Mine", user: second},
		{kind: AppearanceSnippets, name: "wide.css", user: first, wantFound: true},
		{kind: AppearanceSnippets, name: "wide.css", user: second},
		{kind: AppearanceSnippets, name: "admin.css", user: second},
	} {
		scope, found := store.Find(tt.user, tt.kind, tt.name)
		assert.Equal(t, tt.wantFound, found, "%s %s", tt.kind, tt.name)
		assert.Equal(t, tt.wantShipped, scope.Shipped(), "%s %s", tt.kind, tt.name)
		assert.Equal(t, tt.wantShared, scope.Shared(), "%s %s", tt.kind, tt.name)
	}

	content, _, err := store.ReadFile(store.Shipped(), AppearanceThemes, CSSMaxBytes, "Nord", ThemeStylesheet)
	require.NoError(t, err)
	assert.Equal(t, ".theme-dark{}", string(content))
	require.ErrorIs(t, store.WriteFile(store.Shipped(), AppearanceThemes, []byte("x"), "Nord", ThemeStylesheet), ErrAppearanceReadOnly)
	require.ErrorIs(t, store.Remove(store.Shipped(), AppearanceThemes, "Nord"), ErrAppearanceReadOnly)

	desktop, err := NewAppearanceStore(t.TempDir(), domain.EditionDesktop, nil)
	require.NoError(t, err)
	assert.Equal(t, desktop.Shared(), desktop.Own(first), "the desktop's one user owns the installation's files")
}

func TestParseManifest_ChecksEveryValueAndTheFoldersName(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{name: "Obsidian's shape", content: `{"name":"Night","version":"1.2.0","minAppVersion":"1.0.0","author":"Me","authorUrl":"https://example.com/me"}`},
		{name: "a pack's, with its licence", content: `{"name":"Night","version":"1","author":"Me","licence":"MIT"}`},
		{name: "a field it does not know", content: `{"name":"Night","funding":"x"}`},
		{name: "another name than its folder's", content: `{"name":"Day"}`, wantErr: true},
		{name: "no name", content: `{}`, wantErr: true},
		{name: "no object", content: `["Night"]`, wantErr: true},
		{name: "not JSON", content: `name: Night`, wantErr: true},
		{name: "an address that is a script", content: `{"name":"Night","authorUrl":"javascript:alert(1)"}`, wantErr: true},
		{name: "an address with no host", content: `{"name":"Night","authorUrl":"https:///x"}`, wantErr: true},
		{name: "an author too long", content: `{"name":"Night","author":"` + strings.Repeat("a", domain.AppearanceNameMax+1) + `"}`, wantErr: true},
		{name: "a version with a line break", content: `{"name":"Night","version":"1\n2"}`, wantErr: true},
		{name: "64 KB and a byte", content: `{"name":"Night","x":"` + strings.Repeat("a", ManifestMaxBytes) + `"}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := ParseManifest([]byte(tt.content), "Night")
			if tt.wantErr {
				require.ErrorIs(t, err, ErrManifest)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "Night", manifest.Name)
		})
	}
}

func TestInstallManifest_ReadsAnArchivesManifestWithNoFolder(t *testing.T) {
	sheet := ZipEntry{Name: ThemeStylesheet, Data: []byte(".theme-dark{}")}
	tests := []struct {
		name     string
		entries  []ZipEntry
		wantName string
		wantErr  bool
	}{
		{name: "a theme's files", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"Rosé Pine","version":"1.0.0","author":"Me"}`)}, sheet}, wantName: "Rosé Pine"},
		{name: "no manifest", entries: []ZipEntry{sheet}, wantErr: true},
		{name: "no files", entries: nil, wantErr: true},
		{name: "a manifest under another case", entries: []ZipEntry{{Name: "Manifest.JSON", Data: []byte(`{"name":"Night"}`)}}, wantErr: true},
		{name: "no name", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"version":"1"}`)}}, wantErr: true},
		{name: "a name that climbs out", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"../../linkwy.key"}`)}}, wantErr: true},
		{name: "a name with a slash", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"a/b"}`)}}, wantErr: true},
		{name: "a hidden name", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":".git"}`)}}, wantErr: true},
		{name: "a name with markup", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"<b>Night</b>"}`)}}, wantErr: true},
		{name: "an address that is a script", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"Night","authorUrl":"javascript:alert(1)"}`)}}, wantErr: true},
		{name: "not JSON", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte("name: Night")}}, wantErr: true},
		{name: "64 KB and a byte", entries: []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"Night","x":"` + strings.Repeat("a", ManifestMaxBytes) + `"}`)}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := InstallManifest(tt.entries)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrManifest)
				assert.Empty(t, manifest.Name, "nothing is handed on from a manifest that was refused")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantName, manifest.Name)
		})
	}
}

func TestAppearanceContentType_KnowsTheSevenKindsServed(t *testing.T) {
	for file, want := range map[string]string{
		"theme.css": ContentTypeCSS, "Font.WOFF2": "font/woff2", "paper.png": "image/png", "photo.jpg": "image/jpeg",
		"a.webp": "image/webp", "a.gif": "image/gif", "mark.svg": ContentTypeSVG,
	} {
		got, known := AppearanceContentType(file)
		assert.True(t, known, file)
		assert.Equal(t, want, got, file)
	}
	for _, file := range []string{"page.html", "run.js", "manifest.json", "photo.jpeg", "font.ttf", "theme.css.exe", "css", ""} {
		_, known := AppearanceContentType(file)
		assert.False(t, known, file)
	}
}

func TestCheckAppearanceContent_HoldsAFileToItsEnding(t *testing.T) {
	drawing := `<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h1"></path></svg>`
	page := "<html><script>alert(1)</script></html>"
	tests := []struct {
		name    string
		file    string
		content string
		wantErr bool
	}{
		{name: "a stylesheet, which the scanner reads", file: "theme.css", content: page},
		{name: "a PNG", file: "paper.png", content: "\x89PNG\r\n\x1a\n...."},
		{name: "a JPEG", file: "photo.JPG", content: "\xff\xd8\xff\xe0...."},
		{name: "a GIF", file: "a.gif", content: "GIF89a...."},
		{name: "a WebP", file: "a.webp", content: "RIFF\x10\x00\x00\x00WEBPVP8 "},
		{name: "a font", file: "Lilex.woff2", content: "wOF2\x00\x01"},
		{name: "a drawing", file: "mark.svg", content: drawing},
		{name: "a page named as a PNG", file: "logo.png", content: page, wantErr: true},
		{name: "a page named as a font", file: "font.woff2", content: page, wantErr: true},
		{name: "a page named as a drawing", file: "mark.svg", content: page, wantErr: true},
		{name: "a GIF named as a JPEG", file: "a.jpg", content: "GIF89a....", wantErr: true},
		{name: "a RIFF file that is no WebP", file: "a.webp", content: "RIFF\x10\x00\x00\x00WAVEfmt ", wantErr: true},
		{name: "an empty picture", file: "a.png", content: "", wantErr: true},
		{name: "a kind that is not served", file: "run.js", content: "alert(1)", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckAppearanceContent(tt.file, []byte(tt.content))
			if tt.wantErr {
				require.ErrorIs(t, err, ErrAppearanceContent)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestAppearanceStore_Room_CountsWhatAFolderKeeps(t *testing.T) {
	store, err := NewAppearanceStore(t.TempDir(), domain.EditionServer, nil)
	require.NoError(t, err)
	own, other := store.Own(uuid.New()), store.Own(uuid.New())
	for i := range domain.AppearanceSnippetFilesMax {
		require.NoError(t, store.Room(own, AppearanceSnippets))
		require.NoError(t, store.WriteFile(own, AppearanceSnippets, nil, fmt.Sprintf("snippet-%d.css", i)))
	}
	require.ErrorIs(t, store.Room(own, AppearanceSnippets), ErrAppearanceFull)
	require.NoError(t, store.Room(other, AppearanceSnippets), "another user's folder has its own room")
	require.NoError(t, store.Room(own, AppearanceThemes), "a kind's count is its own")
}
