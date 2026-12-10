package services

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/argon2"
)

func TestNewPasswordHash_StoresTheExactPasswordWithIndependentSalts(t *testing.T) {
	password := "  " + strings.Repeat("台", 64) + "  "
	hash, err := newPasswordHash(password)
	require.NoError(t, err)
	again, err := newPasswordHash(password)
	require.NoError(t, err)
	parts := strings.Split(hash, "$")
	require.Len(t, parts, 6)
	assert.Equal(t, []string{"", "argon2id", "v=19", "m=19456,t=2,p=1"}, parts[:4])
	assert.NotEqual(t, parts[4], strings.Split(again, "$")[4])
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	require.NoError(t, err)
	require.Len(t, salt, 16)
	sum := argon2.IDKey([]byte(password), salt, 2, 19456, 1, 32)
	assert.Equal(t, base64.RawStdEncoding.EncodeToString(sum), parts[5])
	_, err = newPasswordHash(strings.Repeat("界", 14))
	require.ErrorIs(t, err, errPasswordLength)
	_, err = newPasswordHash(strings.Repeat("界", 15))
	require.NoError(t, err)
	_, err = newPasswordHash(strings.Repeat("1", 15))
	require.ErrorIs(t, err, errCommonPassword)
}
