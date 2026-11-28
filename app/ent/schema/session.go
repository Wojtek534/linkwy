package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Session is a browser's session on a server. It is kept here and not in the cookie, so the server can end it and
// time it; the cookie carries a random identifier and this row holds only its hash.
type Session struct {
	ent.Schema
}

// Fields of the Session.
func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.String("token_hash").
			Comment("The SHA-256 hash of the cookie's identifier; the identifier itself is never stored.").
			Sensitive().
			NotEmpty().
			MaxLen(64).
			Unique(),
		field.Int("user_id").
			Comment("Empty until the browser signs in.").
			Optional().
			Nillable(),
		field.Bytes("data").
			Comment("What the session carries between requests, encoded by the session store.").
			Sensitive().
			Optional(),
		field.Time("created_at").
			Immutable().
			Default(utcNow),
		field.Time("last_used_at").
			Default(utcNow),
		field.Time("last_sign_in_at").
			Comment("The last time the password was given, which a guarded action asks to be recent.").
			Optional().
			Nillable(),
	}
}

// Edges of the Session.
func (Session) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("sessions").
			Field("user_id").
			Unique(),
	}
}

// Indexes of the Session.
func (Session) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("last_used_at"),
	}
}
