package repository_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Real rows prove independent card configuration, limits, persistent ordering and ownership.
func TestWorkspace_BoardsAndCards(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.WorkspaceRepository
	board, err := r.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Work", Color: domain.ColorBlue})
	require.NoError(t, err)
	second, err := r.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Second", Color: domain.ColorTeal})
	require.NoError(t, err)
	foreign, err := r.CreateWorkspace(ctx, other.ID, domain.WorkspaceParams{Name: "Private", Color: domain.ColorRed})
	require.NoError(t, err)
	var pods []*ent.Workpod
	for _, name := range []string{"A", "B", "C"} {
		pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: name, Color: domain.ColorBlue})
		require.NoError(t, err)
		pods = append(pods, pod)
		require.NoError(t, r.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	}
	for i := range 5 {
		doc, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetTitle(strings.Repeat("x", i+1)).Save(ctx)
		require.NoError(t, err)
		require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner.ID, pods[0].UUID, []uuid.UUID{doc.UUID}))
	}
	require.NoError(t, r.UpdateCard(ctx, owner.ID, board.UUID, pods[0].UUID, domain.CardParams{Size: domain.WorkpodSizeThird, Limit: domain.WorkpodDocumentLimit3, Color: domain.ColorGreen}))
	cards, err := r.GetBoard(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	require.Len(t, cards, 3)
	assert.Len(t, cards[0].Lines, 3)
	assert.Equal(t, 2, cards[0].More)
	assert.Equal(t, 5, cards[0].Total)
	require.NoError(t, r.AddCard(ctx, owner.ID, second.UUID, pods[0].UUID))
	require.Error(t, r.AddCard(ctx, owner.ID, board.UUID, pods[0].UUID))
	elsewhere, err := r.GetBoard(ctx, owner.ID, second.UUID)
	require.NoError(t, err)
	require.Len(t, elsewhere, 1)
	assert.Equal(t, domain.WorkpodSizeHalf, elsewhere[0].Card.WorkpodSize)
	assert.Len(t, elsewhere[0].Lines, 5)
	order := []uuid.UUID{pods[2].UUID, pods[0].UUID, pods[1].UUID}
	require.NoError(t, r.OrderCards(ctx, owner.ID, board.UUID, order))
	cards, err = r.GetBoard(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	for i, card := range cards {
		assert.Equal(t, order[i], card.Card.Edges.Workpod.UUID)
	}
	require.Error(t, r.OrderCards(ctx, owner.ID, board.UUID, []uuid.UUID{pods[0].UUID, pods[0].UUID, pods[2].UUID}))
	require.Error(t, r.OrderCards(ctx, owner.ID, board.UUID, order[:2]))
	require.NoError(t, r.OrderWorkspaces(ctx, owner.ID, []uuid.UUID{second.UUID, board.UUID}))
	listed, err := c.Repository.PlaceRepository.ListWorkspaces(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, second.UUID, listed[0].UUID)
	_, err = r.GetBoard(ctx, other.ID, board.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.UpdateWorkspace(ctx, other.ID, board.UUID, domain.WorkspaceParams{Name: "Stolen", Color: domain.ColorGray})
	assert.True(t, ent.IsNotFound(err))
	_, err = r.GetWorkspaceByUUID(ctx, other.ID, board.UUID)
	assert.True(t, ent.IsNotFound(err))
	for _, err := range []error{r.MarkWorkspaceDeleted(ctx, other.ID, board.UUID), r.AddCard(ctx, other.ID, board.UUID, pods[0].UUID), r.AddCard(ctx, other.ID, foreign.UUID, pods[0].UUID), r.UpdateCard(ctx, other.ID, board.UUID, pods[0].UUID, domain.CardParams{}), r.RemoveCard(ctx, other.ID, board.UUID, pods[0].UUID), r.OrderCards(ctx, other.ID, board.UUID, nil), r.OrderWorkspaces(ctx, other.ID, []uuid.UUID{board.UUID})} {
		assert.True(t, ent.IsNotFound(err), "%v", err)
	}
	require.NoError(t, r.RemoveCard(ctx, owner.ID, board.UUID, pods[0].UUID))
	_, err = c.Repository.PlaceRepository.GetWorkpodByUUID(ctx, owner.ID, pods[0].UUID)
	require.NoError(t, err)
	require.NoError(t, r.CreateWorkpodCard(ctx, owner.ID, board.UUID, domain.WorkpodParams{Name: "Created here", Color: domain.ColorTeal}))
	require.NoError(t, r.MarkWorkspaceDeleted(ctx, owner.ID, board.UUID))
	_, err = r.GetBoard(ctx, owner.ID, board.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = c.Repository.PlaceRepository.GetWorkpodByUUID(ctx, owner.ID, pods[1].UUID)
	require.NoError(t, err)
}

// A header is a preview line, so it consumes the limit even when all remaining lines are links or notes.
func TestWorkspace_HeaderFirstPreview(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, r := t.Context(), c.Repository.WorkspaceRepository
	board, err := r.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Board", Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	header, err := c.Repository.WorkpodRepository.AddHeader(ctx, owner.ID, pod.UUID, domain.HeaderParams{Title: "First header"})
	require.NoError(t, err)
	doc, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetTitle("Later link").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner.ID, pod.UUID, []uuid.UUID{doc.UUID}))
	require.NoError(t, r.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	require.NoError(t, r.UpdateCard(ctx, owner.ID, board.UUID, pod.UUID, domain.CardParams{Size: domain.WorkpodSizeHalf, Limit: domain.WorkpodDocumentLimit1, Color: domain.ColorBlue}))
	cards, err := r.GetBoard(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	require.Len(t, cards, 1)
	require.Len(t, cards[0].Lines, 1)
	assert.Equal(t, header.UUID, cards[0].Lines[0].Edges.Document.UUID)
	assert.Equal(t, 1, cards[0].More)
}

func TestWorkspace_Validation(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, r := t.Context(), c.Repository.WorkspaceRepository
	for _, params := range []domain.WorkspaceParams{{Name: " ", Color: domain.ColorBlue}, {Name: strings.Repeat("é", 76), Color: domain.ColorBlue}, {Name: "Name", Color: "invalid"}} {
		_, err := r.CreateWorkspace(ctx, owner.ID, params)
		require.Error(t, err)
	}
	board, err := r.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: strings.Repeat("é", 75), Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, r.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	for _, params := range []domain.CardParams{{Size: "invalid", Limit: domain.WorkpodDocumentLimit1, Color: domain.ColorBlue}, {Size: domain.WorkpodSizeHalf, Limit: "0", Color: domain.ColorBlue}, {Size: domain.WorkpodSizeHalf, Limit: domain.WorkpodDocumentLimit1, Color: "invalid"}} {
		require.Error(t, r.UpdateCard(ctx, owner.ID, board.UUID, pod.UUID, params))
	}
}

func TestWorkspace_PreviewAndCountUseOneSnapshot(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Concurrent", Color: domain.ColorBlue})
	require.NoError(t, err)
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Concurrent", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkspaceRepository.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Added while reading"})
	require.NoError(t, err)
	added := false
	c.ORM.DocumentToWorkpod.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			value, err := next.Query(ctx, q)
			if _, isCount := value.(int); isCount && !added && err == nil {
				added = true
				require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner.ID, pod.UUID, []uuid.UUID{note.UUID}))
			}
			return value, err
		})
	}))
	cards, err := c.Repository.WorkspaceRepository.GetBoard(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	require.True(t, added)
	require.Len(t, cards, 1)
	assert.Equal(t, len(cards[0].Lines), cards[0].Total, "unlimited preview and total must agree despite the interleaved insert")
	assert.Zero(t, cards[0].More)
	again, err := c.Repository.WorkspaceRepository.GetBoard(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	require.Len(t, again, 1)
	assert.Equal(t, 1, again[0].Total)
}
