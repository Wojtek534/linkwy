package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
)

// Rules matches active rules and files owned links through the catalog and tag stores.
type Rules struct {
	rules     adapter.RuleRepository
	documents adapter.DocumentRepository
	catalogs  adapter.CatalogRepository
	tags      adapter.TagRepository
	tasks     *tasks.Service
}

// NewRules builds the rules service and registers its durable apply queue.
func NewRules(rules adapter.RuleRepository, documents adapter.DocumentRepository, catalogs adapter.CatalogRepository, tags adapter.TagRepository, queue *tasks.Service) *Rules {
	s := &Rules{rules: rules, documents: documents, catalogs: catalogs, tags: tags, tasks: queue}
	tasks.RegisterRulesApply(queue, s)
	return s
}

// Apply reads the link for its owner before matching; a forged or foreign record grants no access.
func (s *Rules) Apply(ctx context.Context, userID int, record *ent.Document) error {
	if record == nil {
		return domain.NewNotFoundError("link")
	}
	link, err := s.documents.GetDocumentByUUID(ctx, userID, record.UUID, domain.DocumentTypeLink)
	if err != nil {
		return err
	}
	rules, err := s.rules.ListActiveRules(ctx, userID)
	if err != nil {
		return err
	}
	return s.apply(ctx, userID, link, rules)
}

func (s *Rules) apply(ctx context.Context, userID int, link *ent.Document, rules []*ent.Rule) error {
	for _, rule := range rules {
		matched := domain.MatchesSite(rule.MatchPattern, link.Domain)
		if rule.MatchType == domain.RuleMatchTypeURL {
			matched = domain.MatchesAddress(rule.MatchPattern, link.URL)
		}
		if !matched {
			continue
		}
		target, err := s.rules.TargetOf(ctx, userID, rule)
		if ent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return err
		}
		switch target.Kind {
		case domain.RuleTypeCatalog:
			err = s.catalogs.AddDocuments(ctx, userID, target.UUID, []uuid.UUID{link.UUID})
		case domain.RuleTypeTag:
			err = s.tags.ChangeDocumentTags(ctx, userID, []uuid.UUID{link.UUID}, target.UUID, true)
		}
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("applying rule %s: %w", rule.UUID, err)
		}
	}
	return nil
}

// ApplyAll snapshots the user's rules and eligible link identities, so deletion cannot shift an offset.
func (s *Rules) ApplyAll(ctx context.Context, userID int) error {
	rules, err := s.rules.ListActiveRules(ctx, userID)
	if err != nil {
		return err
	}
	ids, err := s.documents.ListLinkIDs(ctx, userID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("applying rules: %w", err)
		}
		link, err := s.documents.GetDocumentByUUID(ctx, userID, id, domain.DocumentTypeLink)
		if ent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return err
		}
		if err := s.apply(ctx, userID, link, rules); err != nil {
			return err
		}
	}
	return nil
}

// Enqueue applies the user's rules later, without holding the request open.
func (s *Rules) Enqueue(ctx context.Context, userID int) error {
	if _, err := s.tasks.Client.Add(tasks.RulesApply{UserID: userID}).Ctx(ctx).Save(); err != nil {
		return fmt.Errorf("queueing rules: %w", err)
	}
	return nil
}
