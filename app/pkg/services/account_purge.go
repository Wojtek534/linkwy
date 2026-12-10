package services

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/apikey"
	"github.com/wojtek534/linkwy/app/ent/attachment"
	"github.com/wojtek534/linkwy/app/ent/attachmentbinary"
	"github.com/wojtek534/linkwy/app/ent/recoverycode"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/ent/userappearance"
	"github.com/wojtek534/linkwy/app/ent/userdashboard"
	"github.com/wojtek534/linkwy/app/ent/usersetting"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

// purgeAccount retains the inactive owner row until every filesystem operation and database deletion succeeds.
// A retry can repeat file cleanup. The SQLite transaction keeps search triggers and owned rows together.
func (c *Container) purgeAccount(ctx context.Context, db *ent.Client, u *ent.User) error {
	if err := c.purgeAccountFiles(u); err != nil {
		return err
	}
	if err := repository.NewArchiveRepository(db).EmptyLibrary(ctx, u.ID); err != nil {
		return err
	}
	_, err := db.AttachmentBinary.Delete().Where(attachmentbinary.HasAttachmentsWith(attachment.UserID(u.ID)), attachmentbinary.Not(attachmentbinary.HasAttachmentsWith(attachment.Or(attachment.UserIDIsNil(), attachment.UserIDNEQ(u.ID))))).Exec(ctx)
	if err != nil {
		return err
	}
	removals := []interface {
		Exec(context.Context) (int, error)
	}{
		db.Attachment.Delete().Where(attachment.UserID(u.ID)),
		db.UserAppearance.Delete().Where(userappearance.UserID(u.ID)),
		db.UserSetting.Delete().Where(usersetting.UserID(u.ID)),
		db.UserDashboard.Delete().Where(userdashboard.UserID(u.ID)),
		db.APIKey.Delete().Where(apikey.UserID(u.ID)),
		db.RecoveryCode.Delete().Where(recoverycode.UserID(u.ID)),
		db.Session.Delete().Where(session.UserID(u.ID)),
	}
	for _, remove := range removals {
		if _, err := remove.Exec(ctx); err != nil {
			return err
		}
	}
	return db.User.DeleteOneID(u.ID).Exec(ctx)
}

func (c *Container) purgeAccountFiles(u *ent.User) error {
	if err := c.Backups.purgeManaged(u); err != nil {
		return err
	}
	files, err := c.Uploads.list()
	if err != nil {
		return err
	}
	name := u.UUID.String()
	for _, file := range files {
		if file.account == name && uploadToken.MatchString(file.token) {
			if err := ignoreMissing(c.Uploads.root.Remove(file.name)); err != nil {
				return err
			}
		}
	}
	root, err := os.OpenRoot(c.DataDir)
	if err != nil {
		return err
	}
	defer root.Close()
	users, err := openRealDirectory(root, usersDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer users.Close()
	return users.RemoveAll(name)
}

// openRealDirectory accepts only a named directory that remains the one opened, never a sibling's symlink.
func openRealDirectory(root *os.Root, name string) (*os.Root, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", name)
	}
	child, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	current, err := child.Stat(".")
	if err != nil || !os.SameFile(info, current) {
		_ = child.Close()
		return nil, fmt.Errorf("directory %s changed while opening", name)
	}
	return child, nil
}

func (b *Backups) purgeManaged(u *ent.User) error {
	dir := b.c.Config.Backup.Dir
	if dir == "" {
		status, err := b.readStatus(u)
		if err != nil {
			return err
		}
		if !status.AttemptedAt.IsZero() && status.Error == "" {
			return errors.New("restore the server backup folder to purge managed archives")
		}
		return nil
	}
	if !filepath.IsAbs(dir) {
		return errors.New("the server backup folder must be absolute")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	name := u.UUID.String()
	child, err := openRealDirectory(root, name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	empty, err := clearManagedBackups(child)
	if closeErr := child.Close(); err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	if empty {
		return ignoreMissing(root.Remove(name))
	}
	return nil
}

func clearManagedBackups(child *os.Root) (bool, error) {
	files, err := backupList(child)
	if err != nil {
		return false, err
	}
	for _, file := range files {
		if err := ignoreMissing(child.Remove(file.Name)); err != nil {
			return false, err
		}
	}
	if err := removeBackupParts(child, time.Time{}); err != nil {
		return false, err
	}
	entries, err := fs.ReadDir(child.FS(), ".")
	return len(entries) == 0, err
}
