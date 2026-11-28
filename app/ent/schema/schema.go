// Package schema holds Linkwy's data model: one hand-written file for each entity, from which Ent generates its code
// and the migrations are written.
package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// The longest values the model's shared fields take.
const (
	maxNameLen   = 150
	maxIconLen   = 100
	maxDomainLen = 255
)

// utcNow returns the present time in UTC, the zone every time is stored in.
func utcNow() time.Time {
	return time.Now().UTC()
}

// uuidField returns the identifier an object carries outside the database: in an address, an API answer, an archive.
func uuidField() ent.Field {
	return field.UUID("uuid", uuid.UUID{}).
		Default(domain.NewUUID).
		Immutable().
		Unique()
}

// iconField returns the icon an object carries beside its colour: a name from an icon pack, or an emoji.
func iconField() ent.Field {
	return field.String("icon").
		Optional().
		MaxLen(maxIconLen)
}

// colorField returns the colour an object carries, one of the thirteen.
func colorField() ent.Field {
	return field.Enum("color").
		GoType(domain.Color("")).
		Optional()
}

// deletedAtField returns the day an object was put in the Trash, which the daily emptying reads.
func deletedAtField() ent.Field {
	return field.Time("deleted_at").
		Optional().
		Nillable()
}

// TimeMixin gives an entity the time it was made and the time it last changed.
type TimeMixin struct {
	mixin.Schema
}

// Fields of the TimeMixin.
func (TimeMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").
			Immutable().
			Default(utcNow),
		field.Time("updated_at").
			Default(utcNow).
			UpdateDefault(utcNow),
	}
}

// cascade makes the rows at an edge's far end go with the row they hang on, as a link's places do with the link.
func cascade() *entsql.Annotation {
	return entsql.OnDelete(entsql.Cascade)
}
