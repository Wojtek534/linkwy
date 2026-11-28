package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Rule puts every link whose site or address matches its pattern into a catalog or under a tag.
type Rule struct {
	ent.Schema
}

// Mixin of the Rule.
func (Rule) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Rule.
func (Rule) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.Enum("rule_type").
			GoType(domain.RuleType("")),
		field.Int("object_id").
			Comment("The catalog or the tag the rule sorts into, as rule_type says.").
			Immutable(),
		field.Enum("match_type").
			GoType(domain.RuleMatchType("")).
			Default(string(domain.RuleMatchTypeDomain)),
		field.String("match_pattern").
			Comment("A pattern on a site, as github.com or amazon.*, or on an address, as github.com/*/issues/*.").
			NotEmpty().
			MaxLen(500),
		field.Bool("is_active").
			Default(true),
	}
}

// Edges of the Rule.
func (Rule) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("rules").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the Rule.
func (Rule) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "is_active", "created_at"),
		index.Fields("user_id", "rule_type", "object_id", "is_active"),
		index.Fields("user_id", "match_type", "is_active"),
	}
}
