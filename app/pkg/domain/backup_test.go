package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackupName_StrictDates(t *testing.T) {
	for _, tt := range []struct {
		name  string
		valid bool
	}{
		{"linkwy-backup-2026-12-05.zip", true}, {"linkwy-backup-2024-02-29.zip", true},
		{"linkwy-backup-2026-02-29.zip", false}, {"linkwy-backup-2026-1-01.zip", false},
		{"../linkwy-backup-2026-12-05.zip", false}, {".linkwy-backup-2026-12-05.zip.part", false}, {"other.zip", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			day, err := ParseBackupName(tt.name)
			if !tt.valid {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.name, BackupName(day))
		})
	}
	assert.Equal(t, "linkwy-backup-2026-12-05.zip", BackupName(time.Date(2026, 12, 5, 0, 30, 0, 0, time.FixedZone("local", 3600))))
}

func TestBackupFolderParams_Clean(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
		valid             bool
	}{
		{"disabled", " ", "", true}, {"cleaned", " /tmp/backups/../saved ", "/tmp/saved", true}, {"relative", "backups", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			params := BackupFolderParams{Dir: tt.input}
			err := params.Clean()
			if !tt.valid {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, params.Dir)
		})
	}
}
