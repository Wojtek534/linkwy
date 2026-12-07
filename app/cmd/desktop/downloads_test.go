//go:build darwin || windows

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveDownload_PublishesWholeFileAndCleansUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.zip")
	require.NoError(t, os.WriteFile(path, []byte("old export"), 0600))
	require.NoError(t, saveDownload(path, []byte("new export")))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "new export", string(data))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	// An existing directory cannot be replaced by an export, and the partial file is removed.
	require.Error(t, saveDownload(dir, []byte("failed export")))
	assert.DirExists(t, dir)
	entries, err = os.ReadDir(filepath.Dir(dir))
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".linkwy-export-")
	}
}
