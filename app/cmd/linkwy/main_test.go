package main

import (
	"net"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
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
