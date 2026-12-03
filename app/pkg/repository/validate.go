package repository

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

// rules checks what a repository is asked to write; it is safe for every request at once.
var rules = validator.New(validator.WithRequiredStructEnabled())

// validate checks params by its struct's own rules, before anything is written.
func validate(params any) error {
	if err := rules.Struct(params); err != nil {
		return fmt.Errorf("checking %T: %w", params, err)
	}
	return nil
}
