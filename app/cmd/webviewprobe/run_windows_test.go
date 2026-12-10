package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestRemoveProbeProfile_WaitsForLockedJournal(t *testing.T) {
	profile := t.TempDir()
	path := filepath.Join(profile, "journal.baj")
	file, err := os.Create(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })
	require.ErrorIs(t, os.Remove(path), windows.ERROR_SHARING_VIOLATION)

	released := make(chan error, 1)
	time.AfterFunc(250*time.Millisecond, func() { released <- file.Close() })
	require.NoError(t, removeProbeProfile(profile))
	require.NoError(t, <-released)
	require.NoDirExists(t, profile)
}
