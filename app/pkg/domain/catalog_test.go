package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCatalogMoveFits_KeepsFiveLevels(t *testing.T) {
	for _, tt := range []struct {
		name          string
		level, height int
		want          bool
	}{
		{"root", 0, 0, true}, {"fifth", 4, 0, true}, {"sixth", 5, 0, false},
		{"whole tree", 0, 4, true}, {"subtree too deep", 1, 4, false}, {"negative level", -1, 0, false}, {"negative height", 0, -1, false},
	} {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, CatalogMoveFits(tt.level, tt.height)) })
	}
}
