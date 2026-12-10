package themes_test

import (
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/data"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// paletteRecord carries the original colours and the named source colour used for each semantic role.
type paletteRecord struct {
	Name    string            `json:"name"`
	Family  string            `json:"family"`
	Kept    bool              `json:"kept"`
	Mode    string            `json:"mode"`
	Palette map[string]string `json:"palette"`
	Mapping map[string]string `json:"mapping"`
	// Modes holds a mapping for each mode, for a theme that styles both; Mode and Mapping stay empty there.
	Modes  map[string]map[string]string `json:"modes"`
	Reason string                       `json:"reason"`
}

// mappings returns the record's mapping under each mode it styles.
func (r paletteRecord) mappings() map[string]map[string]string {
	if len(r.Modes) > 0 {
		return r.Modes
	}
	return map[string]map[string]string{r.Mode: r.Mapping}
}

// requiredRoles is Table 7's public theme contract, independent of the stylesheet generator.
func requiredRoles() []string {
	return []string{
		"surface", "surface-subtle", "surface-raised", "surface-inset", "surface-strong", "surface-hover", "surface-active",
		"content", "content-secondary", "content-muted", "content-disabled", "on-accent",
		"line-subtle", "line", "line-strong", "accent", "accent-hover", "accent-subtle", "focus",
		"success", "warning", "danger", "info", "success-subtle", "warning-subtle", "danger-subtle", "info-subtle",
		"code-keyword", "code-string", "code-function", "code-number", "code-type", "code-property", "code-constant", "code-comment",
	}
}

func contrast(a, b string) float64 {
	luminance := func(hex string) float64 {
		var sum float64
		for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
			value, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8) // six hexadecimal digits were checked before this calculation
			channel := float64(value) / 255
			if channel <= 0.04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+0.055)/1.055, 2.4)
			}
			sum += channel * weight
		}
		return sum
	}
	low, high := luminance(a), luminance(b)
	if low > high {
		low, high = high, low
	}
	return (high + 0.05) / (low + 0.05)
}

func TestContrast_KnownReferencePairs(t *testing.T) {
	assert.InDelta(t, 21, contrast("#000000", "#ffffff"), 0.000001)
	assert.InDelta(t, 1, contrast("#123456", "#123456"), 0.000001)
	assert.InDelta(t, contrast("#112233", "#ddeeff"), contrast("#ddeeff", "#112233"), 0.000001)
}

func TestShippedThemes_OriginalColoursOnlyAndAccessibleSemanticPairs(t *testing.T) {
	bytes, err := data.Files.ReadFile("themes/sources.json")
	require.NoError(t, err)
	var source struct {
		Variants []paletteRecord `json:"variants"`
		Families []struct {
			Family     string `json:"family"`
			Licence    string `json:"licence"`
			LicenceURL string `json:"licence_url"`
			PaletteURL string `json:"palette_url"`
			FirstParty bool   `json:"first_party"`
		} `json:"families"`
	}
	require.NoError(t, json.Unmarshal(bytes, &source))
	require.Len(t, source.Variants, 32, "every candidate variant is kept or explicitly dropped")
	require.Len(t, source.Families, 26)
	notice, err := os.ReadFile("../../../NOTICE")
	require.NoError(t, err)
	licences := map[string]string{}
	for _, family := range source.Families {
		licences[family.Family] = family.Licence
		if family.FirstParty {
			// Linkwy's own palette is under the program's licence and needs no notice.
			assert.Equal(t, "AGPL-3.0", family.Licence)
			continue
		}
		if family.Family == "Bluloco Light" {
			assert.Equal(t, "LGPL-3.0", family.Licence)
		} else {
			assert.Equal(t, "MIT", family.Licence)
		}
		assert.Contains(t, string(notice), family.Family+" colour palette")
		assert.Contains(t, string(notice), family.LicenceURL)
		assert.Contains(t, string(notice), family.PaletteURL)
	}
	comments := regexp.MustCompile(`(?s)/\*.*?\*/`)
	sheetPattern := regexp.MustCompile(`(?s)\s*\.theme-(light|dark)\s*\{([^{}]*)\}\s*`)
	kept := map[string]bool{}
	for _, variant := range source.Variants {
		t.Run(variant.Name, func(t *testing.T) {
			if !variant.Kept {
				assert.NotEmpty(t, variant.Reason)
				_, err := fs.Stat(data.Files, "themes/"+variant.Name)
				assert.ErrorIs(t, err, fs.ErrNotExist)
				return
			}
			kept[variant.Name] = true
			raw, err := data.Files.ReadFile("themes/" + variant.Name + "/theme.css")
			require.NoError(t, err)
			require.NoError(t, services.ScanCSS(string(raw)))
			sheet := comments.ReplaceAllString(string(raw), "")
			// Typography applies in either mode, independently of the palette's supported modes.
			fonts := regexp.MustCompile(`(?s)\s*\.theme-light,\s*\.theme-dark\s*\{([^{}]*)\}\s*`)
			blocksOfFonts := fonts.FindAllStringSubmatch(sheet, -1)
			require.Len(t, blocksOfFonts, 1, "one shared typography rule per theme")
			checkFonts(t, blocksOfFonts[0][1])
			sheet = fonts.ReplaceAllString(sheet, "")
			require.Empty(t, sheetPattern.ReplaceAllString(sheet, ""), "a shipped sheet has mode selectors and no other rule")
			blocks := sheetPattern.FindAllStringSubmatch(sheet, -1)
			mappings := variant.mappings()
			require.Len(t, blocks, len(mappings), "a shipped sheet styles each mode its record maps, once")
			for _, match := range blocks {
				mapping, ok := mappings[match[1]]
				require.True(t, ok, "the record maps the mode %s", match[1])
				delete(mappings, match[1])
				t.Run(match[1], func(t *testing.T) { checkSheet(t, variant.Palette, mapping, match[2]) })
			}
			manifest, err := services.InstallManifest([]services.ZipEntry{{Name: services.ThemeManifest, Data: mustRead(t, "themes/"+variant.Name+"/manifest.json")}})
			require.NoError(t, err)
			assert.Equal(t, variant.Name, manifest.Name)
			assert.Equal(t, licences[variant.Family], manifest.Licence)
		})
	}
	entries, err := fs.ReadDir(data.Files, "themes")
	require.NoError(t, err)
	var folders []string
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, entry.Name())
			assert.True(t, kept[entry.Name()], "an unreviewed variant ships")
		}
	}
	assert.Len(t, folders, len(kept))
	assert.False(t, slices.Contains(folders, "Solarized Light"))
	assert.False(t, slices.Contains(folders, "Everforest Light"))
}

// checkFonts keeps the bundled faces as fallbacks and lets text follow an interface font override.
func checkFonts(t *testing.T, body string) {
	t.Helper()
	declarations := map[string]string{}
	for piece := range strings.SplitSeq(body, ";") {
		if strings.TrimSpace(piece) == "" {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimSpace(piece), ":")
		require.True(t, ok)
		require.NotContains(t, declarations, name)
		declarations[name] = strings.TrimSpace(value)
	}
	require.Len(t, declarations, 3)
	assert.Equal(t, "var(--font-interface)", declarations["--font-text"])
	assert.Regexp(t, `^(?:"[A-Za-z0-9 -]+", )+sans-serif$`, declarations["--font-interface"])
	assert.Regexp(t, `^(?:"[A-Za-z0-9 -]+", )+monospace$`, declarations["--font-monospace"])
	for _, font := range []string{"Segoe UI", "Helvetica Neue", "Roboto", "Noto Sans", "Arial", "IBM Plex Sans"} {
		assert.Contains(t, declarations["--font-interface"], `"`+font+`"`)
	}
	for _, font := range []string{"Consolas", "Menlo", "Monaco", "DejaVu Sans Mono", "Liberation Mono", "Lilex"} {
		assert.Contains(t, declarations["--font-monospace"], `"`+font+`"`)
	}
}

// checkSheet holds one mode's declarations to its record: every role once, each the palette colour its
// mapping names, and every pair of the Color Standard's contrast met.
func checkSheet(t *testing.T, palette, mapping map[string]string, body string) {
	t.Helper()
	declaration := regexp.MustCompile(`^--color-([a-z-]+):\s*(#[0-9a-f]{6})$`)
	roles := requiredRoles()
	if _, ok := mapping["--color-selection"]; ok {
		roles = append(roles, "selection", "selection-content")
	}
	values := map[string]string{}
	for piece := range strings.SplitSeq(body, ";") {
		if strings.TrimSpace(piece) == "" {
			continue
		}
		pair := declaration.FindStringSubmatch(strings.TrimSpace(piece))
		require.Len(t, pair, 3, "only a plain hexadecimal semantic declaration is allowed: %s", piece)
		require.Contains(t, roles, pair[1])
		require.NotContains(t, values, pair[1], "duplicate declaration")
		values[pair[1]] = pair[2]
		original, ok := palette[mapping["--color-"+pair[1]]]
		require.True(t, ok, "the mapping must name a published palette colour")
		assert.Equal(t, original, pair[2], "no palette colour may be adjusted")
	}
	require.Len(t, values, len(roles))
	pair := func(fg, bg string, minimum float64) {
		t.Helper()
		assert.GreaterOrEqual(t, contrast(values[fg], values[bg]), minimum, "%s on %s", fg, bg)
	}
	// A resting surface carries every text colour and the accent as text. The surface under the
	// pointer, the selected one and the tint under what is selected carry body text as text, and the
	// accent, muted text and the focus ring as marks; each differs from the page, or a hovered and a
	// selected row would look like any other.
	for _, surface := range []string{"surface", "surface-subtle", "surface-raised", "surface-inset", "surface-strong"} {
		for _, content := range []string{"content", "content-secondary", "content-muted", "content-disabled", "accent", "accent-hover"} {
			pair(content, surface, 4.5)
		}
		pair("focus", surface, 3)
	}
	for _, surface := range []string{"surface-hover", "surface-active", "accent-subtle"} {
		pair("content", surface, 4.5)
		pair("content-secondary", surface, 4.5)
		for _, mark := range []string{"content-muted", "content-disabled", "accent", "accent-hover", "focus"} {
			pair(mark, surface, 3)
		}
	}
	assert.NotEqual(t, values["surface"], values["surface-hover"], "the surface under the pointer differs from the page")
	assert.NotEqual(t, values["surface"], values["surface-active"], "the selected surface differs from the page")
	if _, ok := values["selection"]; ok {
		pair("selection-content", "selection", 4.5)
	}
	pair("on-accent", "accent", 4.5)
	pair("on-accent", "accent-hover", 4.5)
	pair("line-strong", "surface-inset", 3)
	for _, status := range []string{"success", "warning", "danger", "info"} {
		pair(status, status+"-subtle", 4.5)
		pair(status, "surface", 4.5)
		pair(status, "surface-subtle", 4.5)
	}
	for _, code := range requiredRoles() {
		if strings.HasPrefix(code, "code-") {
			pair(code, "surface-inset", 4.5)
		}
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := data.Files.ReadFile(path)
	require.NoError(t, err)
	return raw
}
