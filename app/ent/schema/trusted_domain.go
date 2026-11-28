package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TrustedDomain is one change to the list of trusted sites built into the program: a site added to it, or one
// taken out of it. The list itself is a file and never stands here.
type TrustedDomain struct {
	ent.Schema
}

// Mixin of the TrustedDomain.
func (TrustedDomain) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the TrustedDomain.
func (TrustedDomain) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.String("domain").
			Comment("The site's name, as google.com.").
			NotEmpty().
			MaxLen(maxDomainLen).
			Unique(),
		field.Enum("source").
			GoType(domain.TrustedDomainSource("")).
			Default(string(domain.TrustedDomainSourceManual)),
		field.Enum("trust_level").
			GoType(domain.TrustedDomainTrustLevel("")).
			Default(string(domain.TrustedDomainTrustLevelVerified)),
		field.Enum("domain_state").
			Comment("Active adds the site to the built-in list; deleted takes it out of it.").
			GoType(domain.TrustedDomainState("")).
			Default(string(domain.TrustedDomainStateActive)),
		field.Time("last_verified_at").
			Optional().
			Nillable(),
	}
}

// Indexes of the TrustedDomain.
func (TrustedDomain) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("domain_state"),
	}
}
