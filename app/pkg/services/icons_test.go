package services

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/data"
)

const plusDrawing = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M5 12h14"/></svg>`

func TestNewIcons_ReadsTheBuiltInPack(t *testing.T) {
	icons, err := NewIcons(data.Files, BuiltInIconPack)
	require.NoError(t, err)
	assert.Len(t, icons.Names(), 92)
	assert.Contains(t, icons.Names(), "grid")

	drawing, err := icons.Icon("plus", "")
	require.NoError(t, err)
	assert.Contains(t, string(drawing), `<svg class="lw-icon" data-icon="plus" aria-hidden="true" focusable="false" fill="currentColor" xmlns=`)

	small, err := icons.Icon("plus", "sm")
	require.NoError(t, err)
	assert.Contains(t, string(small), `data-size="sm"`)
}

func TestIcons_RefusesWhatItDoesNotHave(t *testing.T) {
	icons, err := NewIcons(fstest.MapFS{"icons/test/plus.svg": {Data: []byte(plusDrawing)}}, "test")
	require.NoError(t, err)

	_, err = icons.Icon("minus", "")
	require.ErrorContains(t, err, `no icon named "minus"`)
	_, err = icons.Icon("plus", "huge")
	require.ErrorContains(t, err, `"huge" is no size`)
}

func TestNewIcons_RefusesWhatIsNoPlainDrawing(t *testing.T) {
	tests := []struct {
		name    string
		drawing string
		wantErr string
	}{
		{name: "a script", drawing: `<svg viewBox="0 0 24 24"><script>alert(1)</script></svg>`, wantErr: "<script> element"},
		{name: "a handler", drawing: `<svg viewBox="0 0 24 24" onload="alert(1)"><path d="M0 0"/></svg>`, wantErr: "attribute onload"},
		{name: "a link out", drawing: `<svg viewBox="0 0 24 24"><path href="https://example.com" d="M0 0"/></svg>`, wantErr: "attribute href"},
		{name: "a style", drawing: `<svg viewBox="0 0 24 24"><path style="fill:red" d="M0 0"/></svg>`, wantErr: "attribute style"},
		{name: "another document inside", drawing: `<svg viewBox="0 0 24 24"><foreignObject/></svg>`, wantErr: "<foreignObject> element"},
		{name: "an image", drawing: `<svg viewBox="0 0 24 24"><image/></svg>`, wantErr: "<image> element"},
		{name: "text", drawing: `<svg viewBox="0 0 24 24">hello</svg>`, wantErr: "holds text"},
		{name: "no drawing at all", drawing: `<p>hello</p>`, wantErr: "does not open on an <svg> element"},
		{name: "two elements", drawing: `<svg viewBox="0 0 24 24"/><svg viewBox="0 0 24 24"/>`, wantErr: "more than one element"},
		{name: "markup that does not close", drawing: `<svg viewBox="0 0 24 24"><path>`, wantErr: "not well formed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewIcons(fstest.MapFS{"icons/test/bad.svg": {Data: []byte(tt.drawing)}}, "test")
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestNewIcons_FailsOnAnEmptyPack(t *testing.T) {
	_, err := NewIcons(fstest.MapFS{"icons/test/manifest.json": {Data: []byte(`{}`)}}, "test")
	require.ErrorContains(t, err, "holds no drawing")
}
