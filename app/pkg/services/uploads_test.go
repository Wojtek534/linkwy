package services

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newUploads returns a store on a temporary data folder, closed when the test ends.
func newUploads(t *testing.T) (*Uploads, string) {
	t.Helper()
	dataDir := t.TempDir()
	store, err := NewUploads(dataDir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })
	return store, filepath.Join(dataDir, uploadsDir)
}

// keptNames returns the names of the files the store's folder holds.
func keptNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// uploadForm returns a request that carries a form of the fields given, then one file in the field "file".
func uploadForm(t *testing.T, fields map[string]string, fileName, content string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		require.NoError(t, writer.WriteField(name, value))
	}
	if fileName != "" {
		part, err := writer.CreateFormFile("file", fileName)
		require.NoError(t, err)
		_, err = part.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/import", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func TestUploads_Keep_StoresUnderItsOwnNameAndReadsBack(t *testing.T) {
	store, dir := newUploads(t)
	owner := uuid.New()

	kept, err := store.Keep(t.Context(), owner, `..\..\Evil Name/../../linkwy.KEY.CSV`, strings.NewReader("URL,Title\n"), 1<<10)
	require.NoError(t, err)
	assert.Regexp(t, `^[0-9a-f]{32}$`, kept.Token, "128 random bits")
	assert.Equal(t, "csv", kept.Ending)
	assert.Equal(t, int64(10), kept.Size)
	assert.Equal(t, []string{owner.String() + "." + kept.Token + ".csv"}, keptNames(t, dir), "the account and the token, and nothing of the sender's name but its ending")

	info, err := os.Stat(filepath.Join(dir, keptNames(t, dir)[0]))
	require.NoError(t, err)
	if info.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("the upload is readable by others: %v", info.Mode().Perm())
	}

	for range 2 { // opened, an upload still waits
		file, err := store.Open(owner, kept.Token)
		require.NoError(t, err)
		content, err := io.ReadAll(file)
		require.NoError(t, err)
		require.NoError(t, file.Close())
		assert.Equal(t, "URL,Title\n", string(content))
		assert.Equal(t, kept, file.Upload)
	}
}

func TestUploads_Keep_KeepsOnlyAPlainEnding(t *testing.T) {
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "a bookmarks file", file: "bookmarks_12_5_26.html", want: "html"},
		{name: "capitals", file: "Links.JSON", want: "json"},
		{name: "no ending", file: "bookmarks", want: "bin"},
		{name: "an ending that is no plain word", file: "a.c$v", want: "bin"},
		{name: "an ending too long", file: "a.bookmarkss", want: "bin"},
		{name: "the store's own word for a file being written", file: "a.part", want: "bin"},
		{name: "the store's own word for a file taken", file: "a.taken", want: "bin"},
		{name: "a path for a name", file: "../../etc/passwd", want: "bin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, endingOf(tt.file))
		})
	}
}

func TestUploads_Keep_RefusesWhatIsPastItsLimitAndLeavesNothing(t *testing.T) {
	store, dir := newUploads(t)
	owner := uuid.New()
	const limit = 4 << 10

	_, err := store.Keep(t.Context(), owner, "a.csv", bytes.NewReader(make([]byte, limit+1)), limit)
	require.ErrorIs(t, err, ErrUploadTooLarge, "one byte over")
	assert.Empty(t, keptNames(t, dir))

	_, err = store.Keep(t.Context(), owner, "a.csv", strings.NewReader(""), limit)
	require.ErrorIs(t, err, ErrUploadMissing, "an empty file")
	assert.Empty(t, keptNames(t, dir))

	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = store.Keep(stopped, owner, "a.csv", bytes.NewReader(make([]byte, limit)), limit)
	require.ErrorIs(t, err, context.Canceled, "a request that ended")
	assert.Empty(t, keptNames(t, dir))

	whole, err := store.Keep(t.Context(), owner, "a.csv", bytes.NewReader(make([]byte, limit)), limit)
	require.NoError(t, err, "the limit, to the byte")
	assert.Equal(t, int64(limit), whole.Size)
}

func TestUploads_FindsAnUploadForItsAccountAlone(t *testing.T) {
	store, dir := newUploads(t)
	owner, other := uuid.New(), uuid.New()
	kept, err := store.Keep(t.Context(), owner, "a.json", strings.NewReader("{}"), 1<<10)
	require.NoError(t, err)

	_, err = store.Open(other, kept.Token)
	require.ErrorIs(t, err, ErrUploadNotFound)
	_, err = store.Take(other, kept.Token)
	require.ErrorIs(t, err, ErrUploadNotFound)
	require.NoError(t, store.Remove(other, kept.Token))
	assert.Len(t, keptNames(t, dir), 1, "another account's cancel removed it")

	for _, token := range []string{"", "..", "../" + kept.Token, kept.Token + ".json", strings.ToUpper(kept.Token), owner.String() + "." + kept.Token, "*"} {
		_, err = store.Open(owner, token)
		require.ErrorIs(t, err, ErrUploadNotFound, "the token %q", token)
	}

	require.NoError(t, store.Remove(owner, kept.Token))
	assert.Empty(t, keptNames(t, dir))
	require.NoError(t, store.Remove(owner, kept.Token), "a second cancel")
	_, err = store.Open(owner, kept.Token)
	require.ErrorIs(t, err, ErrUploadNotFound)
}

func TestUploads_Take_GivesAnUploadOnce(t *testing.T) {
	store, dir := newUploads(t)
	owner := uuid.New()
	kept, err := store.Keep(t.Context(), owner, "a.zip", strings.NewReader("archive"), 1<<10)
	require.NoError(t, err)

	const requests = 16
	var (
		wait  sync.WaitGroup
		start = make(chan struct{})
		lock  sync.Mutex
		won   []*UploadFile
		lost  int
	)
	for range requests {
		wait.Go(func() {
			<-start
			file, err := store.Take(owner, kept.Token)
			lock.Lock()
			defer lock.Unlock()
			if err == nil {
				won = append(won, file)
			} else if assert.ErrorIs(t, err, ErrUploadTaken) {
				lost++
			}
		})
	}
	close(start)
	wait.Wait()
	require.Len(t, won, 1, "of the requests that took one upload at once, one got it")
	assert.Equal(t, requests-1, lost)

	content, err := io.ReadAll(won[0])
	require.NoError(t, err)
	assert.Equal(t, "archive", string(content))
	assert.Equal(t, "zip", won[0].Ending)
	require.NoError(t, won[0].Close())

	names := keptNames(t, dir)
	require.Equal(t, []string{owner.String() + "." + kept.Token + ".taken"}, names)
	info, err := os.Stat(filepath.Join(dir, names[0]))
	require.NoError(t, err)
	assert.Zero(t, info.Size(), "what was taken is gone; its name says it was")

	_, err = store.Take(owner, kept.Token)
	require.ErrorIs(t, err, ErrUploadTaken)
	_, err = store.Open(owner, kept.Token)
	require.ErrorIs(t, err, ErrUploadTaken)
	require.NoError(t, store.Remove(owner, kept.Token))
	assert.Len(t, keptNames(t, dir), 1, "a cancel after the import removed the word that it was imported")
}

func TestUploads_Sweep_RemovesWhatIsAnHourOld(t *testing.T) {
	store, dir := newUploads(t)
	owner := uuid.New()
	old, err := store.Keep(t.Context(), owner, "old.csv", strings.NewReader("old"), 1<<10)
	require.NoError(t, err)
	fresh, err := store.Keep(t.Context(), owner, "fresh.csv", strings.NewReader("fresh"), 1<<10)
	require.NoError(t, err)
	taken, err := store.Keep(t.Context(), owner, "taken.csv", strings.NewReader("taken"), 1<<10)
	require.NoError(t, err)
	file, err := store.Take(owner, taken.Token)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	half := uploadName(owner, strings.Repeat("a", 32), "csv") + "." + uploadPart
	require.NoError(t, os.WriteFile(filepath.Join(dir, half), []byte("half"), uploadMode))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README"), []byte("not the store's"), uploadMode))

	now := time.Now()
	hourAgo := now.Add(-UploadKeepTime)
	for _, name := range []string{uploadName(owner, old.Token, "csv"), uploadName(owner, taken.Token, uploadTaken), half, "README"} {
		require.NoError(t, os.Chtimes(filepath.Join(dir, name), hourAgo, hourAgo))
	}
	require.NoError(t, store.Sweep(now))
	assert.ElementsMatch(t, []string{uploadName(owner, fresh.Token, "csv"), "README"}, keptNames(t, dir), "the hour-old upload, the old half and the old name of a taken one are gone; a file that is not the store's stays")

}

func TestNewUploads_RemovesWhatAnEarlierRunLeft(t *testing.T) {
	dataDir := t.TempDir()
	dir := filepath.Join(dataDir, uploadsDir)
	require.NoError(t, os.Mkdir(dir, uploadsDirMode))
	left := uploadName(uuid.New(), strings.Repeat("b", 32), "zip")
	require.NoError(t, os.WriteFile(filepath.Join(dir, left), []byte("left"), uploadMode))
	hourAgo := time.Now().Add(-UploadKeepTime)
	require.NoError(t, os.Chtimes(filepath.Join(dir, left), hourAgo, hourAgo))

	store, err := NewUploads(dataDir)
	require.NoError(t, err)
	require.NoError(t, store.Close())
	assert.Empty(t, keptNames(t, dir))
}

func TestUploads_Keep_AnAccountHasFourWaiting(t *testing.T) {
	store, dir := newUploads(t)
	owner, other := uuid.New(), uuid.New()
	mine, err := store.Keep(t.Context(), other, "other.csv", strings.NewReader("other"), 1<<10)
	require.NoError(t, err)

	var tokens []string
	for i := range uploadsWaiting + 2 {
		kept, err := store.Keep(t.Context(), owner, "a.csv", strings.NewReader("a"), 1<<10)
		require.NoError(t, err)
		tokens = append(tokens, kept.Token)
		// Each a minute younger than the one before, so the oldest is known whatever the clock's grain.
		at := time.Now().Add(time.Duration(i-10) * time.Minute)
		require.NoError(t, os.Chtimes(filepath.Join(dir, uploadName(owner, kept.Token, "csv")), at, at))
	}
	assert.Len(t, keptNames(t, dir), uploadsWaiting+1, "four of the account's, and the other account's one")
	for i, token := range tokens {
		file, err := store.Open(owner, token)
		if i < 2 {
			require.ErrorIs(t, err, ErrUploadNotFound, "the two oldest made room")
			continue
		}
		require.NoError(t, err)
		require.NoError(t, file.Close())
	}
	file, err := store.Open(other, mine.Token)
	require.NoError(t, err, "another account's upload is nobody else's to remove")
	require.NoError(t, file.Close())
}

func TestUploads_KeepFile_ReadsTheFormsFile(t *testing.T) {
	store, dir := newUploads(t)
	owner := uuid.New()
	content := strings.Repeat("bookmark\n", 1000)

	t.Run("part by part, from the connection", func(t *testing.T) {
		request := uploadForm(t, map[string]string{"_csrf": "token"}, "bookmarks.html", content)
		kept, err := store.KeepFile(request, owner, "file", 1<<20)
		require.NoError(t, err)
		assert.Equal(t, "html", kept.Ending)
		assert.Equal(t, int64(len(content)), kept.Size)
		assert.Empty(t, request.MultipartForm.File, "the form was never parsed into memory or a temporary file")
	})
	t.Run("from a form that was parsed before", func(t *testing.T) {
		request := uploadForm(t, map[string]string{"_csrf": "token"}, "bookmarks.html", content)
		require.NoError(t, request.ParseMultipartForm(1<<10))
		t.Cleanup(func() { require.NoError(t, request.MultipartForm.RemoveAll()) })
		kept, err := store.KeepFile(request, owner, "file", 1<<20)
		require.NoError(t, err)
		assert.Equal(t, int64(len(content)), kept.Size)
	})
	t.Run("a file past its limit", func(t *testing.T) {
		before := len(keptNames(t, dir))
		_, err := store.KeepFile(uploadForm(t, nil, "bookmarks.html", content), owner, "file", int64(len(content))-1)
		require.ErrorIs(t, err, ErrUploadTooLarge)
		assert.Len(t, keptNames(t, dir), before)
	})
	t.Run("a form with no file", func(t *testing.T) {
		_, err := store.KeepFile(uploadForm(t, map[string]string{"file": "words, not a file"}, "", ""), owner, "file", 1<<20)
		require.ErrorIs(t, err, ErrUploadMissing)
		parsed := uploadForm(t, map[string]string{"title": "a"}, "", "")
		require.NoError(t, parsed.ParseMultipartForm(1<<10))
		_, err = store.KeepFile(parsed, owner, "file", 1<<20)
		require.ErrorIs(t, err, ErrUploadMissing)
	})
	t.Run("a request that is no form of parts", func(t *testing.T) {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/import", strings.NewReader("file=a"))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		_, err := store.KeepFile(request, owner, "file", 1<<20)
		require.ErrorIs(t, err, ErrUploadMissing)
	})
	for _, name := range keptNames(t, dir) {
		assert.NotContains(t, name, "bookmarks", "the sender's name reached the store")
	}
}
