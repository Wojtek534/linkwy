package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/handlers"
)

// freePort returns a port of the loopback address that nothing listens on at the moment.
func freePort(t *testing.T) int {
	t.Helper()
	var listen net.ListenConfig
	listener, err := listen.Listen(t.Context(), "tcp", net.JoinHostPort(loopback, "0"))
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())
	return port
}

// settings points the program at a temporary data folder and the given port, as the desktop edition.
func settings(t *testing.T, port int) {
	t.Helper()
	t.Setenv("LW_EDITION", "desktop")
	t.Setenv("LW_DATA_DIR", t.TempDir())
	t.Setenv("LW_HTTP_HOST", "")
	t.Setenv("LW_HTTP_PORT", strconv.Itoa(port))
	t.Setenv("LW_LOG_LEVEL", "error")
}

// get asks the address and returns the answer's status and body.
func get(t *testing.T, address string) (int, string, error) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, http.NoBody)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0, "", err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, string(body), nil
}

// TestStart_AnswersUntilStopped opens a database in a temporary folder.
func TestStart_AnswersUntilStopped(t *testing.T) {
	port := freePort(t)
	settings(t, port)

	s, err := Start(t.Context(), "test")
	require.NoError(t, err)
	assert.Equal(t, "http://127.0.0.1:"+strconv.Itoa(port), s.URL())
	assert.DirExists(t, s.DataDir())

	status, body, err := get(t, s.URL()+handlers.PathUp)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "ok", body)

	require.NoError(t, s.Stop(t.Context()))
	_, _, err = get(t, s.URL()+handlers.PathUp)
	require.Error(t, err, "a stopped server still answers")
	select {
	case failure := <-s.Failed():
		t.Fatalf("a stop was reported as a failure: %v", failure)
	default:
	}
}

// TestStart_FailsOnATakenPort opens a database in a temporary folder.
func TestStart_FailsOnATakenPort(t *testing.T) {
	var listen net.ListenConfig
	taken, err := listen.Listen(t.Context(), "tcp", net.JoinHostPort(loopback, "0"))
	require.NoError(t, err)
	port := taken.Addr().(*net.TCPAddr).Port
	settings(t, port)

	_, err = Start(t.Context(), "test")
	require.ErrorContains(t, err, "listening on 127.0.0.1:"+strconv.Itoa(port))

	// The failed start closed its database: once the port is free, the same folder opens again.
	require.NoError(t, taken.Close())
	s, err := Start(t.Context(), "test")
	require.NoError(t, err)
	require.NoError(t, s.Stop(t.Context()))
}

// TestStop_RunsAfterItsContextEnded opens a database in a temporary folder.
func TestStop_RunsAfterItsContextEnded(t *testing.T) {
	settings(t, freePort(t))
	s, err := Start(t.Context(), "test")
	require.NoError(t, err)

	ended, cancel := context.WithCancel(t.Context())
	cancel()
	require.NoError(t, s.Stop(ended))
}
