package services

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

// Profiles moves appearance alone through the existing store, installers and repository setters.
type Profiles struct {
	orm     *ent.Client
	store   *AppearanceStore
	packs   *IconPacks
	version string
	limits  ArchiveLimits
}

// NewProfiles returns profile operations bounded by the appearance upload cap.
func NewProfiles(c *Container) *Profiles {
	limits := NewArchiveLimits(c.Config.Upload.AppearanceBytes())
	// A look fits the appearance budget unpacked too, as an individual install does.
	limits.Unpacked = limits.Packed
	return &Profiles{orm: c.ORM, store: c.Appearance, packs: c.IconPacks, version: c.Version, limits: limits}
}

// ReadProfile checks a whole ZIP before returning any installable file. It shares the archive's
// entry, ratio and per-file budgets, with the smaller appearance upload budget.
func (s *Profiles) ReadProfile(file io.ReaderAt, size int64) (*domain.Profile, error) {
	if size <= 0 || size > s.limits.Packed {
		return nil, domain.ErrProfile
	}
	packed, err := zip.NewReader(file, size)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, fmt.Errorf("%w: %w", domain.ErrProfile, err)
	}
	if len(packed.File) > s.limits.Entries {
		return nil, domain.ErrProfile
	}
	p := &domain.Profile{}
	budget := min(s.limits.Unpacked, size*s.limits.Ratio)
	seen := map[string]bool{}
	for _, entry := range packed.File {
		name := entry.Name
		if !utf8.ValidString(name) || strings.ContainsAny(name, "\\\x00") || strings.HasPrefix(name, "/") || entry.Mode()&fs.ModeType&^fs.ModeDir != 0 {
			return nil, domain.ErrProfile
		}
		folded := strings.ToLower(name)
		if seen[folded] {
			return nil, fmt.Errorf("%w: duplicate entry %q", domain.ErrProfile, name)
		}
		seen[folded] = true
		folder := entry.Mode().IsDir() || strings.HasSuffix(name, "/")
		parts := strings.Split(strings.TrimSuffix(name, "/"), "/")
		for _, part := range parts {
			if CheckAppearanceName(part) != nil {
				return nil, domain.ErrProfile
			}
		}
		if folder {
			if len(parts) > 2 || !slices.Contains([]string{domain.ProfileThemesDir, domain.ProfileSnippetsDir, domain.ProfilePacksDir}, parts[0]) || len(parts) == 2 && parts[0] == domain.ProfileSnippetsDir {
				return nil, domain.ErrProfile
			}
			continue
		}
		limit := min(budget, int64(AppearanceFileMax))
		if len(parts) == 1 || parts[len(parts)-1] == ThemeManifest {
			limit = min(limit, int64(ManifestMaxBytes))
		}
		content, err := readZipFile(entry, limit)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrProfile, err)
		}
		budget -= int64(len(content))
		switch {
		case name == domain.ProfileManifestFile:
			err = profileJSON(content, &p.Manifest)
		case name == domain.ProfileLookFile:
			err = profileJSON(content, &p.Look)
		case len(parts) == 2 && parts[0] == domain.ProfileSnippetsDir:
			p.Snippets = append(p.Snippets, domain.ArchiveFile{Name: parts[1], Data: content})
		case len(parts) == 3 && (parts[0] == domain.ProfileThemesDir || parts[0] == domain.ProfilePacksDir):
			folders := &p.Themes
			if parts[0] == domain.ProfilePacksDir {
				folders = &p.IconPacks
			}
			if len(*folders) == 0 {
				*folders = append(*folders, domain.ArchiveFolder{Name: parts[1]})
			}
			if (*folders)[0].Name != parts[1] {
				return nil, domain.ErrProfile
			}
			(*folders)[0].Files = append((*folders)[0].Files, domain.ArchiveFile{Name: parts[2], Data: content})
		default:
			return nil, fmt.Errorf("%w: unknown entry %q", domain.ErrProfile, name)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", domain.ErrProfile, name, err)
		}
	}
	if !seen[domain.ProfileManifestFile] || !seen[domain.ProfileLookFile] {
		return nil, domain.ErrProfile
	}
	if err := validateProfile(p); err != nil {
		return nil, err
	}
	// Empty directory entries must also belong to the selected look.
	for name := range seen {
		if !strings.HasSuffix(name, "/") {
			continue
		}
		parts := strings.Split(strings.TrimSuffix(name, "/"), "/")
		if len(parts) == 2 && !strings.EqualFold(parts[1], p.Look.Theme) && parts[0] == domain.ProfileThemesDir || len(parts) == 2 && !strings.EqualFold(parts[1], p.Look.IconPack) && parts[0] == domain.ProfilePacksDir {
			return nil, domain.ErrProfile
		}
	}
	return p, nil
}

func profileJSON(content []byte, target any) error {
	d := json.NewDecoder(bytes.NewReader(content))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return domain.ErrProfile
	}
	return nil
}

func profileEntries(folder domain.ArchiveFolder) []ZipEntry {
	entries := make([]ZipEntry, 0, len(folder.Files))
	for _, file := range folder.Files {
		entries = append(entries, ZipEntry{Name: file.Name, Data: file.Data})
	}
	return entries
}

func validateProfile(p *domain.Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	for _, name := range append([]string{p.Look.Theme, p.Look.IconPack}, p.Look.Snippets...) {
		if CheckAppearanceName(name) != nil {
			return domain.ErrProfile
		}
	}
	for _, file := range p.Snippets {
		if err := snippetFile(file.Name); err != nil {
			return fmt.Errorf("%w: %w", domain.ErrProfile, err)
		}
		if err := ScanCSS(string(file.Data)); err != nil {
			return fmt.Errorf("%w: %w", domain.ErrProfile, err)
		}
	}
	for _, group := range []struct {
		folders []domain.ArchiveFolder
		icons   bool
	}{{p.Themes, false}, {p.IconPacks, true}} {
		for _, folder := range group.folders {
			if len(folder.Files) > AppearanceFolderMax || folder.Name == domain.DefaultTheme && !group.icons || strings.EqualFold(folder.Name, BuiltInIconPack) && group.icons {
				return domain.ErrProfile
			}
			manifest, err := InstallManifest(profileEntries(folder))
			if err != nil || manifest.Name != folder.Name {
				return fmt.Errorf("%w: folder manifest does not match %q", domain.ErrProfile, folder.Name)
			}
			seen := map[string]bool{}
			primary := false
			for _, file := range folder.Files {
				folded := strings.ToLower(file.Name)
				if CheckAppearanceName(file.Name) != nil || seen[folded] || len(file.Data) > AppearanceFileMax {
					return domain.ErrProfile
				}
				seen[folded] = true
				if file.Name == ThemeManifest {
					continue
				}
				if group.icons {
					name, ok := strings.CutSuffix(file.Name, drawingSuffix)
					if !ok || !IsIconName(name) {
						return domain.ErrProfile
					}
					if _, err := CleanSVG(file.Data, drawingPrefixOf(folder.Name, file.Name)); err != nil {
						return fmt.Errorf("%w: %w", domain.ErrProfile, err)
					}
					primary = true
				} else {
					if err := CheckAppearanceContent(file.Name, file.Data); err != nil {
						return fmt.Errorf("%w: %w", domain.ErrProfile, err)
					}
					if strings.HasSuffix(strings.ToLower(file.Name), ".css") {
						if err := ScanCSS(string(file.Data)); err != nil {
							return fmt.Errorf("%w: %w", domain.ErrProfile, err)
						}
					}
					if file.Name == ThemeStylesheet {
						primary = true
					}
				}
			}
			if !primary {
				return fmt.Errorf("%w: missing stylesheet or drawings", domain.ErrProfile)
			}
		}
	}
	return nil
}

func profileLook(row *ent.UserAppearance) domain.ArchiveAppearance {
	size := 0
	if row.FontSize != nil {
		size = *row.FontSize
	}
	return domain.ArchiveAppearance{Mode: row.Mode, Theme: row.Theme, AccentColor: row.AccentColor, FontInterface: row.FontInterface, FontText: row.FontText, FontMonospace: row.FontMonospace, FontSize: size, Snippets: slices.Clone(row.Snippets), IconPack: row.IconPack, NoteWidth: row.NoteWidth, NoteSpacing: row.NoteSpacing, NoteHeadings: row.NoteHeadings, NoteCode: row.NoteCode}
}

// WriteProfile exports only selected owned assets, retaining their bytes. Shared and shipped assets
// travel by name. The complete result is read back before a byte is sent to the caller.
func (s *Profiles) WriteProfile(ctx context.Context, owner *ent.User, w io.Writer) error {
	row, err := repository.NewAppearanceRepository(s.orm).GetAppearance(ctx, owner.ID)
	if err != nil {
		return err
	}
	p := &domain.Profile{Manifest: domain.ProfileManifest{Kind: "profile", Format: domain.ProfileFormat, AppVersion: s.version, WrittenAt: time.Now().UTC()}, Look: profileLook(row)}
	own := s.store.Own(owner.UUID)
	budget := s.limits.Unpacked
	for _, group := range []struct {
		kind    AppearanceKind
		name    string
		folders *[]domain.ArchiveFolder
	}{{AppearanceThemes, p.Look.Theme, &p.Themes}, {AppearanceIcons, p.Look.IconPack, &p.IconPacks}} {
		scope, found := s.store.Find(owner.UUID, group.kind, group.name)
		if !found || scope != own {
			continue
		}
		files, err := s.store.List(own, group.kind, group.name)
		if err != nil {
			return err
		}
		if len(files) > AppearanceFolderMax {
			return domain.ErrProfile
		}
		folder := domain.ArchiveFolder{Name: group.name}
		for _, file := range files {
			if file.Folder {
				return fmt.Errorf("%w: nested appearance folder", domain.ErrProfile)
			}
			content, _, err := s.store.ReadFile(own, group.kind, min(budget, int64(AppearanceFileMax)), group.name, file.Name)
			if err != nil {
				return err
			}
			budget -= int64(len(content))
			folder.Files = append(folder.Files, domain.ArchiveFile{Name: file.Name, Data: content})
		}
		*group.folders = append(*group.folders, folder)
	}
	for _, name := range p.Look.Snippets {
		content, _, err := s.store.ReadFile(own, AppearanceSnippets, min(budget, int64(CSSMaxBytes)), name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		budget -= int64(len(content))
		p.Snippets = append(p.Snippets, domain.ArchiveFile{Name: name, Data: content})
	}
	var entries []ZipEntry
	for _, document := range []struct {
		name  string
		value any
	}{{domain.ProfileManifestFile, p.Manifest}, {domain.ProfileLookFile, p.Look}} {
		data, err := json.Marshal(document.value)
		if err != nil {
			return err
		}
		entries = append(entries, ZipEntry{Name: document.name, Data: data})
	}
	for _, group := range []struct {
		name    string
		folders []domain.ArchiveFolder
	}{{domain.ProfileThemesDir, p.Themes}, {domain.ProfilePacksDir, p.IconPacks}} {
		for _, folder := range group.folders {
			for _, file := range folder.Files {
				entries = append(entries, ZipEntry{Name: group.name + "/" + folder.Name + "/" + file.Name, Data: file.Data})
			}
		}
	}
	for _, file := range p.Snippets {
		entries = append(entries, ZipEntry{Name: domain.ProfileSnippetsDir + "/" + file.Name, Data: file.Data})
	}
	var unpacked int64
	for _, entry := range entries {
		unpacked += int64(len(entry.Data))
	}
	var output bytes.Buffer
	packed := zip.NewWriter(&output)
	if err := writeProfileEntries(packed, entries); err != nil {
		return err
	}
	if unpacked > int64(output.Len())*s.limits.Ratio {
		// Literal-only deflate fits the reader's expansion budget even for repetitive stylesheets.
		output.Reset()
		packed = zip.NewWriter(&output)
		packed.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(w, flate.HuffmanOnly)
		})
		if err := writeProfileEntries(packed, entries); err != nil {
			return err
		}
	}
	if _, err := s.ReadProfile(bytes.NewReader(output.Bytes()), int64(output.Len())); err != nil {
		return err
	}
	_, err = w.Write(output.Bytes())
	return err
}

func writeProfileEntries(packed *zip.Writer, entries []ZipEntry) error {
	for _, entry := range entries {
		file, err := packed.Create(entry.Name)
		if err != nil {
			return err
		}
		if _, err := file.Write(entry.Data); err != nil {
			return err
		}
	}
	return packed.Close()
}

// ProfilePreview is the effective choices and an explicit account of files and fallbacks.
type ProfilePreview struct {
	Before  domain.ArchiveAppearance
	After   domain.ArchiveAppearance
	Files   []string
	Notices []string
	Stamp   string
}

// PreviewProfile resolves collisions without replacing them and names missing choices before applying.
func (s *Profiles) PreviewProfile(ctx context.Context, owner *ent.User, p *domain.Profile) (ProfilePreview, error) {
	if err := validateProfile(p); err != nil {
		return ProfilePreview{}, err
	}
	row, err := repository.NewAppearanceRepository(s.orm).GetAppearance(ctx, owner.ID)
	if err != nil {
		return ProfilePreview{}, err
	}
	preview := ProfilePreview{Before: profileLook(row), After: p.Look}
	stamps := []string{}
	has := func(kind AppearanceKind, name string, bundled bool) bool {
		scope, found := s.store.Find(owner.UUID, kind, name)
		if found {
			stamp, err := s.store.Stamp(scope, kind, name)
			if err != nil {
				found = false
			} else {
				stamps = append(stamps, string(kind)+"/"+name+":"+stamp)
			}
		}
		if bundled {
			action := "Install "
			if found {
				action = "Keep installed "
			}
			label := string(kind)
			if kind == AppearanceIcons {
				label = domain.ProfilePacksDir
			}
			if kind == AppearanceSnippets {
				preview.Files = append(preview.Files, action+label+"/"+name)
			} else {
				folders := p.Themes
				if kind == AppearanceIcons {
					folders = p.IconPacks
				}
				if found {
					preview.Files = append(preview.Files, action+label+"/"+name)
					action = "Skip incoming "
				}
				for _, folder := range folders {
					for _, file := range folder.Files {
						preview.Files = append(preview.Files, action+label+"/"+name+"/"+file.Name)
					}
				}
			}
		}
		return found || bundled
	}
	if p.Look.Theme != domain.DefaultTheme && !has(AppearanceThemes, p.Look.Theme, len(p.Themes) > 0) {
		preview.Notices = append(preview.Notices, "Theme "+p.Look.Theme+" is missing; use Linkwy.")
		preview.After.Theme = domain.DefaultTheme
	}
	if p.Look.IconPack != domain.DefaultIconPack && !has(AppearanceIcons, p.Look.IconPack, len(p.IconPacks) > 0) {
		preview.Notices = append(preview.Notices, "Icon pack "+p.Look.IconPack+" is missing; use Linkwy.")
		preview.After.IconPack = domain.DefaultIconPack
	}
	preview.After.Snippets = []string{}
	for _, name := range p.Look.Snippets {
		bundled := slices.ContainsFunc(p.Snippets, func(file domain.ArchiveFile) bool { return file.Name == name })
		if has(AppearanceSnippets, name, bundled) {
			// A kept file is outside input too; it must pass before being enabled.
			if _, found := s.store.Find(owner.UUID, AppearanceSnippets, name); found {
				data, _, err := s.store.ReadFile(s.store.Own(owner.UUID), AppearanceSnippets, CSSMaxBytes, name)
				if err != nil {
					return ProfilePreview{}, err
				}
				if err := ScanCSS(string(data)); err != nil {
					return ProfilePreview{}, err
				}
			}
			preview.After.Snippets = append(preview.After.Snippets, name)
		} else {
			preview.Notices = append(preview.Notices, "Snippet "+name+" is missing; leave it off.")
		}
	}
	data, err := json.Marshal(struct {
		Preview ProfilePreview
		Stamps  []string
	}{preview, stamps})
	if err != nil {
		return ProfilePreview{}, err
	}
	preview.Stamp = stylesheetVersion(data)
	return preview, nil
}

var profileWrites sync.Mutex

// ApplyProfile validates again, refuses a stale preview, installs through the existing installers and
// commits all appearance setters together. No library repository is called.
func (s *Profiles) ApplyProfile(ctx context.Context, owner *ent.User, p *domain.Profile, stamp string) error {
	profileWrites.Lock()
	defer profileWrites.Unlock()
	preview, err := s.PreviewProfile(ctx, owner, p)
	if err != nil {
		return err
	}
	if stamp == "" || stamp != preview.Stamp {
		return fmt.Errorf("%w: your appearance or files changed; preview the profile again", domain.ErrProfile)
	}
	own := s.store.Own(owner.UUID)
	installed := []struct {
		kind AppearanceKind
		name string
	}{}
	rollbackFiles := func() error {
		var cleanup error
		for _, file := range installed {
			cleanup = errors.Join(cleanup, s.store.Remove(own, file.kind, file.name))
		}
		return cleanup
	}
	install := func() error {
		for _, folder := range p.Themes {
			if _, found := s.store.Find(owner.UUID, AppearanceThemes, folder.Name); found {
				continue
			}
			if _, err := NewThemes(s.store, false).Install(ctx, owner.UUID, profileEntries(folder)); err != nil {
				return err
			}
			installed = append(installed, struct {
				kind AppearanceKind
				name string
			}{AppearanceThemes, folder.Name})
		}
		for _, folder := range p.IconPacks {
			if _, found := s.store.Find(owner.UUID, AppearanceIcons, folder.Name); found {
				continue
			}
			if _, err := s.packs.Install(owner.UUID, own, profileEntries(folder)); err != nil {
				return err
			}
			installed = append(installed, struct {
				kind AppearanceKind
				name string
			}{AppearanceIcons, folder.Name})
		}
		for _, file := range p.Snippets {
			if _, found := s.store.Find(owner.UUID, AppearanceSnippets, file.Name); found {
				continue
			}
			if err := (&Archives{store: s.store}).installSnippet(own, file); err != nil {
				return err
			}
			installed = append(installed, struct {
				kind AppearanceKind
				name string
			}{AppearanceSnippets, file.Name})
		}
		return nil
	}
	if err := install(); err != nil {
		return errors.Join(err, rollbackFiles())
	}
	if err := s.setLook(ctx, owner.ID, preview.After); err != nil {
		return errors.Join(err, rollbackFiles())
	}
	return nil
}

func (s *Profiles) setLook(ctx context.Context, userID int, look domain.ArchiveAppearance) (err error) {
	tx, err := s.orm.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if e := tx.Rollback(); e != nil && !errors.Is(e, sql.ErrTxDone) {
			err = errors.Join(err, e)
		}
	}()
	repo := repository.NewAppearanceRepository(tx.Client())
	for _, set := range []func() error{
		func() error { return repo.SetMode(ctx, userID, look.Mode) },
		func() error { return repo.SetTheme(ctx, userID, look.Theme) },
		func() error {
			return repo.SetQuick(ctx, userID, domain.AppearanceParams{AccentColor: look.AccentColor, FontInterface: look.FontInterface, FontText: look.FontText, FontMonospace: look.FontMonospace, FontSize: look.FontSize})
		},
		func() error {
			return repo.SetNote(ctx, userID, domain.NoteDisplay{Width: look.NoteWidth, Spacing: look.NoteSpacing, Headings: look.NoteHeadings, Code: look.NoteCode})
		},
		func() error { return repo.SetSnippets(ctx, userID, look.Snippets) },
		func() error { return repo.SetIconPack(ctx, userID, look.IconPack) },
	} {
		if err := set(); err != nil {
			return err
		}
	}
	return tx.Commit()
}
