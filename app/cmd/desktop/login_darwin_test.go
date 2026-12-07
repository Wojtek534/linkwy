package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoginRegistration(t *testing.T) {
	dir := t.TempDir()
	const exe = "/Applications/Linkwy & Notes.app/Contents/MacOS/Linkwy"
	path := filepath.Join(dir, "com.linkwy.desktop.plist")
	require.NoError(t, updateLaunchAgent(dir, exe, false))
	require.NoFileExists(t, path)
	require.NoError(t, updateLaunchAgent(dir, exe, true))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), "/Applications/Linkwy &amp; Notes.app/Contents/MacOS/Linkwy")
	require.Contains(t, string(data), "<key>RunAtLoad</key><true/>")
	require.NoError(t, updateLaunchAgent(dir, exe, false))
	require.NoFileExists(t, path)
}
