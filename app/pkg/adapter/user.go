package adapter

import "context"

// UserRepository manages the requesting user's first-run flag.
type UserRepository interface {
	ProfileName(context.Context, int) (string, error)
	SetProfileName(context.Context, int, string) error
	NeedsFirstRun(context.Context, int) (bool, error)
	EndFirstRun(context.Context, int) error
}
