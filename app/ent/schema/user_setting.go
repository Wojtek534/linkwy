package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// UserSetting holds a user's switches and keys: what Linkwy may call out for, and on the desktop where its backups
// go and whether it starts with the computer.
type UserSetting struct {
	ent.Schema
}

// Mixin of the UserSetting.
func (UserSetting) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the UserSetting.
func (UserSetting) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id").
			Immutable(),
		field.Bytes("safe_browsing_key").
			Comment("The user's own Safe Browsing key, encrypted with the key kept beside the database.").
			Sensitive().
			Optional(),
		field.Bool("use_icon_service").
			Comment("Whether an icon may be asked of Google's icon service where a site gives none.").
			Default(false),
		field.Bool("check_updates").
			Comment("Desktop: whether Linkwy looks for a new release once a day.").
			Default(false),
		field.String("backup_dir").
			Comment("Desktop: the folder the daily backup is written into; empty writes none.").
			Optional().
			MaxLen(1024),
		field.Bool("start_at_login").
			Comment("Desktop: whether Linkwy starts when the user signs in to the computer.").
			Default(false),
	}
}

// Edges of the UserSetting.
func (UserSetting) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("setting").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}
