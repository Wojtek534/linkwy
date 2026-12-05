package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCSVCell_QuotesFormulaStarts(t *testing.T) {
	for _, text := range []string{"=1+1", "+SUM(A1)", "-1", "@lookup", "\tcell", "\rcell"} {
		t.Run(text, func(t *testing.T) { assert.Equal(t, "'"+text, CSVCell(text)) })
	}
	assert.Equal(t, "normal", CSVCell("normal"))
	assert.Empty(t, CSVCell(""))
}

func TestNoteFileName_PortableAndUnique(t *testing.T) {
	taken := map[string]bool{}
	first := NoteFileName("CON / name: ", taken)
	second := NoteFileName("CON / name: ", taken)
	assert.NotEqual(t, first, second)
	assert.NotContains(t, first, "/")
	assert.NotContains(t, first, ":")
	assert.True(t, strings.HasSuffix(first, ".md"))
	assert.NotEqual(t, NoteFileName("A", taken), NoteFileName("a", taken))
}
