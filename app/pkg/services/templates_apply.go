package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

// Apply makes only the selected templates, their roots and rules, and ends first run in the same commit.
// Retrying a completed selection reuses matching objects and rules rather than duplicating them.
func (s *Templates) Apply(ctx context.Context, userID int, chosen []string) (err error) {
	if err := s.ValidateSelection(chosen); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting template application: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("rolling back templates: %w", rollbackErr))
		}
	}()
	orm := ent.NewClient(ent.Driver(&linkSaveDriver{entsql.NewDriver(dialect.SQLite, entsql.Conn{ExecQuerier: tx})}))
	selected := map[string]bool{}
	for _, id := range chosen {
		selected[id] = true
	}
	for _, g := range s.groups {
		rootID := uuid.Nil
		for _, item := range g.Items {
			if !selected[item.ID] {
				continue
			}
			var target domain.RuleTarget
			if g.ID == "tags" {
				id, err := applyTemplateTag(ctx, orm, userID, item)
				if err != nil {
					return err
				}
				target = domain.RuleTarget{Kind: domain.RuleTypeTag, UUID: id}
			} else {
				if rootID == uuid.Nil {
					root, err := templateCatalog(ctx, orm, userID, domain.CatalogParams{Name: g.Name, Color: g.Color, Icon: g.Icon})
					if err != nil {
						return err
					}
					rootID = root.UUID
				}
				child, err := templateCatalog(ctx, orm, userID, domain.CatalogParams{Name: item.Name, Color: item.Color, Icon: item.Icon, Parent: rootID})
				if err != nil {
					return err
				}
				target = domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: child.UUID}
			}
			for _, pattern := range item.Rules {
				_, err := repository.NewRuleRepository(orm).CreateRule(ctx, userID, domain.RuleParams{Pattern: pattern, Target: target})
				if err != nil && !errors.Is(err, domain.ErrRuleExists) {
					return err
				}
			}
		}
	}
	if err := repository.NewUserRepository(orm).EndFirstRun(ctx, userID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing first-run templates: %w", err)
	}
	return nil
}

func templateCatalog(ctx context.Context, orm *ent.Client, userID int, params domain.CatalogParams) (*ent.Catalog, error) {
	repo := repository.NewCatalogRepository(orm)
	children, err := repo.ListChildren(ctx, userID, params.Parent)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		if child.Name == params.Name {
			return child, nil
		}
	}
	record, err := repo.CreateCatalog(ctx, userID, params)
	if err != nil {
		return nil, err
	}
	if _, err := orm.Catalog.Update().Where(catalog.UserID(userID), catalog.ID(record.ID)).SetCatalogSource(domain.CatalogSourceTemplate).Save(ctx); err != nil {
		return nil, fmt.Errorf("marking template catalog: %w", err)
	}
	return record, nil
}

func applyTemplateTag(ctx context.Context, orm *ent.Client, userID int, item TemplateItem) (uuid.UUID, error) {
	repo := repository.NewTagRepository(orm)
	tags, err := repo.ListTags(ctx, userID)
	if err != nil {
		return uuid.Nil, err
	}
	for _, tag := range tags {
		if strings.EqualFold(tag.Name, item.Name) {
			return tag.UUID, nil
		}
	}
	tag, err := repo.CreateTag(ctx, userID, domain.TagParams{Name: item.Name, Description: item.Description, Color: item.Color, Icon: item.Icon})
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := tag.Update().SetTagSource(domain.TagSourceTemplate).Save(ctx); err != nil {
		return uuid.Nil, fmt.Errorf("marking template tag: %w", err)
	}
	return tag.UUID, nil
}
