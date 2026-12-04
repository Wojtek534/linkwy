package repository

import (
	"database/sql/driver"

	"modernc.org/sqlite"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Register before opening connections. SQLite lower() is ASCII-only; both search surfaces and name ranking
// use the same Unicode simple folding as the final Go ordering.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("linkwy_contains_fold", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		text, _ := args[0].(string)
		term, _ := args[1].(string)
		if domain.SearchContains(text, term) {
			return int64(1), nil
		}
		return int64(0), nil
	})
}
