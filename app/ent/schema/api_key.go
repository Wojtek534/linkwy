package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// APIKey is a token for the API: one a user made in Settings, or the one a browser extension was given when it
// was allowed.
type APIKey struct {
	ent.Schema
}

// Fields of the APIKey.
func (APIKey) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.String("name").
			NotEmpty().
			MaxLen(100),
		field.Enum("kind").
			GoType(domain.APIKeyKind("")).
			Default(string(domain.APIKeyKindStandard)),
		field.String("token_hash").
			Comment("The SHA-256 hash of the token; the token itself is shown once and never stored.").
			Sensitive().
			NotEmpty().
			MaxLen(64).
			Unique(),
		field.String("token_prefix").
			Comment("The token's first characters, by which its owner tells one key from another.").
			MaxLen(8),
		field.Strings("scopes").
			Comment("What the key may do, as scopes like notes:read."),
		field.Enum("status").
			GoType(domain.APIKeyStatus("")).
			Default(string(domain.APIKeyStatusActive)),
		field.Time("expires_at").
			Comment("Empty for a key that does not expire.").
			Optional().
			Nillable(),
		field.Time("last_used_at").
			Optional().
			Nillable(),
		field.String("last_used_ip").
			Optional().
			MaxLen(45),
		field.Time("revoked_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Immutable().
			Default(utcNow),
	}
}

// Edges of the APIKey.
func (APIKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("api_keys").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the APIKey.
func (APIKey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("token_prefix"),
		index.Fields("user_id", "status"),
		index.Fields("expires_at"),
	}
}
