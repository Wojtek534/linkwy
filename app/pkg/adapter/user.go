package adapter

import "context"

// UserRepository manages the requesting user's first-run flag.
type UserRepository interface {
	NeedsFirstRun(context.Context, int) (bool, error)
	EndFirstRun(context.Context, int) error
}
