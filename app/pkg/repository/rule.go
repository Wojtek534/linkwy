package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/predicate"
	"github.com/wojtek534/linkwy/app/ent/rule"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// RuleRepository stores user-scoped rules on active catalogs and existing tags.
type RuleRepository struct{ orm *ent.Client }

// NewRuleRepository returns the rule store on the given client.
func NewRuleRepository(orm *ent.Client) *RuleRepository { return &RuleRepository{orm: orm} }

func ruleTargetID(ctx context.Context, orm *ent.Client, userID int, target domain.RuleTarget) (int, error) {
	switch target.Kind {
	case domain.RuleTypeCatalog:
		record, err := catalogIn(ctx, orm, userID, target.UUID)
		if err != nil {
			return 0, err
		}
		return record.ID, nil
	case domain.RuleTypeTag:
		record, err := tagIn(ctx, orm, userID, target.UUID)
		if err != nil {
			return 0, err
		}
		return record.ID, nil
	default:
		return 0, domain.NewValidationError("Choose a catalog or a tag.")
	}
}

// TargetOf resolves a saved rule through the user's live targets, never trusting a caller's object ID.
func (r *RuleRepository) TargetOf(ctx context.Context, userID int, record *ent.Rule) (domain.RuleTarget, error) {
	owned, err := r.orm.Rule.Query().Where(rule.UserID(userID), rule.UUID(record.UUID)).Only(ctx)
	if err != nil {
		return domain.RuleTarget{}, fmt.Errorf("reading rule target: %w", err)
	}
	target := domain.RuleTarget{Kind: owned.RuleType}
	switch target.Kind {
	case domain.RuleTypeCatalog:
		object, err := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.ID(owned.ObjectID), catalog.CatalogStateEQ(domain.CatalogStateActive)).Only(ctx)
		if err != nil {
			return target, fmt.Errorf("getting rule catalog: %w", err)
		}
		target.UUID = object.UUID
	case domain.RuleTypeTag:
		object, err := r.orm.Tag.Query().Where(tag.UserID(userID), tag.ID(owned.ObjectID)).Only(ctx)
		if err != nil {
			return target, fmt.Errorf("getting rule tag: %w", err)
		}
		target.UUID = object.UUID
	default:
		return target, &ent.NotFoundError{}
	}
	return target, nil
}

func validPattern(raw string) (string, error) {
	pattern := domain.NormalizePattern(raw)
	if pattern == "" || len(pattern) > 500 || strings.ContainsAny(pattern, " \t\r\n\\#") {
		return "", domain.NewValidationError("Enter a site or address pattern, at most 500 characters, without spaces or a fragment.")
	}
	return pattern, nil
}

// CreateRule checks its target, normalizes the pattern and refuses a duplicate, in one transaction.
func (r *RuleRepository) CreateRule(ctx context.Context, userID int, params domain.RuleParams) (*ent.Rule, error) {
	var created *ent.Rule
	err := NewTagRepository(r.orm).transaction(ctx, func(orm *ent.Client) error {
		objectID, err := ruleTargetID(ctx, orm, userID, params.Target)
		if err != nil {
			return err
		}
		pattern, err := validPattern(params.Pattern)
		if err != nil {
			return err
		}
		exists, err := orm.Rule.Query().Where(rule.UserID(userID), rule.RuleTypeEQ(params.Target.Kind), rule.ObjectID(objectID), rule.MatchPattern(pattern)).Exist(ctx)
		if err != nil {
			return fmt.Errorf("checking rule pattern: %w", err)
		}
		if exists {
			return domain.ErrRuleExists
		}
		created, err = orm.Rule.Create().SetUserID(userID).SetRuleType(params.Target.Kind).SetObjectID(objectID).SetMatchPattern(pattern).SetMatchType(domain.RuleKindOf(pattern)).Save(ctx)
		if err != nil {
			return fmt.Errorf("creating rule: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Unwrap(), nil
}

// GetRuleByUUID returns a rule only while both it and its target belong to the user.
func (r *RuleRepository) GetRuleByUUID(ctx context.Context, userID int, id uuid.UUID) (*ent.Rule, error) {
	record, err := r.orm.Rule.Query().Where(rule.UserID(userID), rule.UUID(id)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting rule: %w", err)
	}
	if _, err := r.TargetOf(ctx, userID, record); err != nil {
		return nil, err
	}
	return record, nil
}

// UpdateRule changes the pattern, preserving the target and active state.
func (r *RuleRepository) UpdateRule(ctx context.Context, userID int, id uuid.UUID, raw string) (*ent.Rule, error) {
	var updated *ent.Rule
	err := NewTagRepository(r.orm).transaction(ctx, func(orm *ent.Client) error {
		repo := NewRuleRepository(orm)
		record, err := repo.GetRuleByUUID(ctx, userID, id)
		if err != nil {
			return err
		}
		pattern, err := validPattern(raw)
		if err != nil {
			return err
		}
		exists, err := orm.Rule.Query().Where(rule.UserID(userID), rule.RuleTypeEQ(record.RuleType), rule.ObjectID(record.ObjectID), rule.MatchPattern(pattern), rule.IDNEQ(record.ID)).Exist(ctx)
		if err != nil {
			return fmt.Errorf("checking changed rule: %w", err)
		}
		if exists {
			return domain.ErrRuleExists
		}
		updated, err = record.Update().SetMatchPattern(pattern).SetMatchType(domain.RuleKindOf(pattern)).Save(ctx)
		if err != nil {
			return fmt.Errorf("updating rule: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated.Unwrap(), nil
}

// SetRuleActive explicitly pauses or resumes an owned rule.
func (r *RuleRepository) SetRuleActive(ctx context.Context, userID int, id uuid.UUID, active bool) error {
	record, err := r.GetRuleByUUID(ctx, userID, id)
	if err != nil {
		return err
	}
	if _, err := r.orm.Rule.Update().Where(rule.ID(record.ID), rule.UserID(userID)).SetIsActive(active).Save(ctx); err != nil {
		return fmt.Errorf("setting rule state: %w", err)
	}
	return nil
}

// DeleteRule permanently removes an owned rule.
func (r *RuleRepository) DeleteRule(ctx context.Context, userID int, id uuid.UUID) error {
	record, err := r.GetRuleByUUID(ctx, userID, id)
	if err != nil {
		return err
	}
	if _, err := r.orm.Rule.Delete().Where(rule.ID(record.ID), rule.UserID(userID)).Exec(ctx); err != nil {
		return fmt.Errorf("deleting rule: %w", err)
	}
	return nil
}

func (r *RuleRepository) list(ctx context.Context, userID int, where ...predicate.Rule) ([]*ent.Rule, error) {
	catalogIDs, err := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)).IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading rule catalogs: %w", err)
	}
	tagIDs, err := r.orm.Tag.Query().Where(tag.UserID(userID)).IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading rule tags: %w", err)
	}
	rows, err := r.orm.Rule.Query().Where(rule.UserID(userID), rule.Or(rule.And(rule.RuleTypeEQ(domain.RuleTypeCatalog), rule.ObjectIDIn(catalogIDs...)), rule.And(rule.RuleTypeEQ(domain.RuleTypeTag), rule.ObjectIDIn(tagIDs...)))).Where(where...).Order(rule.ByRuleType(), rule.ByObjectID(), rule.ByMatchPattern(), rule.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing rules: %w", err)
	}
	return rows, nil
}

// ListRulesOf returns rules of the user's target, after validating the target itself.
func (r *RuleRepository) ListRulesOf(ctx context.Context, userID int, target domain.RuleTarget) ([]*ent.Rule, error) {
	objectID, err := ruleTargetID(ctx, r.orm, userID, target)
	if err != nil {
		return nil, err
	}
	return r.list(ctx, userID, rule.RuleTypeEQ(target.Kind), rule.ObjectID(objectID))
}

// ListRules returns rules grouped by live target, then pattern.
func (r *RuleRepository) ListRules(ctx context.Context, userID int) ([]*ent.Rule, error) {
	return r.list(ctx, userID)
}

// ListActiveRules returns only the user's active rules with live targets.
func (r *RuleRepository) ListActiveRules(ctx context.Context, userID int) ([]*ent.Rule, error) {
	return r.list(ctx, userID, rule.IsActive(true))
}
