package services

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadSwatch_ReadsPlainColoursOfTheTopLevelAlone(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   ThemeSwatch
	}{
		{name: "nothing", source: "", want: ThemeSwatch{}},
		{name: "one mode", source: ".theme-dark {\n  --color-surface: #0f0f11;\n  --color-content: #E3E4E6;\n  --color-accent: #3e8fb0;\n  --radius-md: 10px;\n}",
			want: ThemeSwatch{Dark: Swatch{Surface: "#0f0f11", Content: "#E3E4E6", Accent: "#3e8fb0"}}},
		{name: "both modes, each its own", source: ".theme-light{--color-surface:#fff}.theme-dark{--color-surface:#000}",
			want: ThemeSwatch{Light: Swatch{Surface: "#fff"}, Dark: Swatch{Surface: "#000"}}},
		{name: "both modes in one rule", source: ".theme-light, .theme-dark { --color-accent: #268bd2; }",
			want: ThemeSwatch{Light: Swatch{Accent: "#268bd2"}, Dark: Swatch{Accent: "#268bd2"}}},
		{name: "the root, for both", source: ":root { --color-accent: #268bd2aa; }",
			want: ThemeSwatch{Light: Swatch{Accent: "#268bd2aa"}, Dark: Swatch{Accent: "#268bd2aa"}}},
		{name: "the later of two stands", source: ".theme-dark { --color-surface: #111; }\n.theme-dark { --color-surface: #222; --color-surface: #333; }",
			want: ThemeSwatch{Dark: Swatch{Surface: "#333"}}},
		{name: "a comment, a string and a statement before the rule", source: "@charset \"utf-8\";\n/* .theme-dark { --color-surface: #bad; } */\n.theme-dark::after { content: \"} --color-surface: #bad;\"; --color-surface: #123456; }",
			want: ThemeSwatch{Dark: Swatch{Surface: "#123456"}}},
		{name: "a rule after a string a carriage return ends", source: ".a{content:\"\r}.theme-dark{--color-surface:#123456}.b{content:\"}",
			want: ThemeSwatch{Dark: Swatch{Surface: "#123456"}}},
		{name: "a value that is no plain colour", source: ".theme-dark { --color-surface: var(--x); --color-content: rgb(0 0 0); --color-accent: red; }", want: ThemeSwatch{}},
		{name: "a rule closed with no semicolon, and what follows it", source: ".theme-dark { --color-surface: #000} body{display:none; --color-accent: #111 }", want: ThemeSwatch{Dark: Swatch{Surface: "#000"}}},
		{name: "a colour of five digits", source: ".theme-dark { --color-surface: #12345; }", want: ThemeSwatch{}},
		{name: "another variable that starts alike", source: ".theme-dark { --color-surface-subtle: #111111; --color-accent-hover: #222222; }", want: ThemeSwatch{}},
		{name: "another class that starts alike", source: ".theme-darker { --color-surface: #111111; }", want: ThemeSwatch{}},
		{name: "a rule inside a media query", source: "@media (width > 1px) { .theme-dark { --color-surface: #111111; } }", want: ThemeSwatch{}},
		{name: "a rule nested in the theme's own", source: ".theme-dark { .lw-row { --color-surface: #111111; } --color-accent: #222222; }",
			want: ThemeSwatch{Dark: Swatch{Accent: "#222222"}}},
		{name: "a selector written with an escape", source: `.theme-dar\6b { --color-surface: #111111; }`, want: ThemeSwatch{}},
		{name: "a rule that never closes", source: ".theme-dark { --color-surface: #111111;", want: ThemeSwatch{Dark: Swatch{Surface: "#111111"}}},
		{name: "more than a stylesheet may hold", source: ".theme-dark { --color-surface: #111111; }" + strings.Repeat(" ", CSSMaxBytes), want: ThemeSwatch{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ReadSwatch(tt.source))
		})
	}
}

func TestSwatchCSS_WritesOnlyCheckedNamesAndColours(t *testing.T) {
	css := SwatchCSS([]NamedSwatch{
		{Name: "Rosé Pine", Swatch: ThemeSwatch{Dark: Swatch{Surface: "#191724", Content: "#e0def4", Accent: "#c4a7e7"}}},
		{Name: "Day", Swatch: ThemeSwatch{Light: Swatch{Surface: "#fff"}, Dark: Swatch{Accent: "#000000ff"}}},
		{Name: "Plain", Swatch: ThemeSwatch{}},
		{Name: `"] { } body { display: none } [x="`, Swatch: ThemeSwatch{Dark: Swatch{Surface: "#111111"}}},
		{Name: "Sly", Swatch: ThemeSwatch{Dark: Swatch{Surface: "red; } body { display: none", Content: "url(//example.com)", Accent: "#12345"}}},
	})
	assert.Equal(t, ".theme-dark .lw-swatch[data-theme=\"Rosé Pine\"] {\n  --swatch-surface: #191724;\n  --swatch-content: #e0def4;\n  --swatch-accent: #c4a7e7;\n}\n"+
		".theme-light .lw-swatch[data-theme=\"Day\"] {\n  --swatch-surface: #fff;\n}\n"+
		".theme-dark .lw-swatch[data-theme=\"Day\"] {\n  --swatch-accent: #000000ff;\n}\n", css)
	assert.NoError(t, ScanCSS(css), "what the program writes passes its own scanner")
}
