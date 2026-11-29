package services

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

const (
	staticPrefix = "/static/"
	staticTagLen = 12 // hex digits of the files' sum an address carries
)

// Static is the files the program serves as they are, and the tag their addresses carry. The tag is taken from
// the files themselves, so an address changes exactly when a file does, and a browser may keep what it has
// fetched for as long as it likes.
type Static struct {
	files fs.FS
	tag   string
}

// NewStatic reads every file once to work out the tag.
func NewStatic(files fs.FS) (*Static, error) {
	sum := sha256.New()
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		file, err := files.Open(name)
		if err != nil {
			return err
		}
		defer file.Close()
		// The name is part of the sum, so a file that is renamed moves the tag too.
		if _, err := io.WriteString(sum, name+"\x00"); err != nil {
			return err
		}
		_, err = io.Copy(sum, file)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("reading the static files: %w", err)
	}
	return &Static{files: files, tag: hex.EncodeToString(sum.Sum(nil))[:staticTagLen]}, nil
}

// Tag returns what every static file's address carries after /static/.
func (s *Static) Tag() string {
	return s.tag
}

// Path returns the address of a file, as /static/{tag}/css/app.css, and fails on a file the program does not hold.
func (s *Static) Path(name string) (string, error) {
	if _, err := s.Open(name); err != nil {
		return "", err
	}
	return staticPrefix + path.Join(s.tag, name), nil
}

// Open returns a file by its name, as css/app.css. It fails on a name that is no file of the program's: a
// folder, a name that climbs out, a file that is not there.
func (s *Static) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) || strings.HasPrefix(path.Base(name), ".") {
		return nil, fmt.Errorf("no static file named %q", name)
	}
	file, err := s.files.Open(name)
	if err != nil {
		return nil, fmt.Errorf("no static file named %q", name)
	}
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		_ = file.Close() // nothing was read from it
		return nil, fmt.Errorf("no static file named %q", name)
	}
	return file, nil
}
