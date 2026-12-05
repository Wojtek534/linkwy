package services

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	backupPreviewPrefix = ".backup-preview-"
	backupPreviewKeep   = 24 * time.Hour
)

// SweepPreviews reclaims legacy named snapshots left by an interrupted older build.
// New snapshots are unlinked immediately or deleted by the OS when their handle closes.
func (b *Backups) SweepPreviews(now time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.sweepPreviews(now)
}

func (b *Backups) sweepPreviews(now time.Time) error {
	root, err := os.OpenRoot(b.c.DataDir)
	if err != nil {
		return fmt.Errorf("opening the snapshot folder: %w", err)
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return fmt.Errorf("listing backup preview remnants: %w", err)
	}
	var failed error
	for _, entry := range entries {
		if !legacyBackupPreviewName(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				failed = errors.Join(failed, fmt.Errorf("checking an abandoned backup preview: %w", err))
			}
			continue
		}
		if !info.Mode().IsRegular() || now.Sub(info.ModTime()) <= backupPreviewKeep {
			continue
		}
		if err := root.Remove(entry.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			failed = errors.Join(failed, fmt.Errorf("removing an abandoned backup preview: %w", err))
		}
	}
	return failed
}

// legacyBackupPreviewName matches os.CreateTemp's decimal uint32 suffix exactly.
func legacyBackupPreviewName(name string) bool {
	suffix, ok := strings.CutPrefix(name, backupPreviewPrefix)
	if !ok {
		return false
	}
	number, err := strconv.ParseUint(suffix, 10, 32)
	return err == nil && strconv.FormatUint(number, 10) == suffix
}
