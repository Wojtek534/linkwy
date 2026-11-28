package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestLoad_ReadsDefaultsUnderVariables(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr string
	}{
		{
			name: "the built-in defaults",
			want: Config{Edition: domain.EditionDesktop},
		},
		{
			name: "a variable over a default",
			env:  map[string]string{"LW_EDITION": "server"},
			want: Config{Edition: domain.EditionServer},
		},
		{
			name: "a variable for a nested key",
			env:  map[string]string{"LW_DATA_DIR": "/srv/linkwy"},
			want: Config{Edition: domain.EditionDesktop, Data: DataConfig{Dir: "/srv/linkwy"}},
		},
		{
			name:    "an edition Linkwy does not have",
			env:     map[string]string{"LW_EDITION": "cloud"},
			wantErr: `edition "cloud" is not one of desktop, server`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LW_EDITION", "")
			t.Setenv("LW_DATA_DIR", "")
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
