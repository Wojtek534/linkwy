package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProfile_ValidatesClosedLook(t *testing.T) {
	fresh := func() *Profile {
		return &Profile{Manifest: ProfileManifest{Kind: "profile", Format: ProfileFormat, AppVersion: "test", WrittenAt: time.Now()}, Look: ArchiveAppearance{Mode: AppearanceModeSystem, Theme: DefaultTheme, IconPack: DefaultIconPack}}
	}
	require.NoError(t, fresh().Validate())
	for _, test := range []struct {
		name   string
		change func(*Profile)
	}{
		{"library archive", func(p *Profile) { p.Manifest.Kind = "archive" }},
		{"newer format", func(p *Profile) { p.Manifest.Format++ }},
		{"unknown mode", func(p *Profile) { p.Look.Mode = "night" }},
		{"CSS injection", func(p *Profile) { p.Look.FontText = "x; color:red" }},
		{"invalid note display", func(p *Profile) { p.Look.NoteWidth = "normal" }},
		{"repeated snippet", func(p *Profile) { p.Look.Snippets = []string{"a.css", "a.css"} }},
		{"unselected theme", func(p *Profile) {
			p.Themes = []ArchiveFolder{{Name: "Other", Files: []ArchiveFile{{Name: "theme.css"}}}}
		}},
		{"unselected snippet", func(p *Profile) { p.Snippets = []ArchiveFile{{Name: "other.css"}} }},
	} {
		t.Run(test.name, func(t *testing.T) { p := fresh(); test.change(p); require.ErrorIs(t, p.Validate(), ErrProfile) })
	}
}
