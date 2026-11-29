package main

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanText_FindsAColourOutsideTheTokens(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{name: "a palette class", line: `<p class="flex bg-red-500">`, want: []string{"the palette class `bg-red-500`"}},
		{name: "a palette class behind a variant", line: `<a class="hover:text-slate-200">`, want: []string{"the palette class `text-slate-200`"}},
		{name: "white and black", line: `class="border-white text-black/50"`, want: []string{"the palette class `border-white`", "the palette class `text-black/50`"}},
		{name: "a palette class chained in Go", line: "return `ring-blue-700 ` + size", want: []string{"the palette class `ring-blue-700`"}},
		{name: "a colour written in place", line: `<p class="bg-[#fff]">`, want: []string{"the colour written in place `bg-[#fff]`"}},
		{name: "a dark colour variant", line: `<p class="bg-surface dark:bg-surface-raised">`, want: []string{"the dark variant `dark:bg-surface-raised`"}},
		{name: "a semantic token", line: `<p class="bg-surface text-content-muted border-line">`},
		{name: "a size and an alignment", line: `<p class="text-sm text-center border-2 dark:hidden dark:text-lg">`},
		{name: "a word that only looks like one", line: `<p data-kind="text-blue">to-gray</p> border-brand`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := scanText("templates/pages/x.gohtml", tt.line)
			require.Len(t, findings, len(tt.want))
			for i, want := range tt.want {
				assert.Equal(t, "templates/pages/x.gohtml:1: "+want+" — use a semantic token", findings[i])
			}
		})
	}
}

func TestScanTree_ReadsTheFoldersThatExist(t *testing.T) {
	files := fstest.MapFS{
		"templates/pages/home.gohtml":     {Data: []byte("<p class=\"flex\">\n<p class=\"text-red-700\">")},
		"templates/pages/home_test.go":    {Data: []byte(`"bg-red-500"`)},
		"templates/styles/not-markup.css": {Data: []byte(`.bg-red-500 {}`)},
	}
	findings, count, err := scanTree(files, []string{"templates", "pkg/webcomponents"})
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, []string{"templates/pages/home.gohtml:2: the palette class `text-red-700` — use a semantic token"}, findings)
}
