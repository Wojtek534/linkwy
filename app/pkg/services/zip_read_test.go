package services

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// installLimits are the limits of an install at the settings' own cap, 5 MB.
var installLimits = InstallLimits(5 << 20)

// zipped is one entry of an archive a test builds.
type zipped struct {
	name    string
	content string
	mode    fs.FileMode
	stored  bool
}

// newZip returns an archive of the entries, in their order.
func newZip(t *testing.T, entries ...zipped) *bytes.Reader {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		if entry.stored {
			header.Method = zip.Store
		}
		if entry.mode != 0 {
			header.SetMode(entry.mode)
		}
		file, err := writer.CreateHeader(header)
		require.NoError(t, err)
		_, err = file.Write([]byte(entry.content))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return bytes.NewReader(archive.Bytes())
}

func TestReadZip_ReturnsTheFilesOfATheme(t *testing.T) {
	tests := []struct {
		name    string
		entries []zipped
	}{
		{name: "files at the top", entries: []zipped{{name: "theme.css", content: "css"}, {name: "manifest.json", content: "{}"}}},
		{name: "files in one folder", entries: []zipped{{name: "Night/theme.css", content: "css"}, {name: "Night/manifest.json", content: "{}"}}},
		{name: "a folder with its own entry", entries: []zipped{{name: "Night/", mode: fs.ModeDir | 0o755}, {name: "Night/theme.css", content: "css"}, {name: "Night/manifest.json", content: "{}"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			archive := newZip(t, tt.entries...)
			entries, err := ReadZip(archive, archive.Size(), installLimits)
			require.NoError(t, err)
			require.Len(t, entries, 2)
			assert.Equal(t, ZipEntry{Name: "manifest.json", Data: []byte("{}")}, entries[0], "by name, the folder left out")
			assert.Equal(t, ZipEntry{Name: "theme.css", Data: []byte("css")}, entries[1])
		})
	}
}

func TestReadZip_RefusesWhatItMustNotUnpack(t *testing.T) {
	many := make([]zipped, 0, installLimits.Entries+1)
	for i := range installLimits.Entries + 1 {
		many = append(many, zipped{name: "icon-" + strings.Repeat("i", i%7) + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".svg", content: "x"})
	}
	small := ZipLimits{Packed: 1 << 20, Entries: 10, Unpacked: 1000, Ratio: 100}
	tests := []struct {
		name    string
		entries []zipped
		limits  ZipLimits
	}{
		{name: "a path that climbs out", entries: []zipped{{name: "../../linkwy.key", content: "x"}}, limits: installLimits},
		{name: "a climb inside a folder", entries: []zipped{{name: "Night/../theme.css", content: "x"}}, limits: installLimits},
		{name: "an absolute path", entries: []zipped{{name: "/etc/passwd", content: "x"}}, limits: installLimits},
		{name: "a backslash for a slash", entries: []zipped{{name: `..\..\linkwy.key`, content: "x"}}, limits: installLimits},
		{name: "a drive", entries: []zipped{{name: "C:theme.css", content: "x"}}, limits: installLimits},
		{name: "a hidden file", entries: []zipped{{name: ".htaccess", content: "x"}}, limits: installLimits},
		{name: "a folder inside a folder", entries: []zipped{{name: "Night/fonts/a.woff2", content: "x"}}, limits: installLimits},
		{name: "two folders", entries: []zipped{{name: "Night/theme.css", content: "x"}, {name: "Day/theme.css", content: "x"}}, limits: installLimits},
		{name: "a file beside the folder", entries: []zipped{{name: "Night/theme.css", content: "x"}, {name: "manifest.json", content: "x"}}, limits: installLimits},
		{name: "a link", entries: []zipped{{name: "theme.css", content: "/data/linkwy.key", mode: fs.ModeSymlink | 0o777}}, limits: installLimits},
		{name: "a device", entries: []zipped{{name: "theme.css", content: "x", mode: fs.ModeDevice | 0o666}}, limits: installLimits},
		{name: "two files of one name", entries: []zipped{{name: "theme.css", content: "x"}, {name: "Theme.CSS", content: "y"}}, limits: installLimits},
		{name: "a 201st entry", entries: many, limits: installLimits},
		{name: "a bomb", entries: []zipped{{name: "theme.css", content: strings.Repeat("a", 6<<20)}}, limits: installLimits},
		{name: "more unpacked than the limit, in several files", entries: []zipped{{name: "a.css", content: strings.Repeat("a", 600), stored: true}, {name: "b.css", content: strings.Repeat("b", 600), stored: true}}, limits: small},
		{name: "more than a hundred to one", entries: []zipped{{name: "a.css", content: strings.Repeat("a", 900)}}, limits: ZipLimits{Packed: 1 << 20, Entries: 10, Unpacked: 1 << 20, Ratio: 2}},
		{name: "only a folder", entries: []zipped{{name: "Night/", mode: fs.ModeDir | 0o755}}, limits: installLimits},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			archive := newZip(t, tt.entries...)
			entries, err := ReadZip(archive, archive.Size(), tt.limits)
			require.ErrorIs(t, err, ErrZip)
			assert.Nil(t, entries, "nothing is handed on from an archive that was refused")
		})
	}

	t.Run("what is no archive", func(t *testing.T) {
		_, err := ReadZip(strings.NewReader("not a zip at all"), 16, installLimits)
		require.ErrorIs(t, err, ErrZip)
	})
	t.Run("an archive larger than the limit", func(t *testing.T) {
		archive := newZip(t, zipped{name: "theme.css", content: "x"})
		_, err := ReadZip(archive, installLimits.Packed+1, installLimits)
		require.ErrorIs(t, err, ErrZip)
	})
	t.Run("a file that declares less than it holds", func(t *testing.T) {
		// The archive's own word on a file's size is not trusted: the count is made as the file is read.
		archive := newZip(t, zipped{name: "theme.css", content: strings.Repeat("a", 2000)})
		raw := make([]byte, archive.Size())
		_, err := archive.ReadAt(raw, 0)
		require.NoError(t, err)
		reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		require.NoError(t, err)
		reader.File[0].UncompressedSize64 = 10
		_, err = readZipFile(reader.File[0], 1000)
		require.ErrorIs(t, err, ErrZip)
	})
}
