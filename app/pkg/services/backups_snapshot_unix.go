//go:build !windows

package services

import (
	"errors"
	"fmt"
	"os"
)

// newBackupSnapshot unlinks its name immediately; the open descriptor survives until close or process exit.
func newBackupSnapshot(dir string) (*os.File, error) {
	file, err := os.CreateTemp(dir, backupPreviewPrefix+"*")
	if err != nil {
		return nil, fmt.Errorf("creating a backup snapshot: %w", err)
	}
	if err := os.Remove(file.Name()); err != nil {
		return nil, errors.Join(fmt.Errorf("unlinking a backup snapshot: %w", err), file.Close())
	}
	return file, nil
}
