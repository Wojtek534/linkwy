package main

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// settings points the program at a temporary data folder and a free port of the loopback address.
func settings(t *testing.T) {
	t.Helper()
	var listen net.ListenConfig
	listener, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())

	t.Setenv("LW_EDITION", "server")
	t.Setenv("LW_DATA_DIR", t.TempDir())
	t.Setenv("LW_HTTP_HOST", "127.0.0.1")
	t.Setenv("LW_HTTP_PORT", strconv.Itoa(port))
	t.Setenv("LW_LOG_LEVEL", "error")
}

func TestRun_RefusesWhatItDoesNotKnow(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "a command it does not have", args: []string{"sing"}},
		{name: "a second argument", args: []string{"serve", "twice"}},
		{name: "a backup to nowhere", args: []string{"backup"}},
		{name: "a restore from two files", args: []string{"restore", "one.db", "two.db"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, 2, run(t.Context(), tt.args))
		})
	}
}

func TestRun_PrintsItsVersion(t *testing.T) {
	assert.Equal(t, 0, run(t.Context(), []string{"version"}))
}

// TestRun_HealthFollowsTheServer opens a database in a temporary folder.
func TestRun_HealthFollowsTheServer(t *testing.T) {
	settings(t)
	assert.Equal(t, 1, run(t.Context(), []string{"health"}), "health passed with nothing running")

	s, err := server.Start(t.Context(), "test")
	require.NoError(t, err)
	assert.Equal(t, 0, run(t.Context(), []string{"health"}), "health failed on a running server")

	require.NoError(t, s.Stop(t.Context()))
	assert.Equal(t, 1, run(t.Context(), []string{"health"}), "health passed on a stopped server")
}

// TestRun_BackupCopiesAndRestoreWaitsForAStop opens a database in a temporary folder.
func TestRun_BackupCopiesAndRestoreWaitsForAStop(t *testing.T) {
	settings(t)
	dataDir := os.Getenv("LW_DATA_DIR")
	copied := filepath.Join(t.TempDir(), "linkwy-copy.db")
	assert.Equal(t, 1, run(t.Context(), []string{"backup", copied}), "a backup of a folder that holds no database")

	s, err := server.Start(t.Context(), "test")
	require.NoError(t, err)
	assert.Equal(t, 0, run(t.Context(), []string{"backup", copied}), "the whole database is copied while the server runs")
	require.NoError(t, services.CheckDatabaseFile(t.Context(), copied, migrations.Files))
	assert.Equal(t, 1, run(t.Context(), []string{"backup", copied}), "a copy is never written over")
	assert.Equal(t, 1, run(t.Context(), []string{"restore", copied}), "a restore is refused while a Linkwy answers on the port")
	require.NoError(t, s.Stop(t.Context()))

	notes := filepath.Join(t.TempDir(), "notes.txt")
	require.NoError(t, os.WriteFile(notes, []byte("not a database"), 0o600))
	assert.Equal(t, 1, run(t.Context(), []string{"restore", notes}), "a file that is no Linkwy database")
	assert.Equal(t, 0, run(t.Context(), []string{"restore", copied}))
	entries, err := os.ReadDir(dataDir)
	require.NoError(t, err)
	aside := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "linkwy.db.bak-") && !strings.HasSuffix(entry.Name(), "-wal") && !strings.HasSuffix(entry.Name(), "-shm") {
			aside++
		}
	}
	assert.Equal(t, 1, aside, "the database that stood is set aside, and left")

	again, err := server.Start(t.Context(), "test")
	require.NoError(t, err, "the program starts on the restored database")
	require.NoError(t, again.Stop(t.Context()))
}

func TestServeRestrictsDesktopCLIToDevelopment(t *testing.T) {
	t.Setenv("LW_EDITION", "desktop")
	t.Setenv("LW_DATA_DIR", t.TempDir())
	previous := version
	t.Cleanup(func() { version = previous })
	for _, test := range []struct{ build, port string }{{"v1.0.0", "8456"}, {"dev", "8455"}} {
		version = test.build
		t.Setenv("LW_HTTP_PORT", test.port)
		require.ErrorContains(t, serve(t.Context()), "use the Linkwy desktop app")
	}
}
