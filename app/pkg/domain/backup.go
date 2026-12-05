package domain

import (
	"errors"
	"path/filepath"
	"strings"
	"time"
)

// BackupsKept is the number of dated archives retained in a backup folder.
const BackupsKept = 14

// BackupFolderParams holds the desktop's absolute backup path.
type BackupFolderParams struct {
	Dir string `form:"dir" label:"Backup folder" validate:"max=1024" help:"An existing folder outside Linkwy’s data folder. Leave empty to turn off daily backups."`
}

// Clean normalizes a path without turning a relative path into an absolute one.
func (p *BackupFolderParams) Clean() error {
	p.Dir = strings.TrimSpace(p.Dir)
	if p.Dir == "" {
		return nil
	}
	if len(p.Dir) > 1024 || !filepath.IsAbs(p.Dir) {
		return errors.New("choose an absolute folder path of at most 1,024 bytes")
	}
	p.Dir = filepath.Clean(p.Dir)
	return nil
}

// BackupName names the archive for the day in the computer's clock.
func BackupName(day time.Time) string { return "linkwy-backup-" + day.Format(time.DateOnly) + ".zip" }

// ParseBackupName accepts only a complete dated backup basename.
func ParseBackupName(name string) (time.Time, error) {
	day, err := time.Parse("linkwy-backup-2006-01-02.zip", name)
	if err != nil || BackupName(day) != name {
		return time.Time{}, errors.New("invalid backup name")
	}
	return day, nil
}
