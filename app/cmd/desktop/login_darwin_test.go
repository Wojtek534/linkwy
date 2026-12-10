package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoginRegistration(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "LaunchAgents")
	contents := filepath.Join(root, "App builds & fixtures", "Linkwy.app", "Contents")
	require.NoError(t, os.MkdirAll(filepath.Join(contents, "MacOS"), 0700))
	info, err := os.ReadFile("Info.plist")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(contents, "Info.plist"), info, 0600))
	exe := filepath.Join(contents, "MacOS", "Linkwy")
	dataDir := filepath.Join(root, "dev & data")
	path := filepath.Join(dir, desktopBundleID+".plist")
	require.NoError(t, updateLaunchAgent(t.Context(), dir, exe, dataDir, false))
	require.NoFileExists(t, path)
	require.NoError(t, os.MkdirAll(dir, 0700))
	legacy := []byte("<plist><dict><key>ProgramArguments</key><array><string>/tmp/go-build/exe/desktop</string></array></dict></plist>")
	require.NoError(t, os.WriteFile(path, legacy, 0600))
	require.Error(t, updateLaunchAgent(t.Context(), dir, "/tmp/go-build/exe/desktop", dataDir, true))
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, legacy, before)
	require.NoError(t, updateLaunchAgent(t.Context(), dir, exe, dataDir, true))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), "/App builds &amp; fixtures/Linkwy.app/Contents/MacOS/Linkwy")
	require.Contains(t, string(data), "<key>AssociatedBundleIdentifiers</key><array><string>com.linkwy.desktop</string></array>")
	require.Contains(t, string(data), "<key>LW_DATA_DIR</key><string>")
	require.Contains(t, string(data), "dev &amp; data</string>")
	require.NotContains(t, string(data), "go-build")
	first, err := os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, updateLaunchAgent(t.Context(), dir, exe, dataDir, true))
	second, err := os.Stat(path)
	require.NoError(t, err)
	require.True(t, os.SameFile(first, second), "an unchanged registration keeps its inode")
	require.NoError(t, updateLaunchAgent(t.Context(), dir, exe, "", true))
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(data), "EnvironmentVariables")
	require.NoError(t, updateLaunchAgent(t.Context(), dir, "/tmp/go-build/exe/desktop", "", false))
	require.NoFileExists(t, path)
}
