package main

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

func testAddress(t *testing.T) string {
	t.Helper()
	address := os.Getenv("LEGACY_TEST_DATABASE_URL")
	if address == "" {
		t.Skip("requires disposable local PostgreSQL 17")
	}
	return address
}

func TestSource_QueryExecModeExec(t *testing.T) {
	conn, tx, err := openSnapshot(t.Context(), testAddress(t))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(t.Context())
	defer rollbackTest(t, tx)
	cfg := tx.Conn().Config()
	if cfg.DefaultQueryExecMode != pgx.QueryExecModeExec || cfg.StatementCacheCapacity != 0 || cfg.DescriptionCacheCapacity != 0 {
		t.Fatal("unexpected execution mode or cache")
	}
	// PostgreSQL exposes the active statement. The placeholder must reach it unchanged.
	var sql string
	if err := tx.QueryRow(t.Context(), "SELECT current_query() WHERE $1::text = 'orchid'", "orchid").Scan(&sql); err != nil || !strings.Contains(sql, "$1::text") {
		t.Fatal("parameter was not sent separately", err)
	}
	var prepared int
	if err := tx.QueryRow(t.Context(), "SELECT count(*) FROM pg_prepared_statements").Scan(&prepared); err != nil || prepared != 0 {
		t.Fatal("unexpected prepared statements", err)
	}
}

func faviconFixture(t *testing.T) (string, *pgx.Conn) {
	t.Helper()
	address := testAddress(t)
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, address)
	if err != nil {
		t.Fatal("fixture connection failed")
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	schema := pgx.Identifier{"fixture_" + strings.ReplaceAll(domain.NewUUID().String(), "-", "")}
	if _, err = conn.Exec(ctx, "CREATE SCHEMA "+schema.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := conn.Exec(context.Background(), "DROP SCHEMA "+schema.Sanitize()+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if _, err = conn.Exec(ctx, "SET search_path TO "+schema.Sanitize()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"schema.sql", "rows.sql"} {
		body, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = conn.Exec(ctx, string(body)); err != nil {
			t.Fatal(err)
		}
	}
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal("invalid fixture address")
	}
	q := u.Query()
	q.Set("search_path", schema[0])
	u.RawQuery = q.Encode()
	return u.String(), conn
}

func TestSource_ExportsOneAccount(t *testing.T) {
	address, conn := faviconFixture(t)
	ctx := t.Context()
	reader, tx, err := openSnapshot(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(ctx)
	defer rollbackTest(t, tx)
	for statement, want := range map[string]string{"SHOW transaction_read_only": "on", "SHOW transaction_isolation": "repeatable read"} {
		var got string
		if err := tx.QueryRow(ctx, statement).Scan(&got); err != nil || got != want {
			t.Fatal(statement, got, err)
		}
	}
	if _, err := (pgSource{tx}).Account(ctx, "missing@example.test"); err == nil {
		t.Fatal("accepted missing account")
	}
	candidates, err := (pgSource{tx}).Icons(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	var shared bool
	for _, candidate := range candidates {
		if candidate.Site != "iris.example" && candidate.Site != "shared.example" {
			t.Fatalf("icon read for ineligible domain %q", candidate.Site)
		}
		if bytes.Equal(candidate.Data, []byte("private-favicon")) {
			t.Fatal("read another account's private favicon")
		}
		if candidate.Site == "shared.example" && bytes.Equal(candidate.Data, []byte("shared-favicon")) {
			shared = true
		}
	}
	if !shared {
		t.Fatal("source omitted the NULL-owner favicon")
	}
	dest := filepath.Join(t.TempDir(), "library.zip")
	var out bytes.Buffer
	if exit := run(ctx, []string{address, "--user", "IRIS@example.test", "--out", dest}, &out, &out); exit != 0 {
		t.Fatalf("export exit %d: %s", exit, &out)
	}
	f, err := os.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	a, err := services.ReadArchive(f, info.Size(), services.NewArchiveLimits(info.Size()))
	if err != nil {
		t.Fatal(err)
	}
	if a.Counts() != (domain.ArchiveCounts{Links: 2, Notes: 1, Catalogs: 2, Tags: 1, Rules: 2, Workpods: 1, Workspaces: 1, Pins: 1, SiteIcons: 2}) || a.Links[0].Title != "Iris beds" || len(a.Links[0].Tags) != 1 || a.Notes[0].Content != "A **seed**." {
		t.Fatal("wrong account contents", a.Counts())
	}
	assertFixtureIcons(t, a.SiteIcons)
	// A refusal after the read must leave neither an archive nor a partial file.
	if _, err := conn.Exec(ctx, "UPDATE documents SET content = repeat('芽', 16667) WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	refusedPath := filepath.Join(t.TempDir(), "refused.zip")
	out.Reset()
	if code := run(ctx, []string{address, "--user", "iris@example.test", "--out", refusedPath}, &out, &out); code != 1 || !strings.Contains(out.String(), "00000000-0000-0000-0000-000000000002") {
		t.Fatal("missing note refusal", code, &out)
	}
	for _, name := range []string{refusedPath, refusedPath + ".part"} {
		if _, err := os.Lstat(name); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("refusal created output", name)
		}
	}
	if _, err := conn.Exec(ctx, "INSERT INTO users VALUES (3,'IRIS@example.test')"); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshot(ctx, address, "iris@example.test"); err == nil {
		t.Fatal("accepted ambiguous account")
	}
}

func rollbackTest(t *testing.T, tx pgx.Tx) {
	t.Helper()
	if err := tx.Rollback(t.Context()); err != nil {
		t.Error(err)
	}
}
