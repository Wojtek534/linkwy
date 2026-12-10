package services

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"github.com/wojtek534/linkwy/app/data"
)

const (
	passwordMemory    = 19 * 1024 // KiB used by each Argon2id invocation
	passwordPasses    = 2
	passwordLanes     = 1
	passwordHashBytes = 32
)

var (
	commonPasswords   = strings.Split(strings.TrimSuffix(data.CommonPasswords, "\n"), "\n")
	errPasswordLength = errors.New("use at least 15 characters and at most 1024 UTF-8 bytes")
	errCommonPassword = errors.New("choose another password because this one is commonly used")
)

// newPasswordHash checks a new password offline, preserving its exact bytes when hashing.
func newPasswordHash(password string) (string, error) {
	if len(password) > 1024 || !utf8.ValidString(password) || utf8.RuneCountInString(password) < 15 {
		return "", errPasswordLength
	}
	if _, found := slices.BinarySearch(commonPasswords, strings.ToLower(strings.TrimSpace(password))); found {
		return "", errCommonPassword
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating password salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, passwordPasses, passwordMemory, passwordLanes, passwordHashBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, passwordMemory, passwordPasses, passwordLanes, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

// MatchesPassword verifies the bounded Argon2id profile this release writes. An unknown
// account or malformed record still incurs one derivation, without trusting stored cost parameters.
func MatchesPassword(encoded, password string) bool {
	const prefix = "$argon2id$v=19$m=19456,t=2,p=1$"
	var salt [16]byte
	var expected [passwordHashBytes]byte
	valid := false
	if tail, ok := strings.CutPrefix(encoded, prefix); ok && len(tail) == 66 {
		s, k, ok := strings.Cut(tail, "$")
		saltBytes, se := base64.RawStdEncoding.Strict().DecodeString(s)
		keyBytes, ke := base64.RawStdEncoding.Strict().DecodeString(k)
		if ok && se == nil && ke == nil && len(saltBytes) == len(salt) && len(keyBytes) == len(expected) {
			copy(salt[:], saltBytes)
			copy(expected[:], keyBytes)
			valid = true
		}
	}
	if len(password) > 1024 {
		password = ""
		valid = false
	}
	actual := argon2.IDKey([]byte(password), salt[:], passwordPasses, passwordMemory, passwordLanes, passwordHashBytes)
	return subtle.ConstantTimeCompare(actual, expected[:]) == 1 && valid
}
