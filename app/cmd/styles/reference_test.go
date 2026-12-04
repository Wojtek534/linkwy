package main

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// styleFiles is a stylesheet small enough to read: one primitive file, one semantic file and one component.
func styleFiles() fstest.MapFS {
	return fstest.MapFS{
		"styles/app.css": {Data: []byte(`/* the entry */
@layer tokens, components;
@import "tailwindcss/preflight.css" layer(base);
@import "./tokens/primitives.css" layer(tokens);
@import "./tokens/semantic.css" layer(tokens);
@import "./components/button.css" layer(components);`)},
		"styles/tokens/primitives.css": {Data: []byte(`:root { --color-neutral-50: #fefefe; --color-neutral-950: #030712; }`)},
		"styles/tokens/semantic.css": {Data: []byte(`:root, .theme-light { --color-surface: var(--color-neutral-50); --radius-md: 0.4rem; }
.theme-dark { --color-surface: var(--color-neutral-950); }
@media (prefers-reduced-motion: reduce) { :root { --radius-md: 0; } }
@theme reference { --color-surface: var(--color-surface); }
[data-color="red"] { --object-color: var(--color-neutral-50); }`)},
		"styles/components/button.css": {Data: []byte(`.lw-button { --btn-surface: var(--color-surface); background: var(--btn-surface); }
.lw-button[data-variant="accent"], .lw-button[data-variant="danger"] { color: red; }
.lw-button [data-part="icon"] { width: 1rem; }`)},
		"data/icons/linkwy/plus.svg":      {Data: []byte(`<svg/>`)},
		"data/icons/linkwy/check.svg":     {Data: []byte(`<svg/>`)},
		"data/icons/linkwy/manifest.json": {Data: []byte(`{}`)},
	}
}

func TestBuildReference_ListsWhatTheStylesheetHolds(t *testing.T) {
	reference, err := buildReference(styleFiles())
	require.NoError(t, err)
	text := string(reference)

	for _, want := range []string{
		"| `--color-neutral-50` | `#fefefe` |",
		"| `--color-surface` | `var(--color-neutral-50)` — `#fefefe` | `var(--color-neutral-950)` — `#030712` |",
		"| `--radius-md` | `0.4rem` | `0.4rem` |",
		"| `--btn-surface` | `var(--color-surface)` — `#fefefe` |",
		"| `.lw-button` | `data-part`: `icon`; `data-variant`: `accent`, `danger` | `styles/components/button.css` |",
		"`red`\n",
		"The 2 icons of the Linkwy pack.",
		"`check`, `plus`\n",
	} {
		assert.Contains(t, text, want)
	}
	assert.NotContains(t, text, "| `--radius-md` | `0` |", "a value for reduced motion was listed as the variable's own")
}

func TestBuildReference_IsStaleAfterAChange(t *testing.T) {
	files := styleFiles()
	before, err := buildReference(files)
	require.NoError(t, err)

	files["styles/components/button.css"] = &fstest.MapFile{Data: []byte(`.lw-button { --btn-surface: var(--color-surface); } .lw-button[data-size="sm"] { height: 1rem; }`)}
	after, err := buildReference(files)
	require.NoError(t, err)
	assert.NotEqual(t, string(before), string(after), "a new attribute of a hook left the reference as it was")

	again, err := buildReference(files)
	require.NoError(t, err)
	assert.Equal(t, string(after), string(again), "the same stylesheet gave two references")
}

func TestBuildReference_FailsOnAFileTheEntryImportsAndNobodyWrote(t *testing.T) {
	files := styleFiles()
	delete(files, "styles/tokens/semantic.css")
	_, err := buildReference(files)
	require.ErrorContains(t, err, "tokens/semantic.css")
}

func TestBuildThemeTemplate_ResolvesBothModesWithoutChangingPrimitives(t *testing.T) {
	files := styleFiles()
	source, err := buildThemeTemplate(files)
	require.NoError(t, err)
	assert.Contains(t, string(source), ".theme-light {\n  --color-surface: #fefefe;")
	assert.Contains(t, string(source), ".theme-dark {\n  --color-surface: #030712;")
	assert.NotContains(t, string(source), "var(")
	assert.NotContains(t, string(source), "--color-neutral-50:")
	files["styles/tokens/primitives.css"] = &fstest.MapFile{Data: []byte(`:root { --color-neutral-50: #ffffff; --color-neutral-950: #030712; }`)}
	after, err := buildThemeTemplate(files)
	require.NoError(t, err)
	assert.NotEqual(t, string(source), string(after), "the starter must move when Linkwy's colours change")
}
