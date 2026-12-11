package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ProfileFormat is the look-only archive format this program writes and reads.
const ProfileFormat = 1

// The entries at the top of a profile archive.
const (
	ProfileManifestFile = "manifest.json"
	ProfileLookFile     = "look.json"
	ProfileThemesDir    = "themes"
	ProfileSnippetsDir  = "snippets"
	ProfilePacksDir     = "icon-packs"
)

// ErrProfile reports an invalid or unsupported look-only archive.
var ErrProfile = errors.New("the profile is refused")

// ProfileManifest identifies a profile without account or installation information.
type ProfileManifest struct {
	Kind       string    `json:"kind"`
	Format     int       `json:"format"`
	AppVersion string    `json:"app_version"`
	WrittenAt  time.Time `json:"written_at"`
}

// Profile carries appearance choices and only the owned files those choices name.
// ArchiveAppearance contains no library data, account identity or service switches.
type Profile struct {
	Manifest  ProfileManifest
	Look      ArchiveAppearance
	Themes    []ArchiveFolder
	Snippets  []ArchiveFile
	IconPacks []ArchiveFolder
}

// Validate checks the format, choices and the closed set of files named by the look.
// The service additionally validates names, bytes and archive budgets before installing anything.
func (p *Profile) Validate() error {
	if p == nil {
		return ErrProfile
	}
	if p.Manifest.Kind != "profile" || p.Manifest.Format != ProfileFormat || p.Manifest.WrittenAt.IsZero() || len(p.Manifest.AppVersion) == 0 || len(p.Manifest.AppVersion) > AppearanceNameMax {
		return fmt.Errorf("%w: unsupported or incomplete manifest", ErrProfile)
	}
	if !p.Look.Mode.IsValid() || p.Look.Theme == "" || p.Look.IconPack == "" {
		return fmt.Errorf("%w: a mode, theme and icon pack are required", ErrProfile)
	}
	if err := checkArchiveSettings(&Archive{Settings: ArchiveSettings{Appearance: p.Look}}); err != nil {
		return fmt.Errorf("%w: %w", ErrProfile, err)
	}
	seen := map[string]bool{}
	for _, name := range p.Look.Snippets {
		if seen[strings.ToLower(name)] {
			return fmt.Errorf("%w: duplicate snippet", ErrProfile)
		}
		seen[strings.ToLower(name)] = true
	}
	if len(p.Themes) > 1 || len(p.IconPacks) > 1 {
		return fmt.Errorf("%w: only the selected theme and pack may travel", ErrProfile)
	}
	for _, group := range []struct {
		folders  []ArchiveFolder
		selected string
	}{{p.Themes, p.Look.Theme}, {p.IconPacks, p.Look.IconPack}} {
		for _, folder := range group.folders {
			if folder.Name != group.selected || len(folder.Files) == 0 {
				return fmt.Errorf("%w: unselected or empty folder", ErrProfile)
			}
		}
	}
	seen = map[string]bool{}
	for _, file := range p.Snippets {
		if !slices.Contains(p.Look.Snippets, file.Name) || seen[strings.ToLower(file.Name)] {
			return fmt.Errorf("%w: unselected or duplicate snippet file", ErrProfile)
		}
		seen[strings.ToLower(file.Name)] = true
	}
	return nil
}
