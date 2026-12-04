package services

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/data"
)

const svgOpen = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">`

func TestCleanSVG_KeepsShapesAndNothingElse(t *testing.T) {
	shape := `<path d="M1 1h14v14H1z" fill="#90a4ae"></path>`
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{name: "a plain drawing", source: svgOpen + `<path d="M1 1h14v14H1z" fill="#90a4ae"/></svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a script", source: svgOpen + `<script>alert(1)</script>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a script with its type and a source", source: svgOpen + `<script type="text/javascript" href="https://example.com/x.js"/>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a handler on the root", source: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" onload="alert(1)">` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a handler on a shape, in capitals", source: svgOpen + `<path d="M1 1h14v14H1z" fill="#90a4ae" ONCLICK="alert(1)" onmouseover="x()"/></svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a style element", source: svgOpen + `<style>path{fill:url(https://example.com/a)}</style>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a style attribute and a class", source: svgOpen + `<path d="M1 1h14v14H1z" fill="#90a4ae" style="fill:url(//example.com/a)" class="x"/></svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a foreignObject with a page in it", source: svgOpen + `<foreignObject><body xmlns="http://www.w3.org/1999/xhtml"><iframe src="https://example.com"/><path d="M0 0"/></body></foreignObject>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a use of another file", source: svgOpen + `<use href="https://example.com/a.svg#x"/><use xmlns:xlink="http://www.w3.org/1999/xlink" xlink:href="#p"/>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "an image", source: svgOpen + `<image href="https://example.com/a.png" width="1" height="1"/>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a link around a shape", source: svgOpen + `<a href="javascript:alert(1)"><path d="M0 0"/></a>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "an animation that sets a handler", source: svgOpen + `<set attributeName="onmouseover" to="alert(1)"/><animate attributeName="href" values="javascript:alert(1)"/>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "an href on a shape", source: svgOpen + `<path d="M1 1h14v14H1z" fill="#90a4ae" href="https://example.com"/></svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a fill from another host", source: svgOpen + `<path d="M1 1h14v14H1z" fill="url(https://example.com/a.svg#g)"/></svg>`, want: svgOpen + `<path d="M1 1h14v14H1z"></path></svg>`},
		{name: "a fill that hides its address", source: svgOpen + `<path d="M1 1h14v14H1z" fill="URL( 'https://example.com/a' )"/></svg>`, want: svgOpen + `<path d="M1 1h14v14H1z"></path></svg>`},
		{name: "a comment and a processing instruction", source: `<?xml version="1.0"?><!-- <script>alert(1)</script> -->` + svgOpen + `<!-- x -->` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "text outside a title", source: svgOpen + `<text>hello</text>words` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a title with markup in its words", source: svgOpen + `<title>Movies &lt;b&gt; &amp; more</title>` + shape + `</svg>`, want: svgOpen + `<title>Movies &lt;b&gt; &amp; more</title>` + shape + `</svg>`},
		{name: "an svg inside the svg", source: svgOpen + `<svg onload="x()"><path d="M0 0"/></svg>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "an element of another namespace", source: svgOpen + `<x:path xmlns:x="http://example.com/ns" d="M0 0"/>` + shape + `</svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a root with no namespace", source: `<svg viewBox="0 0 16 16"><path d="M1 1h14v14H1z" fill="#90a4ae"/></svg>`, want: `<svg viewBox="0 0 16 16" xmlns="http://www.w3.org/2000/svg">` + shape + `</svg>`},
		{name: "a gradient of its own, by its id",
			source: svgOpen + `<defs><linearGradient id="g" x1="0" x2="1"><stop offset="0" stop-color="#fff"/><stop offset="1" stop-color="#000"/></linearGradient></defs><path d="M0 0h16v16z" fill="url(#g)"/></svg>`,
			want:   svgOpen + `<defs><linearGradient id="p-g" x1="0" x2="1"><stop offset="0" stop-color="#fff"></stop><stop offset="1" stop-color="#000"></stop></linearGradient></defs><path d="M0 0h16v16z" fill="url(#p-g)"></path></svg>`},
		{name: "an id that is no name", source: svgOpen + `<path id="a b&quot; onload=&quot;x" d="M1 1h14v14H1z" fill="#90a4ae"/></svg>`, want: svgOpen + shape + `</svg>`},
		{name: "a value that would end its attribute", source: svgOpen + `<path d="M1 1h14v14H1z" fill="#90a4ae" transform="&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt;"/></svg>`, want: svgOpen + shape + `</svg>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleaned, err := CleanSVG([]byte(tt.source), "p-")
			require.NoError(t, err)
			assert.Equal(t, tt.want, cleaned)
			again, err := CleanSVG([]byte(cleaned), "")
			require.NoError(t, err)
			assert.Equal(t, cleaned, again, "what was cleaned is left as it is")
		})
	}
}

func TestCleanSVG_RefusesWhatIsNoDrawing(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "nothing", source: ""},
		{name: "a page", source: `<html><body><svg/></body></html>`},
		{name: "a script at the top", source: `<script>alert(1)</script>`},
		{name: "two elements at the top", source: `<svg xmlns="http://www.w3.org/2000/svg"/><svg xmlns="http://www.w3.org/2000/svg"/>`},
		{name: "an svg of another namespace", source: `<svg xmlns="http://example.com/ns"/>`},
		{name: "not well formed", source: svgOpen + `<path d="M0 0"></svg>`},
		{name: "a document type", source: `<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">` + svgOpen + `</svg>`},
		{name: "an entity of its own", source: `<!DOCTYPE svg [<!ENTITY x SYSTEM "file:///etc/passwd">]>` + svgOpen + `<title>&x;</title></svg>`},
		{name: "an entity it never declared", source: svgOpen + `<title>&x;</title></svg>`},
		{name: "a billion laughs", source: `<!DOCTYPE svg [<!ENTITY a "aaaaaaaaaa"><!ENTITY b "&a;&a;&a;&a;&a;&a;&a;&a;">]>` + svgOpen + `<title>&b;</title></svg>`},
		{name: "not UTF-8", source: svgOpen + "\xff</svg>"},
		{name: "more than the limit", source: svgOpen + strings.Repeat(" ", SVGMaxBytes) + `</svg>`},
		{name: "deeper than a drawing is", source: svgOpen + strings.Repeat("<g>", 40) + strings.Repeat("</g>", 40) + `</svg>`},
		{name: "more elements than a drawing has", source: svgOpen + strings.Repeat("<g/>", svgMaxElements) + `</svg>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleaned, err := CleanSVG([]byte(tt.source), "p-")
			require.ErrorIs(t, err, ErrSVG)
			assert.Empty(t, cleaned)
		})
	}
	_, err := CleanSVG([]byte(svgOpen+`</svg>`), `"><script>`)
	require.ErrorIs(t, err, ErrSVG, "a prefix that is no name")
}

// Every drawing Linkwy ships is plain already: the cleaner leaves each as it is, how an empty element is
// closed aside, and what it returns is a drawing the built-in pack's own check takes.
func TestCleanSVG_LeavesTheLinkwyPackUnchanged(t *testing.T) {
	closing := regexp.MustCompile(`\s*/>`)
	entries, err := fs.ReadDir(data.Files, "icons/linkwy")
	require.NoError(t, err)
	seen := 0
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".svg") {
			continue
		}
		seen++
		content, err := fs.ReadFile(data.Files, "icons/linkwy/"+entry.Name())
		require.NoError(t, err)
		cleaned, err := CleanSVG(content, "")
		require.NoError(t, err, entry.Name())
		require.NoError(t, checkDrawing(cleaned), entry.Name())
		want := closing.ReplaceAllStringFunc(strings.TrimSpace(string(content)), func(string) string { return "/>" })
		got := regexp.MustCompile(`></(path|circle|ellipse|line|polygon|polyline|rect)>`).ReplaceAllString(cleaned, "/>")
		assert.Equal(t, want, got, entry.Name())
	}
	assert.Greater(t, seen, 80)
}
