package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// User is an account: the one local user of the desktop, or a person who signs in on a server.
type User struct {
	ent.Schema
}

// Mixin of the User.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.String("name").
			Optional().
			MaxLen(100),
		field.String("email").
			NotEmpty().
			MaxLen(254).
			Unique(),
		field.String("password").
			Comment("The Argon2id hash; empty for the desktop's local user, who never signs in.").
			Sensitive().
			Optional(),
		field.Enum("user_role").
			GoType(domain.UserRole("")).
			Default(string(domain.UserRoleUser)),
		field.Bool("is_active").
			Default(true),
		field.Bool("must_change_password").
			Comment("Set with a temporary password the admin gave; cleared when the user sets their own.").
			Default(false),
		field.Int("failed_sign_ins").
			Comment("Failed sign-ins in a row, which the throttle reads.").
			Default(0).
			NonNegative(),
		field.Time("last_failed_sign_in_at").
			Optional().
			Nillable(),
		field.Bytes("second_factor_secret").
			Comment("The authenticator app's secret, encrypted with the key kept beside the database.").
			Sensitive().
			Optional(),
		field.Time("second_factor_confirmed_at").
			Comment("The day the second factor was turned on; empty while the account has none.").
			Optional().
			Nillable(),
		field.Bool("must_enrol_factor").
			Comment("An administrator reset the authenticator; require enrolment even for a member.").
			Default(false),
		field.Int64("second_factor_last_step").
			Comment("Last accepted authenticator time step, to prevent replay.").
			Default(-1),
		field.Bool("is_first_login").
			Comment("True until the first-run creator has been shown.").
			Default(true),
		field.Bool("is_using_extension").
			Default(false),
		field.Time("last_login").
			Optional().
			Nillable(),
		field.Time("scheduled_deletion_at").
			Comment("The day after which the daily job deactivates the account.").
			Optional().
			Nillable(),
		field.Time("deactivated_at").
			Comment("The day the account was deactivated; its data is emptied 30 days later.").
			Optional().
			Nillable(),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("dashboard", UserDashboard.Type).
			Unique(),
		edge.To("appearance", UserAppearance.Type).
			Unique(),
		edge.To("setting", UserSetting.Type).
			Unique(),
		edge.To("sessions", Session.Type),
		edge.To("recovery_codes", RecoveryCode.Type),
		edge.To("api_keys", APIKey.Type),
		edge.To("documents", Document.Type),
		edge.To("catalogs", Catalog.Type),
		edge.To("tags", Tag.Type),
		edge.To("workspaces", Workspace.Type),
		edge.To("workpods", Workpod.Type),
		edge.To("rules", Rule.Type),
		edge.To("pins", Pin.Type),
		edge.To("attachments", Attachment.Type),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("is_active", "scheduled_deletion_at"),
		index.Fields("is_active", "deactivated_at"),
	}
}
