package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Hour holds the schema definition for the Hour entity.
type Hour struct {
	ent.Schema
}

// Fields of the Hour.
func (Hour) Fields() []ent.Field {
	return []ent.Field{
		field.Time("hour").
			Unique().
			Comment("The hour timestamp (must be full hour)").
			Immutable(),
		field.Enum("availability").
			Values("available", "not_available", "training_scheduled").
			Default("not_available").
			Comment("Availability status of the hour"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Indexes of the Hour.
func (Hour) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("hour").Unique(),
	}
}
