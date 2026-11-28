package services

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// It needs the disk: the key is a file beside the database.
func TestLoadEncryptionKey_MakesTheKeyOnce(t *testing.T) {
	dir := t.TempDir()
	first, err := LoadEncryptionKey(dir)
	require.NoError(t, err)
	assert.Len(t, first, encryptionKeySize)
	assert.NotEqual(t, make([]byte, encryptionKeySize), first)

	second, err := LoadEncryptionKey(dir)
	require.NoError(t, err)
	assert.Equal(t, first, second, "a second start reads the key the first one made")

	other, err := LoadEncryptionKey(t.TempDir())
	require.NoError(t, err)
	assert.NotEqual(t, first, other, "every data folder has a key of its own")

	if runtime.GOOS != "windows" { // Windows has no such modes
		info, err := os.Stat(filepath.Join(dir, encryptionKeyFile))
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(dataFileMode), info.Mode().Perm())
	}
}

// It needs the disk: a key that is not whole must stop the start and stay as it is.
func TestLoadEncryptionKey_LeavesABrokenKeyAlone(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
	}{
		{name: "cut short", content: []byte("half a key")},
		{name: "too long", content: make([]byte, encryptionKeySize+8)},
		{name: "empty", content: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, encryptionKeyFile)
			require.NoError(t, os.WriteFile(path, tt.content, dataFileMode))

			_, err := LoadEncryptionKey(dir)
			require.ErrorContains(t, err, "is not 32 bytes long")
			kept, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Len(t, kept, len(tt.content))
		})
	}
}
