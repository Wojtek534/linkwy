package logx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	dailyPrefix   = "linkwy-"
	dailySuffix   = ".log"
	dailyLayout   = "2006-01-02"
	dailyKept     = 7 // days of log the desktop keeps
	dailyDirMode  = 0o700
	dailyFileMode = 0o600
)

// DailyFile is the desktop's log: one file a day in a folder of the data folder, the last seven kept. It is safe
// for several writers at once.
type DailyFile struct {
	dir  string
	now  func() time.Time
	lock sync.Mutex
	day  string
	file *os.File
}

// NewDailyFile returns a log that writes into dir, which is made where it is missing.
func NewDailyFile(dir string) (*DailyFile, error) {
	if err := os.MkdirAll(dir, dailyDirMode); err != nil {
		return nil, fmt.Errorf("making the log folder %s: %w", dir, err)
	}
	return &DailyFile{dir: dir, now: time.Now}, nil
}

// Write appends a line to the present day's file, opening it — and removing the files past their seven days —
// when the day has changed.
func (d *DailyFile) Write(line []byte) (int, error) {
	d.lock.Lock()
	defer d.lock.Unlock()
	if day := d.now().Format(dailyLayout); day != d.day || d.file == nil {
		if err := d.open(day); err != nil {
			return 0, err
		}
	}
	return d.file.Write(line)
}

// Close closes the present day's file.
func (d *DailyFile) Close() error {
	d.lock.Lock()
	defer d.lock.Unlock()
	if d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.file = nil
	return err
}

// open closes the file of the day before, opens the given day's and prunes the folder.
func (d *DailyFile) open(day string) (err error) {
	root, err := os.OpenRoot(d.dir)
	if err != nil {
		return fmt.Errorf("opening the log folder %s: %w", d.dir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.OpenFile(dailyPrefix+day+dailySuffix, os.O_CREATE|os.O_APPEND|os.O_WRONLY, dailyFileMode)
	if err != nil {
		return fmt.Errorf("opening the log of %s: %w", day, err)
	}
	if d.file != nil {
		_ = d.file.Close() // yesterday's file is already written
	}
	d.file, d.day = file, day
	return d.prune(root)
}

// prune removes every log file but the newest seven.
func (d *DailyFile) prune(root *os.Root) error {
	names, err := filepath.Glob(filepath.Join(d.dir, dailyPrefix+"*"+dailySuffix))
	if err != nil {
		return fmt.Errorf("listing the logs in %s: %w", d.dir, err)
	}
	slices.Sort(names) // a day's name sorts as its date does
	for _, path := range names[:max(0, len(names)-dailyKept)] {
		name := filepath.Base(path)
		if !strings.HasPrefix(name, dailyPrefix) {
			continue
		}
		if err := root.Remove(name); err != nil {
			return fmt.Errorf("removing the old log %s: %w", name, err)
		}
	}
	return nil
}
