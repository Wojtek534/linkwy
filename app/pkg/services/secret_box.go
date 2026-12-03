package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// ErrSecretUnreadable reports a stored secret that the key does not open: it was changed, or sealed by another key.
var ErrSecretUnreadable = errors.New("the stored secret cannot be read")

// SecretBox seals what Linkwy stores for later use — a user's own service key — so that a copy of the database
// alone gives none of it away. It is AES-256-GCM under the key kept beside the database.
type SecretBox struct {
	aead cipher.AEAD
}

// NewSecretBox returns the box of a key of 32 bytes.
func NewSecretBox(key []byte) (*SecretBox, error) {
	if len(key) != encryptionKeySize {
		return nil, fmt.Errorf("the encryption key has %d bytes, not %d", len(key), encryptionKeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("preparing the encryption key: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("preparing the encryption key: %w", err)
	}
	return &SecretBox{aead: aead}, nil
}

// Seal returns secret sealed, under a nonce of its own that leads the result.
func (b *SecretBox) Seal(secret string) ([]byte, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("making a nonce: %w", err)
	}
	return b.aead.Seal(nonce, nonce, []byte(secret), nil), nil
}

// Open returns the secret a sealed value holds, and ErrSecretUnreadable where it is not what Seal gave.
func (b *SecretBox) Open(sealed []byte) (string, error) {
	size := b.aead.NonceSize()
	if len(sealed) < size {
		return "", ErrSecretUnreadable
	}
	secret, err := b.aead.Open(nil, sealed[:size], sealed[size:], nil)
	if err != nil {
		return "", ErrSecretUnreadable
	}
	return string(secret), nil
}
