package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestLoad_ReadsDefaultsUnderVariables(t *testing.T) {
	uploads := UploadConfig{ImportMB: 50, AppearanceMB: 5}
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr string
	}{
		{
			name: "the built-in defaults",
			want: Config{Edition: domain.EditionDesktop, Log: LogConfig{Level: "info"}, Upload: uploads},
		},
		{
			name: "a variable over a default",
			env:  map[string]string{"LW_EDITION": "server"},
			want: Config{Edition: domain.EditionServer, Log: LogConfig{Level: "info"}, Upload: uploads},
		},
		{
			name: "a variable for a nested key",
			env:  map[string]string{"LW_DATA_DIR": "/srv/linkwy", "LW_HTTP_PORT": "9000", "LW_LOG_LEVEL": "debug"},
			want: Config{Edition: domain.EditionDesktop, Data: DataConfig{Dir: "/srv/linkwy"}, HTTP: HTTPConfig{Port: 9000}, Log: LogConfig{Level: "debug"}, Upload: uploads},
		},
		{
			name: "a server that takes larger files",
			env:  map[string]string{"LW_UPLOAD_IMPORT_MB": "60", "LW_UPLOAD_APPEARANCE_MB": "8"},
			want: Config{Edition: domain.EditionDesktop, Log: LogConfig{Level: "info"}, Upload: UploadConfig{ImportMB: 60, AppearanceMB: 8}},
		},
		{
			name:    "an import with no size",
			env:     map[string]string{"LW_UPLOAD_IMPORT_MB": "0"},
			wantErr: "upload.import_mb 0 is not between 1 and 2048",
		},
		{
			name:    "an archive too large to hold in memory",
			env:     map[string]string{"LW_UPLOAD_APPEARANCE_MB": "65"},
			wantErr: "upload.appearance_mb 65 is not between 1 and 64",
		},
		{
			name:    "a level the log does not have",
			env:     map[string]string{"LW_LOG_LEVEL": "loud"},
			wantErr: `log.level "loud" is not one of debug, info, warn, error`,
		},
		{
			name:    "a port that is none",
			env:     map[string]string{"LW_HTTP_PORT": "70000"},
			wantErr: "http.port 70000 is no port",
		},
		{
			name:    "an edition Linkwy does not have",
			env:     map[string]string{"LW_EDITION": "cloud"},
			wantErr: `edition "cloud" is not one of desktop, server`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"LW_EDITION", "LW_DATA_DIR", "LW_HTTP_HOST", "LW_HTTP_PORT", "LW_LOG_LEVEL", "LW_UPLOAD_IMPORT_MB", "LW_UPLOAD_APPEARANCE_MB"} {
				t.Setenv(key, "")
			}
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			got, err := Load()
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestConfig_DataDir(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("AppData", filepath.Join(t.TempDir(), "AppData"))

	tests := []struct {
		name     string
		config   Config
		want     string
		wantLast string
	}{
		{name: "a folder that is set", config: Config{Edition: domain.EditionServer, Data: DataConfig{Dir: "/srv/linkwy"}}, want: "/srv/linkwy"},
		{name: "a server's own", config: Config{Edition: domain.EditionServer}, want: "/data"},
		{name: "the desktop's own", config: Config{Edition: domain.EditionDesktop}, wantLast: "Linkwy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.config.DataDir()
			require.NoError(t, err)
			if tt.wantLast != "" {
				assert.Equal(t, tt.wantLast, filepath.Base(got))
				assert.True(t, filepath.IsAbs(got))
				return
			}
			want, err := filepath.Abs(tt.want)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestConfig_Address(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		want   string
	}{
		{name: "the desktop's own", config: Config{Edition: domain.EditionDesktop}, want: "127.0.0.1:8455"},
		{name: "a server's own", config: Config{Edition: domain.EditionServer}, want: ":8080"},
		{name: "a server's, as set", config: Config{Edition: domain.EditionServer, HTTP: HTTPConfig{Host: "10.0.0.5", Port: 9000}}, want: "10.0.0.5:9000"},
		{name: "the desktop never leaves the loopback address", config: Config{Edition: domain.EditionDesktop, HTTP: HTTPConfig{Host: "0.0.0.0", Port: 9000}}, want: "127.0.0.1:9000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.config.Address())
		})
	}
}

func TestLoad_BackupFolderFromEnvironment(t *testing.T) {
	t.Setenv("LW_BACKUP_DIR", "/tmp/server-backups")
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "/tmp/server-backups", c.Backup.Dir)
}
