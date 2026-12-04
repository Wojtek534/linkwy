package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// RuleRepository stores only the requesting user's rules and validates their targets.
type RuleRepository interface {
	CreateRule(context.Context, int, domain.RuleParams) (*ent.Rule, error)
	UpdateRule(context.Context, int, uuid.UUID, string) (*ent.Rule, error)
	GetRuleByUUID(context.Context, int, uuid.UUID) (*ent.Rule, error)
	SetRuleActive(context.Context, int, uuid.UUID, bool) error
	DeleteRule(context.Context, int, uuid.UUID) error
	ListRulesOf(context.Context, int, domain.RuleTarget) ([]*ent.Rule, error)
	ListRules(context.Context, int) ([]*ent.Rule, error)
	ListActiveRules(context.Context, int) ([]*ent.Rule, error)
	TargetOf(context.Context, int, *ent.Rule) (domain.RuleTarget, error)
}
