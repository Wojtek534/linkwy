package services

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderMarkdown_SafeReadingView(t *testing.T) {
	source := "# Same\n\n## Same\n\n<script>alert(1)</script>\n\n<img src=x onerror=alert(2)>\n\n![outside](https://outside.example/image.png)\n\n[bad](javascript:alert(3))\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n- [x] Done\n\n~~old~~"
	rendered, err := RenderMarkdown(source)
	require.NoError(t, err)
	page, err := goquery.NewDocumentFromReader(strings.NewReader(string(rendered.HTML)))
	require.NoError(t, err)
	assert.Zero(t, page.Find("script,img,[onerror],h1").Length())
	assert.Contains(t, page.Text(), "<script>alert(1)</script>")
	assert.Contains(t, page.Text(), "onerror=alert(2)")
	assert.NotContains(t, string(rendered.HTML), `href="javascript:`)
	assert.Equal(t, "https://outside.example/image.png", page.Find(`a[href^="https://outside.example"]`).AttrOr("href", ""))
	assert.Equal(t, 1, page.Find("table").Length())
	assert.Equal(t, 1, page.Find(`input[type="checkbox"][disabled]`).Length())
	assert.Equal(t, 1, page.Find("del").Length())
	require.Len(t, rendered.Headings, 2)
	assert.Equal(t, "Same", rendered.Headings[0].Label)
	assert.NotEqual(t, rendered.Headings[0].ID, rendered.Headings[1].ID)
	assert.Equal(t, 1, page.Find("#"+rendered.Headings[0].ID).Length())
}

func TestRenderMarkdown_CodeAndReadingTime(t *testing.T) {
	rendered, err := RenderMarkdown("```html\n<img onerror=alert(1)>\n```\n\n" + strings.Repeat("word ", 401))
	require.NoError(t, err)
	assert.NotContains(t, string(rendered.HTML), "<img")
	assert.Contains(t, string(rendered.HTML), "&lt;img")
	assert.Equal(t, 3, rendered.Minutes)
}

func TestRenderMarkdown_AutolinkOutlineLabels(t *testing.T) {
	for _, tc := range []struct{ source, label string }{
		{"# <https://example.invalid>", "https://example.invalid"},
		{"# <name@example.invalid>", "name@example.invalid"},
		{"# Read **this** <https://example.invalid>", "Read this https://example.invalid"},
	} {
		rendered, err := RenderMarkdown(tc.source)
		require.NoError(t, err)
		require.Len(t, rendered.Headings, 1)
		assert.Equal(t, tc.label, rendered.Headings[0].Label)
	}
}
