package services

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Expected snippet failures that the page can explain while preserving the saved file.
var (
	ErrSnippetStale  = errors.New("this snippet changed since you opened it; reload before saving")
	ErrSnippetLimit  = errors.New("too many enabled snippets")
	ErrSnippetExists = errors.New("a snippet of that name exists; choose another name")
	ErrSnippetOrder  = errors.New("the order must contain each enabled snippet once; reload and try again")
)

// snippetWrites serializes file versions and read-modify-write updates of the enabled order.
var snippetWrites sync.Mutex

// Snippet is an owned CSS file and whether the account loads it, in the order shown on Appearance.
type Snippet struct {
	Name    string
	Enabled bool
}

// Snippets binds the file scope to the authenticated account. Its methods still require that account's
// database ID, so a mismatched identity cannot write either the files or the account's row.
type Snippets struct {
	store      *AppearanceStore
	appearance adapter.AppearanceRepository
	ownerID    int
	ownerUUID  uuid.UUID
}

// NewSnippets returns operations for the authenticated account; it holds no request context or cache.
func NewSnippets(store *AppearanceStore, appearance adapter.AppearanceRepository, owner *ent.User) *Snippets {
	s := &Snippets{store: store, appearance: appearance}
	if owner != nil {
		s.ownerID, s.ownerUUID = owner.ID, owner.UUID
	}
	return s
}

func (s *Snippets) check(userID int) error {
	if userID <= 0 || userID != s.ownerID || s.ownerUUID == uuid.Nil {
		return fs.ErrNotExist
	}
	return nil
}

func snippetFile(name string) error {
	if CheckAppearanceName(name) != nil || !strings.HasSuffix(name, ".css") {
		return fs.ErrNotExist
	}
	return nil
}

// List returns enabled files in their cascade order, then disabled files by name. Missing enabled files
// are omitted, so a file removed in an outside editor never produces a broken control or stylesheet link.
func (s *Snippets) List(ctx context.Context, userID int) ([]Snippet, error) {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	return s.list(ctx, userID)
}

func (s *Snippets) list(ctx context.Context, userID int) ([]Snippet, error) {
	if err := s.check(userID); err != nil {
		return nil, err
	}
	kept, err := s.appearance.GetAppearance(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("reading the snippet order: %w", err)
	}
	entries, err := s.store.List(s.store.Own(s.ownerUUID), AppearanceSnippets)
	if err != nil {
		return nil, err
	}
	files := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if !entry.Folder && snippetFile(entry.Name) == nil {
			files[entry.Name] = true
		}
	}
	result := make([]Snippet, 0, len(files))
	for _, name := range kept.Snippets {
		if files[name] {
			result = append(result, Snippet{Name: name, Enabled: true})
			delete(files, name)
		}
	}
	for _, entry := range entries {
		if files[entry.Name] {
			result = append(result, Snippet{Name: entry.Name})
		}
	}
	return result, nil
}

// Create writes an empty, disabled snippet without replacing a file; it accepts a name with or without .css.
func (s *Snippets) Create(ctx context.Context, userID int, name string) (string, error) {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	if err := s.check(userID); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !strings.HasSuffix(name, ".css") {
		name += ".css"
	}
	if err := CheckAppearanceName(name); err != nil {
		return "", err
	}
	own := s.store.Own(s.ownerUUID)
	if _, err := s.store.Stamp(own, AppearanceSnippets, name); err == nil {
		return "", ErrSnippetExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := s.store.Room(own, AppearanceSnippets); err != nil {
		return "", err
	}
	kept, err := s.appearance.GetAppearance(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("reading the snippet order: %w", err)
	}
	if slices.Contains(kept.Snippets, name) {
		// The old file is already absent. Disable its orphaned name before writing a replacement, so even
		// a failed file write and retry cannot briefly enable newly typed CSS.
		names := slices.DeleteFunc(slices.Clone(kept.Snippets), func(value string) bool { return value == name })
		if err := s.appearance.SetSnippets(ctx, userID, names); err != nil {
			return "", err
		}
	}
	if err := s.store.WriteFile(own, AppearanceSnippets, nil, name); err != nil {
		return "", err
	}
	return name, nil
}

// Source reads source and version together under the same lock used by app saves.
func (s *Snippets) Source(ctx context.Context, userID int, name string) (string, string, error) {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	return s.source(ctx, userID, name)
}

func (s *Snippets) source(ctx context.Context, userID int, name string) (string, string, error) {
	if err := s.check(userID); err != nil {
		return "", "", err
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	if err := snippetFile(name); err != nil {
		return "", "", err
	}
	own := s.store.Own(s.ownerUUID)
	raw, _, err := s.store.ReadFile(own, AppearanceSnippets, CSSMaxBytes, name)
	if err != nil {
		return "", "", err
	}
	return string(raw), stylesheetVersion(raw), nil
}

// Save scans the source and rejects a version made stale by any change to the bytes an editor opened.
func (s *Snippets) Save(ctx context.Context, userID int, name, text, version string) (string, error) {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	_, current, err := s.source(ctx, userID, name)
	if err != nil {
		return "", err
	}
	if version == "" || version != current {
		return "", ErrSnippetStale
	}
	if err := ScanCSS(text); err != nil {
		return "", err
	}
	own := s.store.Own(s.ownerUUID)
	if err := s.store.WriteFile(own, AppearanceSnippets, []byte(text), name); err != nil {
		return "", err
	}
	return stylesheetVersion([]byte(text)), nil
}

func enabledSnippets(list []Snippet) []string {
	names := make([]string, 0, len(list))
	for _, snippet := range list {
		if snippet.Enabled {
			names = append(names, snippet.Name)
		}
	}
	return names
}

// SetEnabled changes an absolute switch state, preserving the order of every other enabled file.
func (s *Snippets) SetEnabled(ctx context.Context, userID int, name string, on bool) error {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	list, err := s.list(ctx, userID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(list, func(snippet Snippet) bool { return snippet.Name == name }) {
		return fs.ErrNotExist
	}
	if on {
		source, _, err := s.source(ctx, userID, name)
		if err != nil {
			return err
		}
		if err := ScanCSS(source); err != nil {
			return err
		}
	}
	names := enabledSnippets(list)
	if on && !slices.Contains(names, name) {
		if len(names) >= domain.AppearanceSnippetsMax {
			return fmt.Errorf("%w: at most %d may be switched on", ErrSnippetLimit, domain.AppearanceSnippetsMax)
		}
		names = append(names, name)
	}
	if !on {
		names = slices.DeleteFunc(names, func(value string) bool { return value == name })
	}
	return s.appearance.SetSnippets(ctx, userID, names)
}

// SetOrder accepts exactly the enabled names, all of which must belong to this account.
func (s *Snippets) SetOrder(ctx context.Context, userID int, names []string) error {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	list, err := s.list(ctx, userID)
	if err != nil {
		return err
	}
	active := enabledSnippets(list)
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !slices.ContainsFunc(list, func(snippet Snippet) bool { return snippet.Name == name }) {
			return fs.ErrNotExist
		}
		if seen[name] || !slices.Contains(active, name) {
			return ErrSnippetOrder
		}
		seen[name] = true
	}
	if len(names) != len(active) {
		return ErrSnippetOrder
	}
	return s.appearance.SetSnippets(ctx, userID, slices.Clone(names))
}

// Remove disables the snippet before removing its owned file, so an unsuccessful file removal cannot
// leave a stylesheet switched on. The file remains available for a retry if removing it fails.
func (s *Snippets) Remove(ctx context.Context, userID int, name string) error {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	list, err := s.list(ctx, userID)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(list, func(snippet Snippet) bool { return snippet.Name == name }) {
		return fs.ErrNotExist
	}
	names := slices.DeleteFunc(enabledSnippets(list), func(value string) bool { return value == name })
	if err := s.appearance.SetSnippets(ctx, userID, names); err != nil {
		return err
	}
	return s.store.Remove(s.store.Own(s.ownerUUID), AppearanceSnippets, name)
}
