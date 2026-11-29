package webcomponents

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkpodCard_PutsEachLineUnderTheLastHeader(t *testing.T) {
	card := NewWorkpodCard("focus", "Focus", "/workpod/1")
	assert.False(t, card.Lines(), "a new card holds a line")
	assert.NotEmpty(t, card.Empty)

	card.AddLine(WorkpodLine{ID: "0", Type: ItemLink, Name: "Before any header"}).
		AddGroup("Fantasy", "text").AddLine(WorkpodLine{ID: "1", Type: ItemLink}).AddLine(WorkpodLine{ID: "2", Type: ItemNote}).
		AddGroup("Empty", "")
	require.Len(t, card.Groups, 3)
	assert.Empty(t, card.Groups[0].Label, "the lines before any header stand under one")
	assert.Len(t, card.Groups[0].Lines, 1)
	assert.Len(t, card.Groups[1].Lines, 2)
	assert.Empty(t, card.Groups[2].Lines)
	assert.True(t, card.Lines())
	assert.Equal(t, [2]string{"link", "note"}, [2]string{card.Groups[1].Lines[0].Drawing(), card.Groups[1].Lines[1].Drawing()})
	assert.Equal(t, "focus-title", card.TitleID())

	card.WithColor("blue").WithCount("3 documents").WithMeta("3 documents | 0 tags", "1 May 2026").AsPinned().AsFull().WithEmpty("Nothing.")
	assert.Equal(t, [4]string{"blue", "3 documents", "3 documents | 0 tags", "1 May 2026"}, [4]string{card.Color, card.Count, card.Meta, card.Date})
	assert.True(t, card.Pinned)
	assert.True(t, card.Full)
}

func TestWorkspaceBoard_SetsItsCardsForm(t *testing.T) {
	first := NewWorkpodCard("a", "Inbox", "/workpod/a")
	board := NewWorkspaceBoard("board", "Work's workpods").Add(first)
	assert.False(t, first.Row)
	assert.False(t, first.Handle)

	board.WithOrder("board-order", "/workspace/1/order", "token")
	second := NewWorkpodCard("b", "Launch", "/workpod/b")
	board.Add(second)
	assert.True(t, first.Handle, "arranging leaves a card without its handle")
	assert.True(t, second.Handle, "a card added to an arranged board has no handle")
	assert.Equal(t, TableOrder{ID: "board-order", Action: "/workspace/1/order", CSRF: "token"}, *board.Order)

	row := NewWorkpodCard("c", "Agents", "/workpod/c")
	list := NewWorkpodList("workpods", "All workpods").Add(row)
	assert.True(t, list.List)
	assert.True(t, row.Row)
	assert.Nil(t, list.Order)
}
