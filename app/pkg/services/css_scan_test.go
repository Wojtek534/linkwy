package services

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/data"
)

func TestScanCSS_RefusesWhatReachesOut(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantLine int
	}{
		{name: "an import of another host", source: `@import "https://example.com/a.css";`, wantLine: 1},
		{name: "an import by url()", source: `@import url(https://example.com/a.css);`, wantLine: 1},
		{name: "an import of a file beside it", source: `@import "more.css";`, wantLine: 1},
		{name: "an import in capitals", source: `@IMPORT "a.css";`, wantLine: 1},
		{name: "an import with an escaped letter", source: `@\69mport "a.css";`, wantLine: 1},
		{name: "an import with an escape and its space", source: `@\000069 mport "a.css";`, wantLine: 1},
		{name: "an import after a comment", source: "/* a theme */\n\n@import 'a.css';", wantLine: 3},
		{name: "an import inside a rule", source: ".a {\n  @import 'a.css';\n}", wantLine: 2},
		{name: "a remote url, bare", source: `.a { background: url(https://example.com/a.png); }`, wantLine: 1},
		{name: "a remote url, in double quotes", source: `.a { background: url("https://example.com/a.png"); }`, wantLine: 1},
		{name: "a remote url, in single quotes", source: `.a { background: url('http://example.com/a.png'); }`, wantLine: 1},
		{name: "a remote url with space inside the brackets", source: ".a { background: url(\n  'https://example.com/a.png'\n); }", wantLine: 1},
		{name: "a remote url with no scheme", source: `.a { background: url(//example.com/a.png); }`, wantLine: 1},
		{name: "a remote url with a backslash for a slash", source: `.a { background: url("\\\\example.com\\a.png"); }`, wantLine: 1},
		{name: "a url in capitals", source: `.a { background: URL(https://example.com/a.png); }`, wantLine: 1},
		{name: "a url with an escaped letter", source: `.a { background: \75rl(https://example.com/a.png); }`, wantLine: 1},
		{name: "a url with every letter escaped", source: `.a { background: \75\72\6c(https://example.com/a.png); }`, wantLine: 1},
		{name: "a url with an escaped letter that is no digit", source: `.a { background: u\rl(https://example.com/a.png); }`, wantLine: 1},
		{name: "a url whose address is escaped", source: `.a { background: url(\68ttps\3a\2f\2f example.com/a.png); }`, wantLine: 1},
		{name: "a url whose quoted address is escaped", source: `.a { background: url("\68ttps\3a //example.com"); }`, wantLine: 1},
		{name: "a url with a comment in its address", source: `.a { background: url(/**/https://example.com/a.png); }`, wantLine: 1},
		{name: "a url after a comment", source: ".a {\n  /* note */\n  background: url(https://example.com/a.png);\n}", wantLine: 3},
		{name: "a url of the program's own address", source: `.a { background: url(/link/1/delete); }`, wantLine: 1},
		{name: "a url that climbs out", source: `.a { background: url(../../linkwy.key); }`, wantLine: 1},
		{name: "a url that climbs out in code", source: `.a { background: url(%2e%2e/linkwy.key); }`, wantLine: 1},
		{name: "a url into a folder", source: `.a { background: url(fonts/a.woff2); }`, wantLine: 1},
		{name: "a url of a hidden file", source: `.a { background: url(.secret); }`, wantLine: 1},
		{name: "a url with a script's scheme", source: `.a { background: url(javascript:alert(1)); }`, wantLine: 1},
		{name: "a url with a query", source: `.a { background: url(a.png?x=1); }`, wantLine: 1},
		{name: "a data address that is a page", source: `.a { background: url(data:text/html,<p>); }`, wantLine: 1},
		{name: "a data address with no type", source: `.a { background: url(data:,x); }`, wantLine: 1},
		{name: "a data address too large", source: `.a { background: url(data:image/png;base64,` + strings.Repeat("A", cssDataMax) + `); }`, wantLine: 1},
		{name: "a src() of another host", source: `@font-face { font-family: X; src: src("https://example.com/a.woff2"); }`, wantLine: 1},
		{name: "a font from another host", source: "@font-face {\n  font-family: X;\n  src: local(X), url(https://example.com/a.woff2) format('woff2');\n}", wantLine: 3},
		{name: "a string in image-set()", source: `.a { background: image-set("https://example.com/a.png" 1x); }`, wantLine: 1},
		{name: "a string in the prefixed image-set()", source: `.a { background: -webkit-image-set("https://example.com/a.png" 1x); }`, wantLine: 1},
		{name: "a string in image-set() in capitals", source: `.a { background: IMAGE-SET('//example.com/a.png' 2x); }`, wantLine: 1},
		{name: "a string deep in image-set()", source: `.a { background: image-set(url(a.png) 1x, calc(1) "https://example.com/b.png" 2x); }`, wantLine: 1},
		{name: "a string in image()", source: `.a { background: image("https://example.com/a.png"); }`, wantLine: 1},
		{name: "a string in cross-fade()", source: `.a { background: cross-fade("https://example.com/a.png", url(b.png)); }`, wantLine: 1},
		{name: "an attribute read as an address", source: `.a { background: image-set(attr(href url) 1x); }`, wantLine: 1},
		{name: "an attribute typed as an address", source: `.a { background: attr(data-src type(<url>)); }`, wantLine: 1},
		{name: "a namespace by url()", source: `@namespace url(http://www.w3.org/1999/xhtml);`, wantLine: 1},
		{name: "after a string a carriage return ends, in double quotes", source: "a{color:\"\r}html{background:url(http://example.com/a.png)}b{content:\"}", wantLine: 2},
		{name: "after a string a carriage return ends, in single quotes", source: "a{color:'\r}html{background:url(//example.com/a.png)}b{content:'}", wantLine: 2},
		{name: "after a string a form feed ends, in double quotes", source: "a{color:\"\f}html{background:url(http://example.com/a.png)}b{content:\"}", wantLine: 2},
		{name: "after a string a form feed ends, in single quotes", source: "a{color:'\f}@import 'a.css';b{content:'}", wantLine: 2},
		{name: "after a string continued over a Windows line break, in double quotes", source: "a{content:\"x\\\r\ny\"}html{background:url(http://example.com/a.png)}b{content:\"z\"}", wantLine: 2},
		{name: "after a string continued over a Windows line break, in single quotes", source: "a{content:'x\\\r\ny'}html{background:url(http://example.com/a.png)}b{content:'z'}", wantLine: 2},
		{name: "a NUL character", source: ".a { color: red; }\x00", wantLine: 0},
		{name: "text that is not UTF-8", source: ".a { color: red; }\xff", wantLine: 0},
		{name: "more than the limit", source: strings.Repeat("a", CSSMaxBytes+1), wantLine: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ScanCSS(tt.source)
			require.ErrorIs(t, err, ErrCSS)
			var refusal *CSSError
			require.ErrorAs(t, err, &refusal)
			assert.Equal(t, tt.wantLine, refusal.Line)
		})
	}
}

func TestScanCSS_LetsThroughWhatStaysHome(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "nothing", source: ""},
		{name: "a theme saved with Windows line breaks", source: ".theme-dark {\r\n  --color-surface: #0f0f11;\r\n  background: url(\"paper.png\");\r\n}\r\n"},
		{name: "a theme's variables", source: ".theme-dark {\n  --color-surface: #0f0f11;\n  --color-accent: #3e8fb0;\n  --radius-md: 10px;\n}\n"},
		{name: "a file beside the stylesheet", source: `@font-face { font-family: Mine; src: url(mine.woff2) format("woff2"); }`},
		{name: "a file beside it, with ./ and quotes", source: `.a { background: url("./paper texture.png"); }`},
		{name: "a fragment of the page", source: `.a { filter: url(#blur); }`},
		{name: "an empty url", source: `.a { background: url(); }`},
		{name: "a data font", source: `@font-face { font-family: X; src: url(data:font/woff2;base64,d09GMg==); }`},
		{name: "a data image", source: `.a { background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'/%3E"); }`},
		{name: "a data image in capitals", source: `.a { background: url(DATA:IMAGE/PNG;base64,iVBORw0KGgo=); }`},
		{name: "a file in image-set()", source: `.a { background: image-set("a.png" 1x, url(b.png) 2x); }`},
		{name: "an address in a comment", source: "/* see https://example.com and @import url(https://example.com/a.css) */\n.a { color: red; }"},
		{name: "an address in a string", source: `.a::after { content: "@import url(https://example.com)"; }`},
		{name: "a comment that never closes", source: ".a { color: red; }\n/* url(https://example.com"},
		{name: "a namespace by its string", source: `@namespace svg "http://www.w3.org/2000/svg";`},
		{name: "a name that only looks like url", source: `.curl, .url-list { color: red; } .a { color: var(--url); }`},
		{name: "url with a comment before its bracket, which is no function", source: `.a { --x: url/**/(x); }`},
		{name: "an attribute read as text", source: `.a::after { content: attr(data-count); }`},
		{name: "media and keyframes", source: "@media (width < 48rem) { .lw-row { height: 2rem; } }\n@keyframes spin { to { rotate: 1turn; } }"},
		{name: "a selector with an escape", source: `.sm\:hidden, .a\.b { display: none; }`},
		{name: "a string a line break ends", source: ".a { content: \"open\n; color: red; }"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NoError(t, ScanCSS(tt.source))
		})
	}
}

// Every stylesheet of a theme the program ships must pass the scanner that guards an installed one.
func TestScanCSS_PassesEveryShippedTheme(t *testing.T) {
	err := fs.WalkDir(data.Files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasPrefix(name, "themes/") || !strings.HasSuffix(name, ".css") {
			return err
		}
		content, err := fs.ReadFile(data.Files, name)
		require.NoError(t, err)
		assert.NoError(t, ScanCSS(string(content)), name)
		return nil
	})
	require.NoError(t, err)
}
