package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppearanceParams_Validate(t *testing.T) {
	tests := []struct {
		name    string
		params  AppearanceParams
		wantErr error
	}{
		{name: "nothing set", params: AppearanceParams{}},
		{name: "every setting", params: AppearanceParams{AccentColor: "#3e5fdd", FontInterface: "IBM Plex Sans", FontText: "Source Serif 4", FontMonospace: "JetBrains-Mono", FontSize: 18}},
		{name: "a short accent", params: AppearanceParams{AccentColor: "#abc"}},
		{name: "an accent with its alpha", params: AppearanceParams{AccentColor: "#3E5FDDcc"}},
		{name: "the smallest size", params: AppearanceParams{FontSize: FontSizeMin}},
		{name: "the largest size", params: AppearanceParams{FontSize: FontSizeMax}},
		{name: "an accent by name", params: AppearanceParams{AccentColor: "red"}, wantErr: ErrAccentColor},
		{name: "an accent of five digits", params: AppearanceParams{AccentColor: "#12345"}, wantErr: ErrAccentColor},
		{name: "an accent that is no number", params: AppearanceParams{AccentColor: "#zzzzzz"}, wantErr: ErrAccentColor},
		{name: "an accent that closes its declaration", params: AppearanceParams{AccentColor: "red; } body { display: none"}, wantErr: ErrAccentColor},
		{name: "an accent with a function", params: AppearanceParams{AccentColor: "url(//x)"}, wantErr: ErrAccentColor},
		{name: "an accent with a wide digit", params: AppearanceParams{AccentColor: "#１２３"}, wantErr: ErrAccentColor},
		{name: "a font that ends its quotes", params: AppearanceParams{FontInterface: `Inter"; } * { color: red`}, wantErr: ErrFontName},
		{name: "a font with a semicolon", params: AppearanceParams{FontText: "Inter; color: red"}, wantErr: ErrFontName},
		{name: "a font with a backslash", params: AppearanceParams{FontMonospace: `Fira\22 Code`}, wantErr: ErrFontName},
		{name: "a font with a line break", params: AppearanceParams{FontText: "Inter\n}"}, wantErr: ErrFontName},
		{name: "a font with a comment", params: AppearanceParams{FontText: "Inter/**/"}, wantErr: ErrFontName},
		{name: "a font with a letter outside ASCII", params: AppearanceParams{FontText: "Ｉnter"}, wantErr: ErrFontName},
		{name: "a font with a space at its end", params: AppearanceParams{FontText: "Inter "}, wantErr: ErrFontName},
		{name: "a font's name too long", params: AppearanceParams{FontText: strings.Repeat("a", AppearanceNameMax+1)}, wantErr: ErrFontName},
		{name: "a size too small", params: AppearanceParams{FontSize: 11}, wantErr: ErrFontSize},
		{name: "a size too large", params: AppearanceParams{FontSize: 25}, wantErr: ErrFontSize},
		{name: "a size below zero", params: AppearanceParams{FontSize: -16}, wantErr: ErrFontSize},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.wantErr)
			_, err = QuickCSS(tt.params)
			assert.ErrorIs(t, err, tt.wantErr, "nothing is written from a value that was refused")
		})
	}
}

func TestQuickCSS_WritesOnlyWhatIsSet(t *testing.T) {
	none, err := QuickCSS(AppearanceParams{})
	require.NoError(t, err)
	assert.Empty(t, none)

	css, err := QuickCSS(AppearanceParams{AccentColor: "#3e5fdd", FontInterface: "IBM Plex Sans", FontSize: 18})
	require.NoError(t, err)
	assert.Equal(t, ".theme-light, .theme-dark {\n  --color-accent: #3e5fdd;\n  --color-focus: #3e5fdd;\n  --font-interface: \"IBM Plex Sans\", ui-sans-serif, system-ui, sans-serif;\n}\n:root {\n  font-size: 18px;\n}\n", css)

	size, err := QuickCSS(AppearanceParams{FontSize: 14})
	require.NoError(t, err)
	assert.Equal(t, ":root {\n  font-size: 14px;\n}\n", size)
}
