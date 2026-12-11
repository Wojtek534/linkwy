package services

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

func fillProfileLibrary(t *testing.T, c *Container, owner *ent.User) {
	t.Helper()
	fillLibrary(t, c, owner)
	require.NoError(t, c.Repository.AppearanceRepository.SetTheme(t.Context(), owner.ID, "Dusk"))
	require.NoError(t, c.Repository.AppearanceRepository.SetIconPack(t.Context(), owner.ID, "Lines"))
}

func exportedProfile(t *testing.T, c *Container, owner *ent.User) ([]byte, *domain.Profile) {
	t.Helper()
	var output bytes.Buffer
	s := NewProfiles(c)
	require.NoError(t, s.WriteProfile(t.Context(), owner, &output))
	p, err := s.ReadProfile(bytes.NewReader(output.Bytes()), int64(output.Len()))
	require.NoError(t, err)
	return output.Bytes(), p
}

// Full libraries on both accounts prove applying a look does not change library records or settings.
func TestProfiles_RoundTripAndApplyToAnotherAccount(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	owner := newAccount(t, c, "profile-owner@example.org")
	other := newAccount(t, c, "profile-target@example.org")
	fillProfileLibrary(t, c, owner)
	fillProfileLibrary(t, c, other)
	ctx := t.Context()
	repo := c.Repository.AppearanceRepository
	require.NoError(t, repo.SetNote(ctx, owner.ID, domain.NoteDisplay{Width: domain.NoteWidthWide, Spacing: domain.NoteSpacingLoose, Headings: domain.NoteHeadingsSmall, Code: domain.NoteCodePlain}))
	own := c.Appearance.Own(other.UUID)
	kept := []byte(".lw-shell { --shell-gap: 3rem; }\n")
	require.NoError(t, c.Appearance.WriteFile(own, AppearanceSnippets, kept, "wide.css"))
	before, err := repository.NewArchiveRepository(c.ORM).ExportLibrary(ctx, other.ID)
	require.NoError(t, err)
	raw, p := exportedProfile(t, c, owner)
	assert.Equal(t, domain.NoteWidthWide, p.Look.NoteWidth)
	require.Len(t, p.Themes, 1)
	require.Len(t, p.Snippets, 1)
	require.Len(t, p.IconPacks, 1)
	packed, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	require.NoError(t, err)
	for _, file := range packed.File {
		content, err := file.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(content)
		require.NoError(t, err)
		require.NoError(t, content.Close())
		for _, secret := range []string{owner.Email, "dashboard", "safe_browsing", "linkwy.db", "Questions"} {
			assert.NotContains(t, string(data), secret)
		}
	}
	for _, group := range []struct {
		kind    AppearanceKind
		folders []domain.ArchiveFolder
	}{{AppearanceThemes, p.Themes}, {AppearanceIcons, p.IconPacks}} {
		for _, folder := range group.folders {
			for _, file := range folder.Files {
				data, _, err := c.Appearance.ReadFile(c.Appearance.Own(owner.UUID), group.kind, AppearanceFileMax, folder.Name, file.Name)
				require.NoError(t, err)
				assert.Equal(t, data, file.Data)
			}
		}
	}
	s := NewProfiles(c)
	preview, err := s.PreviewProfile(ctx, other, p)
	require.NoError(t, err)
	assert.Contains(t, preview.Files, "Keep installed snippets/wide.css")
	require.NoError(t, s.ApplyProfile(ctx, other, p, preview.Stamp))
	row, err := repo.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, p.Look, profileLook(row))
	got, _, err := c.Appearance.ReadFile(own, AppearanceSnippets, CSSMaxBytes, "wide.css")
	require.NoError(t, err)
	assert.Equal(t, kept, got)
	after, err := repository.NewArchiveRepository(c.ORM).ExportLibrary(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, before.Counts(), after.Counts(), "every kind counted before and after")
	before.Settings.Appearance = after.Settings.Appearance
	assert.Equal(t, before, after, "every library record, dashboard and service choice stays unchanged")
	require.NoError(t, repo.SetMode(ctx, other.ID, domain.AppearanceModeLight))
	require.ErrorIs(t, s.ApplyProfile(ctx, other, p, preview.Stamp), domain.ErrProfile)
}

func TestProfiles_ExportCompressibleSnippet(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	owner := newAccount(t, c, "compressible@example.org")
	fillProfileLibrary(t, c, owner)
	data := []byte(strings.Repeat(".wide { color: inherit; }\n", 15000))
	require.NoError(t, ScanCSS(string(data)))
	require.NoError(t, c.Appearance.WriteFile(c.Appearance.Own(owner.UUID), AppearanceSnippets, data, "wide.css"))
	_, profile := exportedProfile(t, c, owner)
	require.Len(t, profile.Snippets, 1)
	assert.Equal(t, data, profile.Snippets[0].Data)
}

func TestProfiles_FolderCollisionSkipsIncomingFiles(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	source := newAccount(t, c, "sender@example.org")
	target := newAccount(t, c, "receiver@example.org")
	fillProfileLibrary(t, c, source)
	fillProfileLibrary(t, c, target)
	require.NoError(t, c.Appearance.WriteFile(c.Appearance.Own(source.UUID), AppearanceThemes, []byte(".extra {}"), "Dusk", "extra.css"))
	_, profile := exportedProfile(t, c, source)
	service := NewProfiles(c)
	preview, err := service.PreviewProfile(t.Context(), target, profile)
	require.NoError(t, err)
	assert.Contains(t, preview.Files, "Keep installed themes/Dusk")
	assert.Contains(t, preview.Files, "Skip incoming themes/Dusk/extra.css")
	assert.Contains(t, preview.Files, "Keep installed icon-packs/Lines")
	assert.Contains(t, preview.Files, "Skip incoming icon-packs/Lines/catalog.svg")
	require.NoError(t, service.ApplyProfile(t.Context(), target, profile, preview.Stamp))
	_, _, err = c.Appearance.ReadFile(c.Appearance.Own(target.UUID), AppearanceThemes, CSSMaxBytes, "Dusk", "extra.css")
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestProfiles_SelectedOwnedFilesAndFallbacks(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	owner := newAccount(t, c, "selected@example.org")
	fillProfileLibrary(t, c, owner)
	own := c.Appearance.Own(owner.UUID)
	require.NoError(t, c.Appearance.WriteFile(own, AppearanceSnippets, []byte(".x {}"), "disabled.css"))
	require.NoError(t, c.Appearance.WriteFile(own, AppearanceThemes, []byte(".x {}"), "Unused", "theme.css"))
	_, p := exportedProfile(t, c, owner)
	require.Len(t, p.Themes, 1)
	assert.Equal(t, "Dusk", p.Themes[0].Name)
	require.Len(t, p.Snippets, 1)
	assert.Equal(t, "wide.css", p.Snippets[0].Name)
	for _, group := range []struct {
		kind   AppearanceKind
		folder domain.ArchiveFolder
	}{{AppearanceThemes, p.Themes[0]}, {AppearanceIcons, p.IconPacks[0]}} {
		for _, file := range group.folder.Files {
			require.NoError(t, c.Appearance.WriteFile(c.Appearance.Shared(), group.kind, file.Data, group.folder.Name, file.Name))
		}
		require.NoError(t, c.Appearance.Remove(own, group.kind, group.folder.Name))
	}
	_, shared := exportedProfile(t, c, owner)
	assert.Empty(t, shared.Themes)
	assert.Empty(t, shared.IconPacks)
	other := newAccount(t, c, "fallback@example.org")
	require.NoError(t, c.Appearance.Remove(c.Appearance.Shared(), AppearanceThemes, "Dusk"))
	require.NoError(t, c.Appearance.Remove(c.Appearance.Shared(), AppearanceIcons, "Lines"))
	s := NewProfiles(c)
	preview, err := s.PreviewProfile(t.Context(), other, shared)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTheme, preview.After.Theme)
	assert.Equal(t, domain.DefaultIconPack, preview.After.IconPack)
	require.Len(t, preview.Notices, 2)
	require.NoError(t, s.ApplyProfile(t.Context(), other, shared, preview.Stamp))
	shared.Snippets = nil
	preview, err = s.PreviewProfile(t.Context(), newAccount(t, c, "no-snippet@example.org"), shared)
	require.NoError(t, err)
	assert.Empty(t, preview.After.Snippets)
	assert.Len(t, preview.Notices, 3)
}

func TestProfiles_RefusesOutsideInput(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	owner := newAccount(t, c, "abuse@example.org")
	fillProfileLibrary(t, c, owner)
	raw, _ := exportedProfile(t, c, owner)
	s := NewProfiles(c)
	for _, test := range []struct {
		name  string
		file  string
		data  string
		extra *zipped
	}{
		{name: "stylesheet import", file: "themes/Dusk/theme.css", data: `@import "other.css";`},
		{name: "climbing path", extra: &zipped{name: "themes/../secret", content: "x"}},
		{name: "link entry", extra: &zipped{name: "snippets/link.css", content: "target", mode: fs.ModeSymlink | 0o777}},
		{name: "packed bomb", file: "themes/Dusk/theme.css", data: strings.Repeat(" ", 5<<20)},
		{name: "unknown entry", extra: &zipped{name: "links.json", content: "[]"}},
		{name: "over limit file", file: "themes/Dusk/manifest.json", data: strings.Repeat(" ", ManifestMaxBytes+1)},
		{name: "unknown look field", file: "look.json", data: `{"mode":"system","name":"private"}`},
		{name: "trailing look data", file: "look.json", data: `{} {}`},
		{name: "duplicate entry", extra: &zipped{name: "LOOK.JSON", content: "{}"}},
		{name: "unknown asset", extra: &zipped{name: "themes/Dusk/run.js", content: "alert(1)"}},
		{name: "font bytes", extra: &zipped{name: "themes/Dusk/fake.woff2", content: "<html>"}},
		{name: "drawing entity", file: "icon-packs/Lines/catalog.svg", data: `<!DOCTYPE svg [<!ENTITY x SYSTEM "file:///etc/passwd">]><svg>&x;</svg>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			extras := []zipped{}
			if test.extra != nil {
				extras = append(extras, *test.extra)
			}
			mutated := repacked(t, raw, func(name string, content []byte) (string, []byte, bool) {
				if name == test.file {
					content = []byte(test.data)
				}
				return name, content, true
			}, extras...)
			_, err := s.ReadProfile(bytes.NewReader(mutated), int64(len(mutated)))
			require.ErrorIs(t, err, domain.ErrProfile)
		})
	}
	archive, _ := exported(t, c, owner)
	_, err := s.ReadProfile(bytes.NewReader(archive), int64(len(archive)))
	require.ErrorIs(t, err, domain.ErrProfile)
	small := *s
	small.limits.Packed = int64(len(raw) - 1)
	_, err = small.ReadProfile(bytes.NewReader(raw), int64(len(raw)))
	require.ErrorIs(t, err, domain.ErrProfile)
	small = *s
	small.limits.Entries = 1
	_, err = small.ReadProfile(bytes.NewReader(raw), int64(len(raw)))
	require.ErrorIs(t, err, domain.ErrProfile)
}

func TestProfiles_ApplyRollsBackFilesWhenSettingsFail(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	owner := newAccount(t, c, "rollback-source@example.org")
	fillProfileLibrary(t, c, owner)
	_, p := exportedProfile(t, c, owner)
	other := newAccount(t, c, "rollback-target@example.org")
	s := NewProfiles(c)
	preview, err := s.PreviewProfile(t.Context(), other, p)
	require.NoError(t, err)
	_, err = c.Database.DB.ExecContext(t.Context(), `CREATE TRIGGER refuse_profile BEFORE UPDATE ON user_appearances BEGIN SELECT RAISE(ABORT, 'test refusal'); END;`)
	require.NoError(t, err)
	require.Error(t, s.ApplyProfile(t.Context(), other, p, preview.Stamp))
	row, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), other.ID)
	require.NoError(t, err)
	assert.Equal(t, preview.Before, profileLook(row))
	for _, kind := range []AppearanceKind{AppearanceThemes, AppearanceSnippets, AppearanceIcons} {
		files, err := c.Appearance.List(c.Appearance.Own(other.UUID), kind)
		require.NoError(t, err)
		assert.Empty(t, files)
	}
}

// Both old archive imports and new profiles share installers, which must keep a competing file.
func TestProfiles_ConcurrentInstallKeepsFirstFile(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	owner := newAccount(t, c, "concurrent-profile@example.org")
	own := c.Appearance.Own(owner.UUID)
	var wg sync.WaitGroup
	for _, kind := range []string{"snippet", "pack"} {
		results := make(chan error, 2)
		for i := range 2 {
			wg.Go(func() {
				if kind == "snippet" {
					results <- c.Archives.installSnippet(own, domain.ArchiveFile{Name: "race.css", Data: []byte(strings.Repeat(" ", i) + ".x {}")})
					return
				}
				_, err := c.IconPacks.Install(owner.UUID, own, []ZipEntry{{Name: ThemeManifest, Data: []byte(`{"name":"Race","version":"1"}`)}, {Name: "link.svg", Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h1"/></svg>`)}})
				results <- err
			})
		}
		wg.Wait()
		close(results)
		successes := 0
		for err := range results {
			if err == nil {
				successes++
			}
		}
		assert.Equal(t, 1, successes, kind)
	}
}
