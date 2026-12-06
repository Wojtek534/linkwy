package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Source reads account-scoped rows from one snapshot.
type Source interface {
	Account(context.Context, string) (int, error)
	Documents(context.Context, int) ([]document, error)
	Catalogs(context.Context, int) ([]catalog, error)
	Tags(context.Context, int) ([]tag, error)
	Rules(context.Context, int) ([]rule, error)
	Workpods(context.Context, int) ([]workpod, error)
	Workspaces(context.Context, int) ([]workspace, error)
	Pins(context.Context, int) ([]pin, error)
	DocumentCatalogs(context.Context, int) ([]documentCatalog, error)
	DocumentTags(context.Context, int) ([]documentTag, error)
	CatalogTags(context.Context, int) ([]catalogTag, error)
	WorkpodTags(context.Context, int) ([]workpodTag, error)
	Lines(context.Context, int) ([]line, error)
	Cards(context.Context, int) ([]card, error)
	Dashboards(context.Context, int) ([]dashboard, error)
	Icons(context.Context, int) ([]icon, error)
}

type pgSource struct{ tx pgx.Tx }

func openSnapshot(ctx context.Context, address string) (*pgx.Conn, pgx.Tx, error) {
	cfg, err := pgx.ParseConfig(address)
	if err != nil {
		return nil, nil, errors.New("invalid database address")
	}
	cfg.DefaultQueryExecMode = pgx.QueryExecModeExec
	cfg.StatementCacheCapacity = 0
	cfg.DescriptionCacheCapacity = 0
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, nil, errors.New("could not connect to database")
	}
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		conn.Close(ctx)
		return nil, nil, errors.New("could not begin read-only snapshot")
	}
	return conn, tx, nil
}

func (s pgSource) Account(ctx context.Context, email string) (int, error) {
	rows, err := s.tx.Query(ctx, "SELECT id FROM users WHERE lower(email) = lower($1) LIMIT 2", email)
	if err != nil {
		return 0, errors.New("account lookup failed")
	}
	id, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[int])
	if err != nil {
		return 0, errors.New("account lookup requires exactly one match")
	}
	return id, nil
}

func readRows[T any](ctx context.Context, tx pgx.Tx, id int, query string) ([]T, error) {
	rows, err := tx.Query(ctx, query, id)
	if err != nil {
		return nil, errors.New("query failed")
	}
	result, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		return nil, errors.New("could not read rows")
	}
	return result, nil
}

func readLibrary(ctx context.Context, s Source, email string) (Legacy, error) {
	id, err := s.Account(ctx, email)
	if err != nil {
		return Legacy{}, err
	}
	var out Legacy
	if out.Documents, err = s.Documents(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading documents: %w", err)
	}
	if out.Catalogs, err = s.Catalogs(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading catalogs: %w", err)
	}
	if out.Tags, err = s.Tags(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading tags: %w", err)
	}
	if out.Rules, err = s.Rules(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading rules: %w", err)
	}
	if out.Workpods, err = s.Workpods(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading workpods: %w", err)
	}
	if out.Workspaces, err = s.Workspaces(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading workspaces: %w", err)
	}
	if out.Pins, err = s.Pins(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading pins: %w", err)
	}
	if out.DocumentCatalogs, err = s.DocumentCatalogs(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading document_to_catalogs: %w", err)
	}
	if out.DocumentTags, err = s.DocumentTags(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading document_to_tags: %w", err)
	}
	if out.CatalogTags, err = s.CatalogTags(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading catalog_to_tags: %w", err)
	}
	if out.WorkpodTags, err = s.WorkpodTags(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading workpod_to_tags: %w", err)
	}
	if out.Lines, err = s.Lines(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading document_to_workpods: %w", err)
	}
	if out.Cards, err = s.Cards(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading workpod_to_workspaces: %w", err)
	}
	if out.Dashboards, err = s.Dashboards(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading user_dashboards: %w", err)
	}
	if out.Icons, err = s.Icons(ctx, id); err != nil {
		return Legacy{}, fmt.Errorf("reading attachments: %w", err)
	}
	return out, nil
}

func (s pgSource) Documents(ctx context.Context, id int) ([]document, error) {
	return readRows[document](ctx, s.tx, id, `SELECT t."id",
       t."uuid",
       COALESCE(t."document_type", ''),
       COALESCE(t."document_state", ''),
       COALESCE(t."document_source", ''),
       COALESCE(t."url", ''),
       COALESCE(t."title", ''),
       COALESCE(t."header", ''),
       COALESCE(t."description", ''),
       COALESCE(t."content", ''),
       COALESCE(t."has_document_changed", false),
       COALESCE(t."order", 0),
       t."created_at",
       t."updated_at",
       t."last_used_at"
FROM documents t
WHERE t.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Catalogs(ctx context.Context, id int) ([]catalog, error) {
	return readRows[catalog](ctx, s.tx, id, `SELECT t."id",
       t."uuid",
       COALESCE(t."parent_catalog_id", 0),
       COALESCE(t."name", ''),
       COALESCE(t."color", ''),
       COALESCE(t."order", 0),
       COALESCE(t."catalog_state", ''),
       COALESCE(t."catalog_source", ''),
       t."created_at",
       t."updated_at"
FROM catalogs t
WHERE t.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Tags(ctx context.Context, id int) ([]tag, error) {
	return readRows[tag](ctx, s.tx, id, `SELECT t."id",
       t."uuid",
       COALESCE(t."name", ''),
       COALESCE(t."description", ''),
       COALESCE(t."color", ''),
       COALESCE(t."order", 0),
       COALESCE(t."tag_source", ''),
       t."created_at",
       t."updated_at"
FROM tags t
WHERE t.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Rules(ctx context.Context, id int) ([]rule, error) {
	return readRows[rule](ctx, s.tx, id, `SELECT t."id",
       t."uuid",
       COALESCE(t."rule_type", ''),
       COALESCE(t."object_id", 0),
       COALESCE(t."match_type", ''),
       COALESCE(t."match_pattern", ''),
       COALESCE(t."is_active", false),
       t."created_at",
       t."updated_at"
FROM rules t
WHERE t.user_id = $1
ORDER BY t.id`)
}

func (s pgSource) Workpods(ctx context.Context, id int) ([]workpod, error) {
	return readRows[workpod](ctx, s.tx, id, `SELECT t."id",
       t."uuid",
       COALESCE(t."name", ''),
       COALESCE(t."workpod_state", ''),
       COALESCE(t."workpod_source", ''),
       t."created_at",
       t."updated_at",
       t."last_document_change_at"
FROM workpods t
WHERE t.user_id = $1
ORDER BY t.id`)
}

func (s pgSource) Workspaces(ctx context.Context, id int) ([]workspace, error) {
	return readRows[workspace](ctx, s.tx, id, `SELECT t."id",
       t."uuid",
       COALESCE(t."name", ''),
       COALESCE(t."color", ''),
       COALESCE(t."order", 0),
       COALESCE(t."workspace_state", ''),
       COALESCE(t."workspace_source", ''),
       t."created_at",
       t."updated_at"
FROM workspaces t
WHERE t.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Pins(ctx context.Context, id int) ([]pin, error) {
	return readRows[pin](ctx, s.tx, id, `SELECT t."uuid",
       COALESCE(t."pin_type", ''),
       COALESCE(t."pin_target", ''),
       COALESCE(t."object_id", 0),
       t."created_at"
FROM pins t
WHERE t.user_id = $1
ORDER BY t.id`)
}

func (s pgSource) DocumentCatalogs(ctx context.Context, id int) ([]documentCatalog, error) {
	return readRows[documentCatalog](ctx, s.tx, id, `SELECT COALESCE(t."document_id", 0),
       COALESCE(t."catalog_id", 0),
       COALESCE(t."order", 0)
FROM document_to_catalogs t
JOIN documents a ON a.id = t.document_id JOIN catalogs b ON b.id = t.catalog_id WHERE a.user_id = $1 AND b.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) DocumentTags(ctx context.Context, id int) ([]documentTag, error) {
	return readRows[documentTag](ctx, s.tx, id, `SELECT COALESCE(t."document_id", 0),
       COALESCE(t."tag_id", 0),
       COALESCE(t."order", 0)
FROM document_to_tags t
JOIN documents a ON a.id = t.document_id JOIN tags b ON b.id = t.tag_id WHERE a.user_id = $1 AND b.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) CatalogTags(ctx context.Context, id int) ([]catalogTag, error) {
	return readRows[catalogTag](ctx, s.tx, id, `SELECT COALESCE(t."catalog_id", 0),
       COALESCE(t."tag_id", 0),
       COALESCE(t."order", 0)
FROM catalog_to_tags t
JOIN catalogs a ON a.id = t.catalog_id JOIN tags b ON b.id = t.tag_id WHERE a.user_id = $1 AND b.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) WorkpodTags(ctx context.Context, id int) ([]workpodTag, error) {
	return readRows[workpodTag](ctx, s.tx, id, `SELECT COALESCE(t."workpod_id", 0),
       COALESCE(t."tag_id", 0),
       COALESCE(t."order", 0)
FROM workpod_to_tags t
JOIN workpods a ON a.id = t.workpod_id JOIN tags b ON b.id = t.tag_id WHERE a.user_id = $1 AND b.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Lines(ctx context.Context, id int) ([]line, error) {
	return readRows[line](ctx, s.tx, id, `SELECT COALESCE(t."workpod_id", 0),
       COALESCE(t."document_id", 0),
       COALESCE(t."order", 0)
FROM document_to_workpods t
JOIN workpods a ON a.id = t.workpod_id JOIN documents b ON b.id = t.document_id WHERE a.user_id = $1 AND b.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Cards(ctx context.Context, id int) ([]card, error) {
	return readRows[card](ctx, s.tx, id, `SELECT COALESCE(t."workspace_id", 0),
       COALESCE(t."workpod_id", 0),
       COALESCE(t."order", 0),
       COALESCE(t."workpod_size", ''),
       COALESCE(t."document_limit", ''),
       COALESCE(t."color", '')
FROM workpod_to_workspaces t
JOIN workspaces a ON a.id = t.workspace_id JOIN workpods b ON b.id = t.workpod_id WHERE a.user_id = $1 AND b.user_id = $1
ORDER BY t."order", t.id`)
}

func (s pgSource) Dashboards(ctx context.Context, id int) ([]dashboard, error) {
	return readRows[dashboard](ctx, s.tx, id, `SELECT COALESCE(t."pin_link_order", 0),
       COALESCE(t."pin_link_visible", false),
       COALESCE(t."pin_note_order", 0),
       COALESCE(t."pin_note_visible", false),
       COALESCE(t."pin_catalog_order", 0),
       COALESCE(t."pin_catalog_visible", false),
       COALESCE(t."pin_workspace_order", 0),
       COALESCE(t."pin_workspace_visible", false),
       COALESCE(t."pin_workpod_order", 0),
       COALESCE(t."pin_workpod_visible", false)
FROM user_dashboards t
WHERE t.user_id = $1
ORDER BY t.id`)
}

func (s pgSource) Icons(ctx context.Context, id int) ([]icon, error) {
	return readRows[icon](ctx, s.tx, id, `SELECT COALESCE(t."domain", ''),
       COALESCE(t."extension", ''),
       CASE WHEN octet_length(b.binary_content) <= 262144 THEN b.binary_content END
FROM attachments t
JOIN attachment_binaries b ON b.id = t.attachment_binary_id
WHERE t.attachment_type = 'favicon'
  AND (t.user_id IS NULL OR t.user_id = $1)
  AND EXISTS (
      SELECT 1 FROM documents d
      WHERE d.user_id = $1 AND d.document_type = 'link'
        AND d.document_state IN ('active', 'processing') AND d.domain = t.domain
  )
ORDER BY t.id`)
}

func snapshot(ctx context.Context, address, email string) (Legacy, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	conn, tx, err := openSnapshot(ctx, address)
	if err != nil {
		return Legacy{}, err
	}
	defer conn.Close(ctx)
	library, readErr := readLibrary(ctx, pgSource{tx}, email)
	rollbackErr := tx.Rollback(ctx)
	if readErr != nil {
		return Legacy{}, readErr
	}
	if rollbackErr != nil {
		return Legacy{}, errors.New("could not finish read-only snapshot")
	}
	return library, nil
}
