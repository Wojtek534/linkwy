package repository_test

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

func TestTrash_MixedPaginationClampsIntegerBoundaries(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	r := c.Repository.TrashRepository
	empty, err := r.ListTrash(ctx, owner.ID, math.MaxInt)
	require.NoError(t, err)
	assert.Equal(t, 1, empty.Page)
	assert.Empty(t, empty.Items)
	day := time.Now().UTC()
	var ids []uuid.UUID
	for i := range 106 {
		var id uuid.UUID
		switch i % 5 {
		case 0, 1:
			kind := domain.DocumentTypeLink
			if i%5 == 1 {
				kind = domain.DocumentTypeNote
			}
			item, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(kind).SetTitle(fmt.Sprintf("Item %03d", i)).SetContent("Unneeded full note body").SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(day).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		case 2:
			item, err := c.ORM.Catalog.Create().SetUserID(owner.ID).SetName("Catalog").SetCatalogState(domain.CatalogStateDeleted).SetDeletedAt(day).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		case 3:
			item, err := c.ORM.Workpod.Create().SetUserID(owner.ID).SetName("Pod").SetWorkpodState(domain.WorkpodStateDeleted).SetDeletedAt(day).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		case 4:
			item, err := c.ORM.Workspace.Create().SetUserID(owner.ID).SetName("Board").SetWorkspaceState(domain.WorkspaceStateDeleted).SetDeletedAt(day).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		}
		ids = append(ids, id)
	}
	for _, tt := range []struct {
		name                    string
		page, wantPage, wantLen int
	}{{"negative", -1, 1, 50}, {"first", 1, 1, 50}, {"middle", 2, 2, 50}, {"last", 3, 3, 6}, {"out of range", 4, 3, 6}, {"integer limit", math.MaxInt, 3, 6}} {
		t.Run(tt.name, func(t *testing.T) {
			page, err := r.ListTrash(ctx, owner.ID, tt.page)
			require.NoError(t, err)
			assert.Equal(t, 106, page.Total)
			assert.Equal(t, tt.wantPage, page.Page)
			assert.Len(t, page.Items, tt.wantLen)
		})
	}
	driver := &countedTagDriver{Driver: entsql.OpenDB(dialect.SQLite, c.Database.DB)}
	bounded := repository.NewTrashRepository(ent.NewClient(ent.Driver(driver)))
	_, err = bounded.ListTrash(ctx, owner.ID, 2)
	require.NoError(t, err)
	assert.Equal(t, 1, driver.calls, "one bounded statement supplies count and rows from the same snapshot")
	var got []uuid.UUID
	for page := 1; page <= 3; page++ {
		result, err := r.ListTrash(ctx, owner.ID, page)
		require.NoError(t, err)
		for _, item := range result.Items {
			got = append(got, item.UUID)
		}
	}
	assert.ElementsMatch(t, ids, got)
	for i := 1; i < len(got); i++ {
		assert.Less(t, got[i-1].String(), got[i].String(), "equal deletion instants use UUID order")
	}
	foreign, err := r.ListTrash(ctx, other.ID, 1)
	require.NoError(t, err)
	assert.Zero(t, foreign.Total)
	require.NoError(t, r.EmptyOlderThan(ctx, day))
	cleared, err := r.ListTrash(ctx, owner.ID, 1)
	require.NoError(t, err)
	assert.Zero(t, cleared.Total)
}

func TestWorkspace_PreviewQueriesAreBounded(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Preview", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = c.Repository.WorkpodRepository.AddHeader(ctx, owner.ID, pod.UUID, domain.HeaderParams{Title: "Header"})
	require.NoError(t, err)
	for i := range 12 {
		note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: fmt.Sprintf("Note %d", i)})
		require.NoError(t, err)
		require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner.ID, pod.UUID, []uuid.UUID{note.UUID}))
	}
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Board", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkspaceRepository.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	require.NoError(t, c.Repository.WorkspaceRepository.UpdateCard(ctx, owner.ID, board.UUID, pod.UUID, domain.CardParams{Size: domain.WorkpodSizeHalf, Limit: domain.WorkpodDocumentLimit("1"), Color: domain.ColorBlue}))
	loaded := 0
	c.ORM.Document.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			value, err := next.Query(ctx, q)
			if docs, ok := value.([]*ent.Document); ok {
				loaded += len(docs)
			}
			return value, err
		})
	}))
	cards, err := c.Repository.WorkspaceRepository.GetBoard(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	require.Len(t, cards, 1)
	assert.Equal(t, 1, loaded)
	assert.Equal(t, 12, cards[0].More)
	require.Len(t, cards[0].Lines, 1)
	assert.Equal(t, domain.DocumentTypeHeader, cards[0].Lines[0].Edges.Document.DocumentType)
	loaded = 0
	_, err = c.Repository.WorkspaceRepository.ListCards(ctx, owner.ID, board.UUID)
	require.NoError(t, err)
	choices, err := c.Repository.WorkpodRepository.WorkpodChoices(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, choices, 1)
	assert.Equal(t, [2]string{pod.Name, string(pod.Color)}, [2]string{choices[0].Name, string(choices[0].Color)}, "a picker's choice carries its name and colour")
	require.NoError(t, c.Repository.WorkspaceRepository.OrderCards(ctx, owner.ID, board.UUID, []uuid.UUID{pod.UUID}))
	assert.Zero(t, loaded, "settings, order and picker reads must not fetch previews")
}

func TestPins_StateOmitsBodiesAndDashboardLoadsEight(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	var ids []uuid.UUID
	for i := range 14 {
		note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: fmt.Sprintf("Pinned %d", i), Content: "A retained note body"})
		require.NoError(t, err)
		require.NoError(t, c.Repository.PinRepository.Pin(ctx, owner.ID, domain.PinTypeNote, note.UUID))
		ids = append(ids, note.UUID)
	}
	loaded := 0
	c.ORM.Document.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			value, err := next.Query(ctx, q)
			if docs, ok := value.([]*ent.Document); ok {
				loaded += len(docs)
			}
			return value, err
		})
	}))
	states, err := c.Repository.PinRepository.PinStates(ctx, owner.ID)
	require.NoError(t, err)
	assert.Len(t, states[domain.PinTypeNote], 14)
	assert.Zero(t, loaded)
	docs, err := c.Repository.PinRepository.PinnedDocuments(ctx, owner.ID, domain.PinTypeNote, 8)
	require.NoError(t, err)
	require.Len(t, docs, 8)
	assert.Equal(t, 8, loaded)
	for i, doc := range docs {
		assert.Equal(t, ids[i], doc.UUID)
	}
}
