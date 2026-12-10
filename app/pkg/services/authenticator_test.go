package services

import (
	"encoding/base32"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// RFC 6238 appendix B specifies the eight-digit results for this 20-byte SHA-1 secret.
func TestAuthenticator_RFC6238AndReplay(t *testing.T) {
	key := []byte("12345678901234567890")
	encoded := base32.StdEncoding.EncodeToString(key)
	for _, v := range []struct {
		at   int64
		want string
	}{{59, "94287082"}, {1111111109, "07081804"}, {1111111111, "14050471"}, {1234567890, "89005924"}, {2000000000, "69279037"}, {20000000000, "65353130"}} {
		now := time.Unix(v.at, 0)
		require.Equal(t, v.want, timeCode(key, v.at/30, 8))
		step, ok := AuthenticatorStep(encoded, v.want[2:], now, -1)
		require.True(t, ok)
		require.Equal(t, v.at/30, step)
		_, ok = AuthenticatorStep(encoded, v.want[2:], now.Add(30*time.Second), step)
		assert.False(t, ok)
	}
}

func TestMatchesPassword_BoundedProfileAndExactInput(t *testing.T) {
	const input = "  a long fixture with spaces  "
	hash, err := HashAccountPassword(input)
	require.NoError(t, err)
	assert.True(t, MatchesPassword(hash, input))
	assert.False(t, MatchesPassword(hash, input[1:]))
	assert.False(t, MatchesPassword("", input))
	assert.False(t, MatchesPassword("$argon2id$v=19$m=999999999,t=2,p=1$", input))
}
