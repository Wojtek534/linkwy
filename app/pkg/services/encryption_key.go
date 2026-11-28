package services

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

const (
	encryptionKeyFile = "linkwy.key"
	encryptionKeySize = 32 // bytes: a key for AES-256
)

// LoadEncryptionKey returns the key that encrypts what Linkwy stores for later use — a user's own service key, a
// second factor's secret. It is made on the first start and kept in a file beside the database, readable by its
// user alone: never in the database, and so never in a copy or an archive of it. A file that is there and is not
// a whole key stops the start; it is never replaced, since what the old key encrypted could not be read again.
func LoadEncryptionKey(dir string) (key []byte, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("opening the data folder %s: %w", dir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	// The file is made only where there is none: of two starts at once, one makes the key and the other reads it.
	file, err := root.OpenFile(encryptionKeyFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, dataFileMode)
	switch {
	case err == nil:
		key = make([]byte, encryptionKeySize)
		if _, err := rand.Read(key); err != nil {
			return nil, errors.Join(fmt.Errorf("making the encryption key: %w", err), file.Close())
		}
		if _, err := file.Write(key); err != nil {
			return nil, errors.Join(fmt.Errorf("saving the encryption key: %w", err), file.Close())
		}
		if err := file.Close(); err != nil {
			return nil, fmt.Errorf("saving the encryption key: %w", err)
		}
		return key, nil
	case !errors.Is(err, fs.ErrExist):
		return nil, fmt.Errorf("making the encryption key: %w", err)
	}

	file, err = root.Open(encryptionKeyFile)
	if err != nil {
		return nil, fmt.Errorf("opening the encryption key: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	key, err = io.ReadAll(io.LimitReader(file, encryptionKeySize+1))
	if err != nil {
		return nil, fmt.Errorf("reading the encryption key: %w", err)
	}
	if len(key) != encryptionKeySize {
		return nil, fmt.Errorf("the encryption key in %s is not %d bytes long; it is left as it is", dir, encryptionKeySize)
	}
	return key, nil
}
