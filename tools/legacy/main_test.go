package main

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRun_ExitAndSecrecy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	// A socket in a new empty directory cannot connect to another database.
	address := "postgres://reader:invented-secret@/db?host=" + url.QueryEscape(t.TempDir())
	for _, tc := range []struct {
		name string
		args []string
		code int
	}{
		{"usage", []string{address, "--bad"}, 2},
		{"existing", []string{address, "--out", path, "--user", "x"}, 1},
		{"connection", []string{address, "--out", path + "-new", "--user", "x"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if code := run(t.Context(), tc.args, &buf, &buf); code != tc.code || strings.Contains(buf.String(), address) || strings.Contains(buf.String(), "invented-secret") {
				t.Fatal("unexpected exit or exposed credential")
			}
		})
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatal("existing output changed", err)
	}
}

func TestPublish_RefusesCompetingOutput(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "library.zip")
	a, _, err := Convert(Legacy{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- publish(dest, a) }()
	}
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatal("expected exactly one publisher")
	}
	if _, err := os.Stat(dest + ".part"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("partial file survived")
	}
}
