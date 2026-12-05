package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// uploadsDir is the folder of the data folder the waiting uploads stand in. Nothing serves it.
	uploadsDir = "uploads"
	// UploadKeepTime is how long an upload waits for its import: a file older than this is removed.
	UploadKeepTime = time.Hour
	// uploadsWaiting is the most uploads one account has waiting; one more removes its oldest, so no
	// account fills the disk by sending files it never imports.
	uploadsWaiting   = 4
	uploadTokenBytes = 16 // 128 random bits

	// An upload stands as {account}.{token}.{ending}: while it is written, with .part after it; once it is
	// taken, as {account}.{token}.taken. The two words are no file's ending.
	uploadPart    = "part"
	uploadTaken   = "taken"
	uploadUnknown = "bin"
)

var (
	// ErrUploadNotFound reports a token that names no waiting upload of the account: none was kept under
	// it, it is another account's, or its hour is over.
	ErrUploadNotFound = errors.New("the upload is not found")
	// ErrUploadTaken reports an upload that was taken already: what it was kept for has been done.
	ErrUploadTaken = errors.New("the upload was taken already")
	// ErrUploadTooLarge reports a file that holds more than its limit.
	ErrUploadTooLarge = errors.New("the file is larger than the most that is taken")
	// ErrUploadMissing reports a form that carries no file, or an empty one.
	ErrUploadMissing = errors.New("no file was sent")

	uploadToken  = regexp.MustCompile(`^[0-9a-f]{32}$`)
	uploadEnding = regexp.MustCompile(`^[a-z0-9]{1,8}$`)
)

// Upload names a file the store keeps.
type Upload struct {
	// Token is the name the store gave it, 128 random bits: what an address carries.
	Token string
	// Ending is the ending of the name its sender gave it, in lower case and without the dot — csv, html,
	// json, zip — or bin for a name that has no plain one. It is a hint: what the file is, its bytes say.
	Ending string
	// Size is how many bytes it holds.
	Size int64
}

// UploadFile is a kept file opened to be read. Close it when it is read.
type UploadFile struct {
	*os.File
	Upload

	store *Uploads
	taken string // the file's name in the store where it was taken, and so ends with its reading
}

// Close closes the file. One that was taken is emptied too: its name stays for the rest of its hour, so
// that a second request for it learns it was taken and not that it never was.
func (f *UploadFile) Close() error {
	err := f.File.Close()
	if f.taken == "" {
		return err
	}
	emptied, openErr := f.store.root.OpenFile(f.taken, os.O_WRONLY|os.O_TRUNC, uploadMode)
	if openErr != nil {
		return errors.Join(err, fmt.Errorf("emptying the taken upload: %w", openErr))
	}
	return errors.Join(err, emptied.Close())
}

const (
	uploadsDirMode = 0o700
	uploadMode     = 0o600
)

// Uploads keeps a file a user sent between the page that shows what it holds and the request that acts on
// it: an import's file between its preview and the import. A file stands in one folder of the data folder
// under a name the store makes — the account's UUID and 128 random bits — and never under its sender's;
// it is found for its own account alone, taken once, and removed after an hour. The store reads and
// checks nothing of what a file holds: its reader does.
type Uploads struct {
	root *os.Root
}

// NewUploads opens the store in the data folder, making its folder for the program's user alone, and
// removes what an earlier run left there for more than an hour.
func NewUploads(dataDir string) (*Uploads, error) {
	dir := filepath.Join(dataDir, uploadsDir)
	if err := os.MkdirAll(dir, uploadsDirMode); err != nil {
		return nil, fmt.Errorf("making the uploads folder: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("opening the uploads folder: %w", err)
	}
	s := &Uploads{root: root}
	if err := s.Sweep(time.Now()); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return s, nil
}

// Close closes the store's folder.
func (s *Uploads) Close() error {
	return s.root.Close()
}

// KeepFile keeps the file a request's form carries in the field named, for the account. The form is read
// part by part, so the file goes from the connection into the store and nowhere else — not into memory and
// not into the system's temporary folder, which a server's image keeps read-only. A form that was parsed
// before — the forgery check reads a form's token where the browser sends no word on the request's origin —
// gives the file as it was parsed. It fails with ErrUploadMissing on a request that is no such form or
// carries no file, and with ErrUploadTooLarge on a file past limit; nothing is left behind then.
func (s *Uploads) KeepFile(request *http.Request, user uuid.UUID, field string, limit int64) (Upload, error) {
	if form := request.MultipartForm; form != nil {
		headers := form.File[field]
		if len(headers) == 0 {
			return Upload{}, ErrUploadMissing
		}
		file, err := headers[0].Open()
		if err != nil {
			return Upload{}, fmt.Errorf("opening the form's file: %w", err)
		}
		defer file.Close()
		return s.Keep(request.Context(), user, headers[0].Filename, file, limit)
	}
	parts, err := request.MultipartReader()
	if err != nil {
		return Upload{}, fmt.Errorf("%w: %w", ErrUploadMissing, err)
	}
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			return Upload{}, ErrUploadMissing
		}
		if err != nil {
			return Upload{}, fmt.Errorf("reading the form: %w", err)
		}
		if part.FormName() == field && part.FileName() != "" {
			return s.Keep(request.Context(), user, part.FileName(), part, limit)
		}
	}
}

// Keep writes content into the store for the account and returns the name it is kept by. Of name, the
// sender's own for the file, the ending alone is kept. It fails with ErrUploadTooLarge on content of more
// than limit bytes and with ErrUploadMissing on none, and leaves nothing behind when it fails. An account
// that has four uploads waiting loses its oldest.
func (s *Uploads) Keep(ctx context.Context, user uuid.UUID, name string, content io.Reader, limit int64) (kept Upload, err error) {
	random := make([]byte, uploadTokenBytes)
	if _, err := rand.Read(random); err != nil {
		return Upload{}, fmt.Errorf("making an upload's name: %w", err)
	}
	kept = Upload{Token: hex.EncodeToString(random), Ending: endingOf(name)}
	if err := s.makeRoom(user); err != nil {
		return Upload{}, err
	}
	final := uploadName(user, kept.Token, kept.Ending)
	writing := final + "." + uploadPart
	file, err := s.root.OpenFile(writing, os.O_WRONLY|os.O_CREATE|os.O_EXCL, uploadMode)
	if err != nil {
		return Upload{}, fmt.Errorf("keeping an upload: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ignoreMissing(s.root.Remove(writing)))
			kept = Upload{}
		}
	}()
	kept.Size, err = io.Copy(file, io.LimitReader(contextReader{ctx: ctx, reader: content}, limit+1))
	if closeErr := file.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	switch {
	case err != nil:
		return kept, fmt.Errorf("keeping an upload: %w", err)
	case kept.Size > limit:
		return kept, fmt.Errorf("%w: %d bytes", ErrUploadTooLarge, limit)
	case kept.Size == 0:
		return kept, ErrUploadMissing
	}
	if err = s.root.Rename(writing, final); err != nil {
		return kept, fmt.Errorf("keeping an upload: %w", err)
	}
	return kept, nil
}

// Open opens a waiting upload of the account to be read, and leaves it waiting. It fails with
// ErrUploadNotFound on a token that names none of the account's, and with ErrUploadTaken on one taken.
func (s *Uploads) Open(user uuid.UUID, token string) (*UploadFile, error) {
	waiting, err := s.find(user, token)
	if err != nil {
		return nil, err
	}
	return s.open(waiting.name, Upload{Token: token, Ending: waiting.ending}, "")
}

// Take opens a waiting upload of the account to be read, once: the file is renamed first, so of two
// requests that take one upload at the same moment one gets it and the other ErrUploadTaken, as every
// later request does for the rest of the upload's hour. It fails with ErrUploadNotFound on a token that
// names none of the account's.
func (s *Uploads) Take(user uuid.UUID, token string) (*UploadFile, error) {
	waiting, err := s.find(user, token)
	if err != nil {
		return nil, err
	}
	taken := uploadName(user, token, uploadTaken)
	if err := s.root.Rename(waiting.name, taken); err != nil {
		if errors.Is(err, fs.ErrNotExist) { // another request renamed it between the look and the rename
			return nil, ErrUploadTaken
		}
		return nil, fmt.Errorf("taking an upload: %w", err)
	}
	return s.open(taken, Upload{Token: token, Ending: waiting.ending}, taken)
}

// Remove removes a waiting upload of the account, as a cancelled import does. One that is not there — its
// hour is over, or it was removed before — is no error; one that was taken stays as it is.
func (s *Uploads) Remove(user uuid.UUID, token string) error {
	waiting, err := s.find(user, token)
	if errors.Is(err, ErrUploadNotFound) || errors.Is(err, ErrUploadTaken) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := ignoreMissing(s.root.Remove(waiting.name)); err != nil {
		return fmt.Errorf("removing an upload: %w", err)
	}
	return nil
}

// Sweep removes every file of the store that is an hour old at the time given: an upload nobody imported,
// one half written when the program stopped, the name of one that was taken.
func (s *Uploads) Sweep(now time.Time) error {
	files, err := s.list()
	if err != nil {
		return err
	}
	var failed error
	for _, file := range files {
		if now.Sub(file.changed) < UploadKeepTime {
			continue
		}
		if err := ignoreMissing(s.root.Remove(file.name)); err != nil {
			failed = errors.Join(failed, fmt.Errorf("removing an old upload: %w", err))
		}
	}
	return failed
}

// keptFile is one file of the store's folder.
type keptFile struct {
	name    string
	account string
	token   string
	ending  string // the ending, or uploadTaken for the name of an upload that was taken
	writing bool
	changed time.Time
}

// list returns the files of the store's folder that carry a name of the store's making.
func (s *Uploads) list() ([]keptFile, error) {
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("reading the uploads folder: %w", err)
	}
	files := make([]keptFile, 0, len(entries))
	for _, entry := range entries {
		parts := strings.Split(entry.Name(), ".")
		writing := len(parts) == 4 && parts[3] == uploadPart
		if len(parts) != 3 && !writing {
			continue
		}
		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) { // removed since the folder was read
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading the uploads folder: %w", err)
		}
		files = append(files, keptFile{name: entry.Name(), account: parts[0], token: parts[1], ending: parts[2], writing: writing, changed: info.ModTime()})
	}
	return files, nil
}

// find returns the account's waiting upload of that token. The token is checked first, so that no word of
// a request is looked for among the files.
func (s *Uploads) find(user uuid.UUID, token string) (keptFile, error) {
	if !uploadToken.MatchString(token) {
		return keptFile{}, ErrUploadNotFound
	}
	files, err := s.list()
	if err != nil {
		return keptFile{}, err
	}
	for _, file := range files {
		if file.account == user.String() && file.token == token && !file.writing && file.ending != uploadTaken {
			return file, nil
		}
	}
	// The folder's list is no one moment's: an upload renamed while it was read can stand in it under
	// neither name. The taken name is asked for by itself, which a rename answers at once.
	if _, err := s.root.Stat(uploadName(user, token, uploadTaken)); err == nil {
		return keptFile{}, ErrUploadTaken
	} else if !errors.Is(err, fs.ErrNotExist) {
		return keptFile{}, fmt.Errorf("looking for an upload: %w", err)
	}
	return keptFile{}, ErrUploadNotFound
}

// makeRoom removes the account's oldest waiting uploads until one more makes no more than it may have.
func (s *Uploads) makeRoom(user uuid.UUID) error {
	files, err := s.list()
	if err != nil {
		return err
	}
	var waiting []keptFile
	for _, file := range files {
		if file.account == user.String() && !file.writing && file.ending != uploadTaken {
			waiting = append(waiting, file)
		}
	}
	slices.SortFunc(waiting, func(a, b keptFile) int { return a.changed.Compare(b.changed) })
	for len(waiting) >= uploadsWaiting {
		if err := ignoreMissing(s.root.Remove(waiting[0].name)); err != nil {
			return fmt.Errorf("removing the account's oldest upload: %w", err)
		}
		waiting = waiting[1:]
	}
	return nil
}

// open opens a file of the store under what names it.
func (s *Uploads) open(name string, upload Upload, taken string) (*UploadFile, error) {
	file, err := s.root.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrUploadNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("opening an upload: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("opening an upload: %w", err), file.Close())
	}
	upload.Size = info.Size()
	return &UploadFile{File: file, Upload: upload, store: s, taken: taken}, nil
}

// uploadName returns the name a file stands under in the store.
func uploadName(user uuid.UUID, token, ending string) string {
	return user.String() + "." + token + "." + ending
}

// endingOf returns the ending of a sender's file name where it is a plain one, in lower case, and
// otherwise the ending of a file of no known kind. Nothing else of the name is ever used.
func endingOf(name string) string {
	ending := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if !uploadEnding.MatchString(ending) || ending == uploadPart || ending == uploadTaken {
		return uploadUnknown
	}
	return ending
}

// ignoreMissing returns err unless it says the file was not there.
func ignoreMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// contextReader reads from its reader until its context is done.
type contextReader struct {
	ctx    context.Context //nolint:containedctx // it lives for one copy, which has no other way to be stopped
	reader io.Reader
}

// Read reads on, or fails with the context's error once it is done.
func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
