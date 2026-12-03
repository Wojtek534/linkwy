package services

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretBox_OpensOnlyWhatItSealed(t *testing.T) {
	key := bytes.Repeat([]byte{7}, encryptionKeySize)
	box, err := NewSecretBox(key)
	require.NoError(t, err)

	first, err := box.Seal("a service key")
	require.NoError(t, err)
	second, err := box.Seal("a service key")
	require.NoError(t, err)
	assert.NotEqual(t, first, second, "every sealing has a nonce of its own")
	assert.NotContains(t, string(first), "service")

	opened, err := box.Open(first)
	require.NoError(t, err)
	assert.Equal(t, "a service key", opened)

	changed := bytes.Clone(first)
	changed[len(changed)-1] ^= 1
	_, err = box.Open(changed)
	require.ErrorIs(t, err, ErrSecretUnreadable)
	_, err = box.Open([]byte("short"))
	require.ErrorIs(t, err, ErrSecretUnreadable)

	other, err := NewSecretBox(bytes.Repeat([]byte{8}, encryptionKeySize))
	require.NoError(t, err)
	_, err = other.Open(first)
	require.ErrorIs(t, err, ErrSecretUnreadable, "another key opens nothing")

	_, err = NewSecretBox([]byte("too short"))
	require.Error(t, err)
}
