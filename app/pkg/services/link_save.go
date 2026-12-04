package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

// linkSaveDriver lets the existing repositories join this operation's transaction. Their local commits and
// rollbacks are no-ops; saveLink alone owns the SQL transaction and rolls the entire operation back on error.
// This client owns neither a connection nor a pool and must never close the shared database.
type linkSaveDriver struct{ *entsql.Driver }

// Tx joins the transaction already owned by saveLink.
func (d *linkSaveDriver) Tx(context.Context) (dialect.Tx, error) { return dialect.NopTx(d.Driver), nil }

// Close releases nothing: the surrounding SQL transaction owns this connection.
func (d *linkSaveDriver) Close() error { return nil }

func (s *Links) saveLink(ctx context.Context, userID int, params domain.LinkCreateParams) (id uuid.UUID, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, fmt.Errorf("starting link save: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("rolling back link save: %w", rollbackErr))
		}
	}()
	orm := ent.NewClient(ent.Driver(&linkSaveDriver{entsql.NewDriver(dialect.SQLite, entsql.Conn{ExecQuerier: tx})}))
	documents := repository.NewDocumentRepository(orm)
	saved, err := documents.CreateLink(ctx, userID, params)
	if err != nil {
		return uuid.Nil, err
	}
	rules := &Rules{rules: repository.NewRuleRepository(orm), documents: documents, catalogs: repository.NewCatalogRepository(orm), tags: repository.NewTagRepository(orm)}
	if err = rules.Apply(ctx, userID, saved); err != nil {
		return uuid.Nil, err
	}
	if _, err = s.queue.Add(linkFetch{UserID: userID, UUID: saved.UUID}).Ctx(ctx).Tx(tx).Save(); err != nil {
		return uuid.Nil, fmt.Errorf("queueing saved link: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return uuid.Nil, fmt.Errorf("committing link save: %w", err)
	}
	s.queue.Notify()
	// Commit is the success boundary. Returning the identity requires no fallible follow-up read.
	return saved.UUID, nil
}
