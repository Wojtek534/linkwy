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
	Reason  string            `json:"reason"`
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
		} `json:"families"`
	}
	require.NoError(t, json.Unmarshal(bytes, &source))
	require.Len(t, source.Variants, 15, "every candidate variant is kept or explicitly dropped")
	require.Len(t, source.Families, 7)
	notice, err := os.ReadFile("../../../NOTICE")
	require.NoError(t, err)
	for _, family := range source.Families {
		assert.Equal(t, "MIT", family.Licence)
		assert.Contains(t, string(notice), family.Family+" colour palette")
		assert.Contains(t, string(notice), family.LicenceURL)
		assert.Contains(t, string(notice), family.PaletteURL)
	}
	comments := regexp.MustCompile(`(?s)/\*.*?\*/`)
	sheetPattern := regexp.MustCompile(`(?s)^\s*\.theme-(light|dark)\s*\{([^{}]*)\}\s*$`)
	declaration := regexp.MustCompile(`^--color-([a-z-]+):\s*(#[0-9a-f]{6})$`)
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
			match := sheetPattern.FindStringSubmatch(comments.ReplaceAllString(string(raw), ""))
			require.Len(t, match, 3, "a shipped sheet has one mode selector and no other rule")
			assert.Equal(t, variant.Mode, match[1])
			values := map[string]string{}
			for piece := range strings.SplitSeq(match[2], ";") {
				if strings.TrimSpace(piece) == "" {
					continue
				}
				pair := declaration.FindStringSubmatch(strings.TrimSpace(piece))
				require.Len(t, pair, 3, "only a plain hexadecimal semantic declaration is allowed: %s", piece)
				require.Contains(t, requiredRoles(), pair[1])
				require.NotContains(t, values, pair[1], "duplicate declaration")
				values[pair[1]] = pair[2]
				original, ok := variant.Palette[variant.Mapping["--color-"+pair[1]]]
				require.True(t, ok, "the mapping must name a published palette colour")
				assert.Equal(t, original, pair[2], "no palette colour may be adjusted")
			}
			require.Len(t, values, len(requiredRoles()))
			pair := func(fg, bg string, minimum float64) {
				t.Helper()
				assert.GreaterOrEqual(t, contrast(values[fg], values[bg]), minimum, "%s on %s", fg, bg)
			}
			for _, surface := range []string{"surface", "surface-subtle", "surface-raised", "surface-inset", "surface-strong", "surface-hover", "surface-active", "accent-subtle"} {
				for _, content := range []string{"content", "content-secondary", "content-muted", "content-disabled", "accent", "accent-hover"} {
					pair(content, surface, 4.5)
				}
				pair("focus", surface, 3)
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
			manifest, err := services.InstallManifest([]services.ZipEntry{{Name: services.ThemeManifest, Data: mustRead(t, "themes/"+variant.Name+"/manifest.json")}})
			require.NoError(t, err)
			assert.Equal(t, variant.Name, manifest.Name)
			assert.Equal(t, "MIT", manifest.Licence)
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

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := data.Files.ReadFile(path)
	require.NoError(t, err)
	return raw
}
