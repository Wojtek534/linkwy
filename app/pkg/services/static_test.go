package services

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatic_TagFollowsTheFiles(t *testing.T) {
	files := fstest.MapFS{"css/app.css": {Data: []byte("a")}, "js/app.js": {Data: []byte("b")}}
	first, err := NewStatic(files)
	require.NoError(t, err)
	same, err := NewStatic(files)
	require.NoError(t, err)
	assert.Equal(t, first.Tag(), same.Tag(), "the same files gave two tags")
	assert.Len(t, first.Tag(), staticTagLen)

	tests := []struct {
		name  string
		files fstest.MapFS
	}{
		{name: "a file's content changed", files: fstest.MapFS{"css/app.css": {Data: []byte("c")}, "js/app.js": {Data: []byte("b")}}},
		{name: "a file was renamed", files: fstest.MapFS{"css/main.css": {Data: []byte("a")}, "js/app.js": {Data: []byte("b")}}},
		{name: "a file was added", files: fstest.MapFS{"css/app.css": {Data: []byte("a")}, "js/app.js": {Data: []byte("b")}, "js/more.js": {}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changed, err := NewStatic(tt.files)
			require.NoError(t, err)
			assert.NotEqual(t, first.Tag(), changed.Tag())
		})
	}
}

func TestStatic_GivesAnAddressOnlyToAFileItHolds(t *testing.T) {
	s, err := NewStatic(fstest.MapFS{"css/app.css": {Data: []byte("a")}, "css/.hidden": {Data: []byte("b")}})
	require.NoError(t, err)

	address, err := s.Path("css/app.css")
	require.NoError(t, err)
	assert.Equal(t, "/static/"+s.Tag()+"/css/app.css", address)

	for _, name := range []string{"css/none.css", "css", "../secret", "/css/app.css", "css/.hidden", ""} {
		_, err := s.Path(name)
		require.Error(t, err, name)
	}
}
