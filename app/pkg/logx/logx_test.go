package logx

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_RedactsSecretsByFieldName(t *testing.T) {
	tests := []struct {
		name   string
		format Format
	}{
		{name: "as text", format: FormatText},
		{name: "as JSON", format: FormatJSON},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			l := New(&out, tt.format, slog.LevelDebug)
			l.Info("signed in",
				"email", "ada@example.com",
				"password", "correct horse",
				"Set-Cookie", "__Host-linkwy=s3ss10n",
				"api_key_prefix", "lwy_1234",
				slog.Group("request", slog.String("Authorization", "Bearer t0k3n"), slog.String("path", "/notes")),
				Err(errors.New("first line\nforged=line")),
			)
			line := out.String()
			for _, secret := range []string{"correct horse", "s3ss10n", "lwy_1234", "t0k3n"} {
				assert.NotContains(t, line, secret)
			}
			assert.Contains(t, line, "ada@example.com")
			assert.Contains(t, line, "/notes")
			assert.Contains(t, line, redacted)
			assert.Equal(t, 1, bytes.Count(out.Bytes(), []byte("\n")), "a line break in a value cannot start a new line")
		})
	}
}

func TestBase_DiscardsUntilInit(t *testing.T) {
	logger.Store(nil)
	assert.NotPanics(t, func() { Info("nobody reads this") })

	var out bytes.Buffer
	Init(&out, FormatJSON, slog.LevelInfo)
	t.Cleanup(func() { logger.Store(nil) })
	Debug("below the level")
	Warn("kept", "count", 2)
	assert.NotContains(t, out.String(), "below the level")
	assert.Contains(t, out.String(), `"msg":"kept"`)
	assert.Contains(t, out.String(), `"count":2`)
}

// It needs the disk: a log folder that fills over ten days.
func TestDailyFile_KeepsSevenDays(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	file, err := NewDailyFile(dir)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, file.Close()) })

	day := time.Date(2026, 11, 20, 23, 59, 0, 0, time.UTC)
	file.now = func() time.Time { return day }
	for range 10 {
		_, err := file.Write([]byte("a line\n"))
		require.NoError(t, err)
		_, err = file.Write([]byte("another\n"))
		require.NoError(t, err)
		day = day.AddDate(0, 0, 1)
	}

	names, err := filepath.Glob(filepath.Join(dir, "*"))
	require.NoError(t, err)
	require.Len(t, names, dailyKept)
	assert.Equal(t, "linkwy-2026-11-23.log", filepath.Base(names[0]))
	assert.Equal(t, "linkwy-2026-11-29.log", filepath.Base(names[len(names)-1]))
	content, err := os.ReadFile(names[0])
	require.NoError(t, err)
	assert.Equal(t, "a line\nanother\n", string(content))
}
