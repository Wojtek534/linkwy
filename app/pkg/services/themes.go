package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/data"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Theme failures a page can explain beside a field.
var (
	ErrThemeExists  = errors.New("a theme of that name is installed: remove it first")
	ErrThemeStale   = errors.New("this theme changed since you opened it; reload before saving")
	ErrThemeInstall = errors.New("the theme is refused")
)

// themeWrites protects the version check and app writes across all handlers. Changes from an outside
// editor are detected from the stylesheet's bytes; an outside editor does not participate in this lock.
var themeWrites sync.Mutex

// Theme is one installed theme, with the scope that decides which actions its list offers.
type Theme struct {
	Manifest
	Scope AppearanceScope
}

// Themes assembles theme operations from the signed readers and store. shared is fixed by the admin
// handler at construction, never by a request field.
type Themes struct {
	store  *AppearanceStore
	shared bool
}

// NewThemes returns theme operations for an account, or for the admin's shared folder.
func NewThemes(store *AppearanceStore, shared bool) *Themes {
	return &Themes{store: store, shared: shared}
}

func (s *Themes) own(userID uuid.UUID) AppearanceScope {
	if s.shared {
		return s.store.Shared()
	}
	return s.store.Own(userID)
}

// List returns shipped, shared and own themes, each group by name. A nearer name hides a farther one.
func (s *Themes) List(ctx context.Context, userID uuid.UUID) ([]Theme, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	scopes := s.store.Scopes(userID, AppearanceThemes)
	if s.shared {
		scopes = []AppearanceScope{s.store.Shared(), s.store.Shipped()}
	}
	seen := map[string]bool{domain.DefaultTheme: true}
	groups := make([][]Theme, len(scopes))
	for i, scope := range scopes {
		entries, err := s.store.List(scope, AppearanceThemes)
		if err != nil {
			return nil, fmt.Errorf("listing themes: %w", err)
		}
		for _, entry := range entries {
			if !entry.Folder || seen[entry.Name] {
				continue
			}
			manifest, err := s.store.ReadManifest(scope, AppearanceThemes, entry.Name)
			if err != nil {
				continue
			} // an incomplete folder is no installed theme
			files, err := s.store.List(scope, AppearanceThemes, entry.Name)
			if err != nil || !slices.ContainsFunc(files, func(file AppearanceEntry) bool { return !file.Folder && file.Name == ThemeStylesheet }) {
				continue
			} // management needs identity, not readable CSS; owners can remove oversized files
			seen[entry.Name] = true
			groups[i] = append(groups[i], Theme{Manifest: manifest, Scope: scope})
		}
	}
	themes := []Theme{{Manifest: Manifest{Name: domain.DefaultTheme, Author: "Linkwy"}, Scope: s.store.Shipped()}}
	for i, group := range slices.Backward(groups) {
		themes = append(themes, group...)
		if scopes[i].Shipped() {
			slices.SortFunc(themes, func(a, b Theme) int { return strings.Compare(a.Name, b.Name) })
		}
	}
	return themes, nil
}

// Find returns an accessible theme, or a not-found error without disclosing any other account's files.
func (s *Themes) Find(ctx context.Context, userID uuid.UUID, name string) (Theme, error) {
	themes, err := s.List(ctx, userID)
	if err != nil {
		return Theme{}, err
	}
	for _, theme := range themes {
		if theme.Name == name {
			return theme, nil
		}
	}
	return Theme{}, fs.ErrNotExist
}

// Writable reports whether this handler owns the theme's scope.
func (s *Themes) Writable(userID uuid.UUID, theme Theme) bool {
	return !theme.Scope.Shipped() && theme.Scope == s.own(userID)
}

// Install validates all entries before writing any file; it never replaces an installed name. entries
// come from ReadZip; all parsing of outside bytes is delegated to the signed readers.
func (s *Themes) Install(ctx context.Context, userID uuid.UUID, entries []ZipEntry) (string, error) {
	themeWrites.Lock()
	defer themeWrites.Unlock()
	manifest, err := InstallManifest(entries)
	if err != nil {
		return "", err
	}
	if err := s.available(userID, manifest.Name); err != nil {
		return "", err
	}
	stylesheet := false
	for _, entry := range entries {
		if entry.Name == ThemeManifest {
			continue
		}
		contentType, known := AppearanceContentType(entry.Name)
		if !known {
			return "", fmt.Errorf("%w: %s is not a supported file", ErrThemeInstall, entry.Name)
		}
		if err := CheckAppearanceContent(entry.Name, entry.Data); err != nil {
			return "", fmt.Errorf("%w: %w", ErrThemeInstall, err)
		}
		if strings.HasPrefix(contentType, "text/css") {
			if err := ScanCSS(string(entry.Data)); err != nil {
				return "", fmt.Errorf("%s: %w", entry.Name, err)
			}
		}
		if entry.Name == ThemeStylesheet {
			stylesheet = true
		}
	}
	if !stylesheet {
		return "", fmt.Errorf("%w: theme.css is required", ErrThemeInstall)
	}
	return s.writeNew(ctx, userID, manifest.Name, entries)
}

// Create starts a theme from the semantic values the theme API reference is generated from.
func (s *Themes) Create(ctx context.Context, userID uuid.UUID, name string) (string, error) {
	themeWrites.Lock()
	defer themeWrites.Unlock()
	if err := CheckAppearanceName(name); err != nil {
		return "", err
	}
	if err := s.available(userID, name); err != nil {
		return "", err
	}
	source, err := data.Files.ReadFile("theme-template.css")
	if err != nil {
		return "", fmt.Errorf("reading the new theme's stylesheet: %w", err)
	}
	manifest, err := json.Marshal(Manifest{Name: name, Version: "1.0.0"})
	if err != nil {
		return "", fmt.Errorf("writing the new theme's manifest: %w", err)
	}
	return s.writeNew(ctx, userID, name, []ZipEntry{{Name: ThemeStylesheet, Data: source}, {Name: ThemeManifest, Data: manifest}})
}

func (s *Themes) available(userID uuid.UUID, name string) error {
	if name == domain.DefaultTheme {
		return ErrThemeExists
	}
	if _, ok := s.store.Find(userID, AppearanceThemes, name); ok {
		return ErrThemeExists
	}
	// Admin installs must also refuse a partial folder in the shared scope.
	if _, err := s.store.Stamp(s.own(userID), AppearanceThemes, name); err == nil {
		return ErrThemeExists
	}
	if err := s.store.Room(s.own(userID), AppearanceThemes); err != nil {
		return fmt.Errorf("%w: %w", ErrThemeInstall, err)
	}
	return nil
}

func (s *Themes) writeNew(ctx context.Context, userID uuid.UUID, name string, entries []ZipEntry) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// Keep the manifest last: interrupted installs are never listed as complete.
	entries = slices.Clone(entries)
	slices.SortStableFunc(entries, func(a, b ZipEntry) int {
		if a.Name == b.Name {
			return 0
		}
		if a.Name == ThemeManifest {
			return 1
		}
		if b.Name == ThemeManifest {
			return -1
		}
		return strings.Compare(a.Name, b.Name)
	})
	for _, entry := range entries {
		if err := s.store.WriteFile(s.own(userID), AppearanceThemes, entry.Data, name, entry.Name); err != nil {
			cleanup := s.store.Remove(s.own(userID), AppearanceThemes, name)
			return "", errors.Join(err, cleanup)
		}
	}
	return name, nil
}

// Remove takes away only a theme this handler owns.
func (s *Themes) Remove(ctx context.Context, userID uuid.UUID, name string) error {
	themeWrites.Lock()
	defer themeWrites.Unlock()
	theme, err := s.Find(ctx, userID, name)
	if err != nil {
		return err
	}
	if !s.Writable(userID, theme) {
		return fs.ErrNotExist
	}
	return s.store.Remove(theme.Scope, AppearanceThemes, name)
}

// Source returns the stylesheet and its version; the built-in theme shows the reference's starting values.
func (s *Themes) Source(ctx context.Context, userID uuid.UUID, name string) (Theme, string, string, error) {
	themeWrites.Lock()
	defer themeWrites.Unlock()
	return s.source(ctx, userID, name)
}

// source reads text and its content version under the same lock used by app writes.
func (s *Themes) source(ctx context.Context, userID uuid.UUID, name string) (Theme, string, string, error) {
	theme, err := s.Find(ctx, userID, name)
	if err != nil {
		return Theme{}, "", "", err
	}
	if name == domain.DefaultTheme {
		source, err := data.Files.ReadFile("theme-template.css")
		return theme, string(source), "builtin", err
	}
	source, _, err := s.store.ReadFile(theme.Scope, AppearanceThemes, CSSMaxBytes, name, ThemeStylesheet)
	if err != nil {
		return Theme{}, "", "", err
	}
	return theme, string(source), stylesheetVersion(source), nil
}

// Save checks the content version and scanner before replacing the stylesheet and returns its new version.
func (s *Themes) Save(ctx context.Context, userID uuid.UUID, name, version, source string) (string, error) {
	themeWrites.Lock()
	defer themeWrites.Unlock()
	theme, _, current, err := s.source(ctx, userID, name)
	if err != nil {
		return "", err
	}
	if !s.Writable(userID, theme) {
		return "", fs.ErrNotExist
	}
	if version == "" || version != current {
		return "", ErrThemeStale
	}
	if err := ScanCSS(source); err != nil {
		return "", err
	}
	if err := s.store.WriteFile(theme.Scope, AppearanceThemes, []byte(source), name, ThemeStylesheet); err != nil {
		return "", err
	}
	return stylesheetVersion([]byte(source)), nil
}

// stylesheetVersion identifies exactly the bytes an editor opened, independent of other files' timestamps.
func stylesheetVersion(source []byte) string { return fmt.Sprintf("%x", sha256.Sum256(source)) }
