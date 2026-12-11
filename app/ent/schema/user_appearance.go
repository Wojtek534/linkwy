package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// UserAppearance is how a user made Linkwy look: the mode, the theme, the quick settings laid over it, the CSS
// snippets switched on, the icon pack and how a note is displayed.
type UserAppearance struct {
	ent.Schema
}

// Mixin of the UserAppearance.
func (UserAppearance) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the UserAppearance.
func (UserAppearance) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id").
			Immutable(),
		field.Enum("mode").
			GoType(domain.AppearanceMode("")).
			Default(string(domain.AppearanceModeSystem)),
		field.String("theme").
			Comment("The theme's name, which is its folder's.").
			Default(domain.DefaultTheme).
			NotEmpty().
			MaxLen(maxNameLen),
		field.String("accent_color").
			Comment("A quick setting: the accent, as a CSS colour; empty leaves the theme's own.").
			Optional().
			MaxLen(32),
		field.String("font_interface").
			Optional().
			MaxLen(maxNameLen),
		field.String("font_text").
			Optional().
			MaxLen(maxNameLen),
		field.String("font_monospace").
			Optional().
			MaxLen(maxNameLen),
		field.Int("font_size").
			Comment("A quick setting: the base size in pixels; empty leaves the theme's own.").
			Optional().
			Nillable().
			Positive(),
		field.Strings("snippets").
			Comment("The CSS snippets switched on, by file name, in the order they load.").
			Optional(),
		field.String("icon_pack").
			Default(domain.DefaultIconPack).
			NotEmpty().
			MaxLen(maxNameLen),
		field.Enum("note_width").
			GoType(domain.NoteWidth("")).
			Comment("A note display setting: the column's width; empty is Normal.").
			Optional(),
		field.Enum("note_spacing").
			GoType(domain.NoteSpacing("")).
			Comment("A note display setting: the line spacing; empty is Normal.").
			Optional(),
		field.Enum("note_headings").
			GoType(domain.NoteHeadings("")).
			Comment("A note display setting: the headings' size; empty is Normal.").
			Optional(),
		field.Enum("note_code").
			GoType(domain.NoteCode("")).
			Comment("A note display setting: the code blocks' style; empty is Framed.").
			Optional(),
	}
}

// Edges of the UserAppearance.
func (UserAppearance) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("appearance").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}
