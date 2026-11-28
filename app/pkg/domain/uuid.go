package domain

import "github.com/google/uuid"

// NewUUID returns a new version 7 UUID, the identifier an object carries outside the database.
// It panics when the system's random source fails, since no identifier made without it can be trusted.
func NewUUID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}
