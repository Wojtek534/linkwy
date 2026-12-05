package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// ErrBackupMissing covers a disabled folder or a name absent from this account's list.
var ErrBackupMissing = errors.New("backup not found")

// ErrBackupChanged requires a new preview before restoring a changed archive.
var ErrBackupChanged = errors.New("the backup changed since it was previewed")

// BackupFile describes one complete archive in the account's backup folder.
type BackupFile struct {
	Name      string
	Day       time.Time
	WrittenAt time.Time
	Size      int64
}

// BackupStatus is the last attempt, persisted separately from the synced archives.
type BackupStatus struct {
	AttemptedAt time.Time `json:"attempted_at"`
	Error       string    `json:"error,omitempty"`
}

// Backups serializes archive writes and restores, including runs made by the clock.
type Backups struct {
	c        *Container
	mu       sync.Mutex // protects legacy snapshot cleanup
	locksMu  sync.Mutex
	accounts map[int]*backupAccountLock
	export   func(context.Context, *ent.User, io.Writer) error
}

// backupAccountLock coordinates only operations on the same account's destination.
type backupAccountLock struct {
	ready chan struct{}
	users int
}

func (b *Backups) lockAccount(ctx context.Context, userID int) (func(), error) {
	b.locksMu.Lock()
	if b.accounts == nil {
		b.accounts = make(map[int]*backupAccountLock)
	}
	lock := b.accounts[userID]
	if lock == nil {
		lock = &backupAccountLock{ready: make(chan struct{}, 1)}
		b.accounts[userID] = lock
	}
	lock.users++
	b.locksMu.Unlock()
	drop := func() {
		b.locksMu.Lock()
		lock.users--
		if lock.users == 0 {
			delete(b.accounts, userID)
		}
		b.locksMu.Unlock()
	}
	select {
	case lock.ready <- struct{}{}:
		return func() { <-lock.ready; drop() }, nil
	case <-ctx.Done():
		drop()
		return nil, ctx.Err()
	}
}

// NewBackups builds the backup service on the container's archive reader and writer.
func NewBackups(c *Container) *Backups { return &Backups{c: c, export: c.Archives.Export} }

// CheckFolder verifies an existing writable folder outside the live data folder, resolving symlinks.
func (b *Backups) CheckFolder(dir string) error {
	params := domain.BackupFolderParams{Dir: dir}
	if err := params.Clean(); err != nil {
		return err
	}
	if params.Dir == "" {
		return nil
	}
	resolved, err := filepath.EvalSymlinks(params.Dir)
	if err != nil {
		return fmt.Errorf("finding the backup folder: %w", err)
	}
	data, err := filepath.EvalSymlinks(b.c.DataDir)
	if err != nil {
		return fmt.Errorf("finding the data folder: %w", err)
	}
	relative, err := filepath.Rel(data, resolved)
	if err != nil {
		return fmt.Errorf("comparing the backup folder: %w", err)
	}
	if relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))) {
		return errors.New("the backup folder must be outside Linkwy's data folder")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return fmt.Errorf("checking the backup folder: %w", err)
	}
	if !info.IsDir() || info.Mode().Perm()&0222 == 0 {
		return errors.New("the backup folder must be a writable folder")
	}
	probe, err := os.CreateTemp(resolved, ".linkwy-write-check-*")
	if err != nil {
		return fmt.Errorf("writing to the backup folder: %w", err)
	}
	name := probe.Name()
	_, writeErr := probe.WriteString("Linkwy backup folder check\n")
	return errors.Join(writeErr, probe.Close(), os.Remove(name))
}

// folder opens only the account's directory. Server paths come exclusively from configuration.
func (b *Backups) folder(ctx context.Context, owner *ent.User) (*os.Root, error) {
	if b.c.Config.Edition == domain.EditionDesktop {
		if b.c.LocalUser == nil || owner.ID != b.c.LocalUser.ID {
			return nil, ErrBackupMissing
		}
		setting, err := b.c.Repository.UserSettingRepository.GetUserSetting(ctx, owner.ID)
		if err != nil {
			return nil, err
		}
		if setting.BackupDir == "" {
			return nil, ErrBackupMissing
		}
		if err := b.CheckFolder(setting.BackupDir); err != nil {
			return nil, err
		}
		return os.OpenRoot(setting.BackupDir)
	}
	dir := b.c.Config.Backup.Dir
	if dir == "" {
		return nil, ErrBackupMissing
	}
	if !filepath.IsAbs(dir) {
		return nil, errors.New("the server backup folder must be absolute")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("opening the server backup folder: %w", err)
	}
	defer root.Close()
	name := owner.UUID.String()
	if err := root.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("the account backup folder is not a directory")
	}
	opened, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	current, err := opened.Stat(".")
	if err != nil || !os.SameFile(info, current) {
		_ = opened.Close() // the changed directory is refused regardless of close errors
		return nil, errors.New("the account backup folder changed while opening it")
	}
	return opened, nil
}

func backupList(root *os.Root) ([]BackupFile, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("listing backups: %w", err)
	}
	files := make([]BackupFile, 0)
	for _, entry := range entries {
		day, err := domain.ParseBackupName(entry.Name())
		if err != nil || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			files = append(files, BackupFile{Name: entry.Name(), Day: day, WrittenAt: info.ModTime(), Size: info.Size()})
		}
	}
	slices.SortFunc(files, func(a, z BackupFile) int { return strings.Compare(z.Name, a.Name) })
	return files, nil
}

func (b *Backups) owner(ctx context.Context, userID int) (*ent.User, error) {
	owner, err := b.c.ORM.User.Query().Where(user.ID(userID), user.IsActive(true)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrBackupMissing
	}
	if err != nil {
		return nil, fmt.Errorf("reading the backup account: %w", err)
	}
	return owner, nil
}

// List returns only complete, regular dated archives, newest day first.
func (b *Backups) List(ctx context.Context, userID int) ([]BackupFile, error) {
	unlock, err := b.lockAccount(ctx, userID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	owner, err := b.owner(ctx, userID)
	if err != nil {
		return nil, err
	}
	root, err := b.folder(ctx, owner)
	if errors.Is(err, ErrBackupMissing) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return backupList(root)
}

// Run makes up the current backup day after 03:00, without inventing archives for days offline.
func (b *Backups) Run(ctx context.Context, now time.Time) error {
	if err := b.SweepPreviews(now); err != nil {
		logx.Warn("backup preview cleanup will be retried", "error", err)
	}
	owners, err := b.c.ORM.User.Query().Where(user.IsActive(true)).All(ctx)
	if err != nil {
		return fmt.Errorf("reading backup accounts: %w", err)
	}
	var failed error
	for _, owner := range owners {
		if err := ctx.Err(); err != nil {
			return errors.Join(failed, err)
		}
		failed = errors.Join(failed, b.runAccount(ctx, owner, now))
	}
	return failed
}

func (b *Backups) runAccount(ctx context.Context, owner *ent.User, now time.Time) error {
	unlock, err := b.lockAccount(ctx, owner.ID)
	if err != nil {
		return err
	}
	defer unlock()
	root, err := b.folder(ctx, owner)
	if errors.Is(err, ErrBackupMissing) {
		return nil
	}
	if err != nil {
		return b.record(owner, now, err)
	}
	defer root.Close()
	if err := sweepBackupParts(root, now); err != nil {
		return b.record(owner, now, err)
	}
	files, err := backupList(root)
	if err != nil {
		return b.record(owner, now, err)
	}
	due := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, now.Location())
	if now.Before(due) {
		return nil
	}
	// A manual backup made after the daily boundary also satisfies the scheduled run.
	for _, file := range files {
		if file.Name == domain.BackupName(now) && !file.WrittenAt.Before(due) {
			return nil
		}
	}
	return b.record(owner, now, b.write(ctx, owner, root, now))
}

// BackUpNow writes today's archive, atomically replacing an earlier backup of the same day.
func (b *Backups) BackUpNow(ctx context.Context, userID int) error {
	unlock, err := b.lockAccount(ctx, userID)
	if err != nil {
		return err
	}
	defer unlock()
	now := time.Now()
	owner, err := b.owner(ctx, userID)
	if err != nil {
		return err
	}
	root, err := b.folder(ctx, owner)
	if err != nil {
		return b.record(owner, now, err)
	}
	defer root.Close()
	return b.record(owner, now, b.write(ctx, owner, root, now))
}

func (b *Backups) write(ctx context.Context, owner *ent.User, root *os.Root, now time.Time) (err error) {
	if err := sweepBackupParts(root, now); err != nil {
		return err
	}
	name := domain.BackupName(now)
	part := "." + name + "." + uuid.NewString() + ".part"
	file, err := root.OpenFile(part, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("creating the temporary backup: %w", err)
	}
	defer func() {
		_ = file.Close() // a successful close is checked before rename; failure paths discard the file
		if err != nil {
			_ = root.Remove(part) /* a failed archive is never retained */
		}
	}()
	if err = b.export(ctx, owner, file); err != nil {
		return err
	}
	if err = root.Chtimes(part, now, now); err != nil {
		return fmt.Errorf("dating the backup: %w", err)
	}
	if err = file.Sync(); err != nil {
		return fmt.Errorf("syncing the backup: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("checking the completed backup size: %w", err)
	}
	if _, err = b.c.Archives.Read(file, info.Size()); err != nil {
		return fmt.Errorf("checking the completed backup: %w", err)
	}
	if err = file.Close(); err != nil {
		return fmt.Errorf("closing the backup: %w", err)
	}
	if err = root.Rename(part, name); err != nil {
		return fmt.Errorf("completing the backup: %w", err)
	}
	files, err := backupList(root)
	if err != nil {
		return err
	}
	for _, old := range files[min(len(files), domain.BackupsKept):] {
		if err := root.Remove(old.Name); err != nil {
			return fmt.Errorf("removing an old backup: %w", err)
		}
	}
	return nil
}

func sweepBackupParts(root *os.Root, now time.Time) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".part") {
			continue
		}
		base := strings.TrimSuffix(strings.TrimPrefix(name, "."), ".part")
		if before, suffix, found := strings.Cut(base, ".zip."); found {
			id, err := uuid.Parse(suffix)
			if err != nil || id.String() != suffix || id.Version() != 4 || id.Variant() != uuid.RFC4122 {
				continue
			}
			base = before + ".zip"
		}
		if _, err := domain.ParseBackupName(base); err != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() && now.Sub(info.ModTime()) > 24*time.Hour {
			if err := root.Remove(name); err != nil {
				return fmt.Errorf("removing an unfinished backup: %w", err)
			}
		}
	}
	return nil
}

// Open returns a regular file present in this account's list. Callers close it after download.
func (b *Backups) Open(ctx context.Context, userID int, name string) (*os.File, error) {
	unlock, err := b.lockAccount(ctx, userID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	return b.open(ctx, userID, name)
}

func (b *Backups) open(ctx context.Context, userID int, name string) (*os.File, error) {
	if _, err := domain.ParseBackupName(name); err != nil {
		return nil, ErrBackupMissing
	}
	owner, err := b.owner(ctx, userID)
	if err != nil {
		return nil, err
	}
	root, err := b.folder(ctx, owner)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files, err := backupList(root)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(files, func(file BackupFile) bool { return file.Name == name }) {
		return nil, ErrBackupMissing
	}
	before, err := root.Lstat(name)
	if err != nil || !before.Mode().IsRegular() {
		return nil, ErrBackupMissing
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, ErrBackupMissing
	}
	after, err := file.Stat()
	if err != nil || !os.SameFile(before, after) {
		_ = file.Close() // this file is refused regardless of close errors
		return nil, ErrBackupMissing
	}
	return file, nil
}

// Read validates the complete archive from this account's list.
func (b *Backups) Read(ctx context.Context, userID int, name string) (*domain.Archive, error) {
	archive, _, err := b.Preview(ctx, userID, name)
	return archive, err
}

// Preview returns the checked archive and a content fingerprint for its confirmation form.
func (b *Backups) Preview(ctx context.Context, userID int, name string) (*domain.Archive, string, error) {
	unlock, err := b.lockAccount(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	defer unlock()
	return b.readVersion(ctx, userID, name)
}

func (b *Backups) readVersion(ctx context.Context, userID int, name string) (*domain.Archive, string, error) {
	file, err := b.open(ctx, userID, name)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()
	// Snapshot outside the sync folder: the fingerprint and parser consume the same bytes even if
	// a sync client rewrites the original file in place while the confirmation is being handled.
	snapshot, err := newBackupSnapshot(b.c.DataDir)
	if err != nil {
		return nil, "", fmt.Errorf("creating a backup snapshot: %w", err)
	}
	defer snapshot.Close()
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(snapshot, digest), io.LimitReader(file, b.c.Archives.limits.Packed+1))
	if err != nil {
		return nil, "", fmt.Errorf("reading the backup snapshot: %w", err)
	}
	archive, err := b.c.Archives.Read(snapshot, size)
	if err != nil {
		return nil, "", err
	}
	return archive, hex.EncodeToString(digest.Sum(nil)), nil
}

// Restore requires the previewed content version before copying aside or replacing the library.
func (b *Backups) Restore(ctx context.Context, userID int, name, version string) (ArchiveResult, error) {
	unlock, err := b.lockAccount(ctx, userID)
	if err != nil {
		return ArchiveResult{}, err
	}
	defer unlock()
	archive, current, err := b.readVersion(ctx, userID, name)
	if err != nil {
		return ArchiveResult{}, err
	}
	if version == "" || version != current {
		return ArchiveResult{}, ErrBackupChanged
	}
	owner, err := b.owner(ctx, userID)
	if err != nil {
		return ArchiveResult{}, err
	}
	if b.c.Config.Edition == domain.EditionDesktop {
		aside := filepath.Join(b.c.DataDir, "linkwy.db.bak-"+time.Now().Format("2006-01-02-150405"))
		if err := b.c.Database.Copy(ctx, aside); err != nil {
			return ArchiveResult{}, err
		}
	}
	return b.c.Archives.Import(ctx, owner, archive, true)
}

func (b *Backups) statusPath(owner *ent.User) string {
	if b.c.Config.Edition == domain.EditionDesktop {
		return filepath.Join(b.c.DataDir, "backup-status.json")
	}
	return filepath.Join(b.c.DataDir, "users", owner.UUID.String(), "backup-status.json")
}

func (b *Backups) record(owner *ent.User, now time.Time, attempt error) error {
	status := BackupStatus{AttemptedAt: now}
	if attempt != nil {
		status.Error = attempt.Error()
	}
	content, err := json.Marshal(status)
	if err != nil {
		return errors.Join(attempt, err)
	}
	path := b.statusPath(owner)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return errors.Join(attempt, err)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".backup-status-*")
	if err != nil {
		return errors.Join(attempt, err)
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(content)
	err = errors.Join(writeErr, file.Close())
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	return errors.Join(attempt, err)
}

// Status reads the persisted last attempt; a new account has no attempt yet.
func (b *Backups) Status(ctx context.Context, userID int) (BackupStatus, error) {
	unlock, err := b.lockAccount(ctx, userID)
	if err != nil {
		return BackupStatus{}, err
	}
	defer unlock()
	owner, err := b.owner(ctx, userID)
	if err != nil {
		return BackupStatus{}, err
	}
	// The status file lives in the program's private data, never in the configured sync folder.
	file, err := os.Open(b.statusPath(owner))
	if errors.Is(err, os.ErrNotExist) {
		return BackupStatus{}, nil
	}
	if err != nil {
		return BackupStatus{}, err
	}
	defer file.Close()
	var status BackupStatus
	if err := json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&status); err != nil {
		return BackupStatus{}, fmt.Errorf("reading backup status: %w", err)
	}
	return status, nil
}
