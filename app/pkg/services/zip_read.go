package services

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"
)

// ErrZip is what every refusal of ReadZip wraps.
var ErrZip = errors.New("the archive is refused")

// ZipLimits bounds what ReadZip takes from one archive.
type ZipLimits struct {
	// Packed is the most bytes the archive itself may hold.
	Packed int64
	// Entries is the most entries it may list, folders among them.
	Entries int
	// Unpacked is the most bytes its files may hold together once unpacked.
	Unpacked int64
	// Ratio is the most its files may grow against the archive's own size: a bomb's sign.
	Ratio int64
}

const (
	installEntries = 200
	installRatio   = 100
)

// InstallLimits returns the limits of a theme or an icon pack installed from a .zip: size bytes packed and
// as many unpacked — the settings' cap for such an archive, 5 MB unless a server sets another — 200
// entries, 100 to 1.
func InstallLimits(size int64) ZipLimits {
	return ZipLimits{Packed: size, Entries: installEntries, Unpacked: size, Ratio: installRatio}
}

// ZipEntry is one file of an archive: its name, with no folder, and what it holds.
type ZipEntry struct {
	Name string
	Data []byte
}

// ReadZip returns the files of an uploaded archive, held in memory, in the order of their names; it writes
// nothing. The files stand at the archive's top, or all in one folder there, whose name is left out. It
// refuses an archive past a limit — counted as it reads, never by the sizes the archive declares alone —
// a name that is no plain file name, a folder inside a folder, a link, a device, and two files of one name.
func ReadZip(reader io.ReaderAt, size int64, limits ZipLimits) ([]ZipEntry, error) {
	if size <= 0 || size > limits.Packed {
		return nil, fmt.Errorf("%w: it holds %d bytes, and the most is %d", ErrZip, size, limits.Packed)
	}
	archive, err := zip.NewReader(reader, size)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) { // every name is checked below, by stricter rules
		return nil, fmt.Errorf("%w: it cannot be read as a .zip: %w", ErrZip, err)
	}
	if len(archive.File) > limits.Entries {
		return nil, fmt.Errorf("%w: it lists %d entries, and the most is %d", ErrZip, len(archive.File), limits.Entries)
	}
	files, err := zipFiles(archive)
	if err != nil {
		return nil, err
	}
	budget := min(limits.Unpacked, size*limits.Ratio)
	entries := make([]ZipEntry, 0, len(files))
	seen := make(map[string]bool, len(files))
	for _, file := range files {
		folded := strings.ToLower(file.name)
		if seen[folded] {
			return nil, fmt.Errorf("%w: it holds two files named %q", ErrZip, file.name)
		}
		seen[folded] = true
		content, err := readZipFile(file.file, budget)
		if err != nil {
			return nil, err
		}
		budget -= int64(len(content))
		entries = append(entries, ZipEntry{Name: file.name, Data: content})
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%w: it holds no file", ErrZip)
	}
	slices.SortFunc(entries, func(a, b ZipEntry) int { return strings.Compare(a.Name, b.Name) })
	return entries, nil
}

// zipFile is one file of an archive under the name it is kept by.
type zipFile struct {
	name string
	file *zip.File
}

// zipFiles returns the archive's files, each under its name without the one folder all of them may stand
// in, and fails on an entry that is no plain file at a plain name.
func zipFiles(archive *zip.Reader) ([]zipFile, error) {
	var (
		files  []zipFile
		folder string
		flat   bool
	)
	for _, file := range archive.File {
		name := file.Name
		if !utf8.ValidString(name) || strings.ContainsAny(name, "\\\x00") || strings.HasPrefix(name, "/") {
			return nil, fmt.Errorf("%w: the name %q is no plain path", ErrZip, name)
		}
		mode := file.Mode()
		if mode.IsDir() || strings.HasSuffix(name, "/") {
			if err := checkZipFolder(strings.TrimSuffix(name, "/")); err != nil {
				return nil, err
			}
			continue
		}
		if mode&fs.ModeType != 0 {
			return nil, fmt.Errorf("%w: %q is a link or a device, not a file", ErrZip, name)
		}
		parts := strings.Split(name, "/")
		if len(parts) > 2 {
			return nil, fmt.Errorf("%w: %q stands in a folder inside a folder", ErrZip, name)
		}
		for _, part := range parts {
			if err := CheckAppearanceName(part); err != nil {
				return nil, fmt.Errorf("%w: %q: %w", ErrZip, name, err)
			}
		}
		if len(parts) == 1 {
			flat = true
		} else if folder == "" {
			folder = parts[0]
		} else if folder != parts[0] {
			return nil, fmt.Errorf("%w: its files stand in more than one folder", ErrZip)
		}
		files = append(files, zipFile{name: parts[len(parts)-1], file: file})
	}
	if flat && folder != "" {
		return nil, fmt.Errorf("%w: some of its files stand in a folder and some beside it", ErrZip)
	}
	return files, nil
}

// checkZipFolder reports why a folder's own entry may not stand in the archive: it is one folder at the
// top, by a plain name.
func checkZipFolder(name string) error {
	if strings.Contains(name, "/") {
		return fmt.Errorf("%w: %q is a folder inside a folder", ErrZip, name)
	}
	if err := CheckAppearanceName(name); err != nil {
		return fmt.Errorf("%w: the folder %q: %w", ErrZip, name, err)
	}
	return nil
}

// readZipFile unpacks one file, and fails once it holds more than the budget — whatever size it declared.
func readZipFile(file *zip.File, budget int64) ([]byte, error) {
	if file.UncompressedSize64 > uint64(max(budget, 0)) {
		return nil, fmt.Errorf("%w: unpacked it holds more than is allowed", ErrZip)
	}
	opened, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %q cannot be unpacked: %w", ErrZip, file.Name, err)
	}
	defer opened.Close()
	content, err := io.ReadAll(io.LimitReader(opened, budget+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %q cannot be unpacked: %w", ErrZip, file.Name, err)
	}
	if int64(len(content)) > budget {
		return nil, fmt.Errorf("%w: unpacked it holds more than is allowed", ErrZip)
	}
	return content, nil
}
