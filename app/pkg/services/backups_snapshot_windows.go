package services

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Windows closes every process handle on exit, including a snapshot whose Go defer could not run.
const backupDeleteOnClose = 0x04000000 // FILE_FLAG_DELETE_ON_CLOSE, not exported by syscall

// newBackupSnapshot asks Windows to delete the private file when its last handle closes.
func newBackupSnapshot(dir string) (*os.File, error) {
	file, err := os.CreateTemp(dir, backupPreviewPrefix+"*")
	if err != nil {
		return nil, fmt.Errorf("creating a backup snapshot: %w", err)
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		return nil, errors.Join(err, os.Remove(name))
	}
	path, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, errors.Join(err, os.Remove(name))
	}
	handle, err := syscall.CreateFile(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING,
		syscall.FILE_ATTRIBUTE_NORMAL|backupDeleteOnClose, 0)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("opening a temporary backup snapshot: %w", err), os.Remove(name))
	}
	return os.NewFile(uintptr(handle), name), nil
}
