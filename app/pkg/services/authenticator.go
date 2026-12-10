package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- RFC 6238's interoperable authenticator profile uses HMAC-SHA-1.
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// AuthenticatorKey creates a 160-bit shared key for authenticator apps.
func AuthenticatorKey() string {
	key := make([]byte, 20)
	rand.Read(key)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key)
}

func timeCode(key []byte, step int64, digits int) string {
	var count [8]byte
	binary.BigEndian.PutUint64(count[:], uint64(step)) // #nosec G115 -- callers supply nonnegative time steps.
	mac := hmac.New(sha1.New, key)
	mac.Write(count[:])
	hash := mac.Sum(nil)
	offset := hash[len(hash)-1] & 15
	truncated := binary.BigEndian.Uint32(hash[offset:]) & 0x7fffffff
	mod := uint32(1000000)
	if digits == 8 {
		mod = 100000000
	}
	return fmt.Sprintf("%0*d", digits, truncated%mod)
}

// AuthenticatorStep checks six digits in the current or adjacent 30-second step.
// Returning the accepted counter lets the credential transaction record it once.
func AuthenticatorStep(secret, code string, now time.Time, last int64) (int64, bool) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil || len(key) != 20 || len(code) != 6 {
		return 0, false
	}
	center := now.Unix() / 30
	var accepted int64 = -1
	for step := center - 1; step <= center+1; step++ {
		if step >= 0 && subtle.ConstantTimeCompare([]byte(timeCode(key, step, 6)), []byte(code)) == 1 && step > last {
			accepted = step
		}
	}
	return accepted, accepted >= 0
}

// RecoveryHash is the stored form of a high-entropy one-use recovery code.
func RecoveryHash(code string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return hex.EncodeToString(sum[:])
}
