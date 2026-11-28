package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchRowID_KeepsKindsApart(t *testing.T) {
	tests := []struct {
		name string
		kind SearchKind
		id   int
		want int64
	}{
		{name: "a document", kind: SearchKindDocument, id: 7, want: 29},
		{name: "a catalog of the same number", kind: SearchKindCatalog, id: 7, want: 30},
		{name: "a workpod of the same number", kind: SearchKindWorkpod, id: 7, want: 31},
		{name: "the next document", kind: SearchKindDocument, id: 8, want: 33},
		{name: "a kind the index does not hold", kind: "tag", id: 7, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SearchRowID(tt.kind, tt.id))
		})
	}
}

func TestNewUUID_IsVersionSeven(t *testing.T) {
	first, second := NewUUID(), NewUUID()
	assert.Equal(t, 7, int(first.Version()))
	assert.NotEqual(t, first, second)
}
