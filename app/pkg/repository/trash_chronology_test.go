package repository_test

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestTrash_OrdersDeletionInstantsAtNanosecondPrecision(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	summer, winter := time.FixedZone("summer", 2*60*60), time.FixedZone("winter", 60*60)
	first := time.Date(2026, 10, 25, 2, 50, 0, 123456789, summer)
	second := time.Date(2026, 10, 25, 2, 10, 0, 123456789, winter)
	times := []time.Time{
		first, second, second.In(summer), second.In(time.UTC),
		second.In(time.FixedZone("west", -3*60*60-30*60)), second.In(time.FixedZone("east", 5*60*60+45*60)),
		second.Add(time.Nanosecond), second.Add(-time.Nanosecond),
		time.Date(2026, 10, 25, 2, 10, 0, 120000000, winter), time.Date(2026, 10, 25, 2, 10, 0, 0, winter),
		time.Date(2026, 10, 25, 2, 10, 0, 0, winter).Add(-time.Nanosecond), time.Unix(-1, 999999999).In(winter),
	}
	type expected struct {
		id uuid.UUID
		at time.Time
	}
	var want []expected
	for _, at := range times {
		item, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(at).Save(ctx)
		require.NoError(t, err)
		want = append(want, expected{item.UUID, at})
	}
	slices.SortFunc(want, func(a, b expected) int {
		if n := b.at.Compare(a.at); n != 0 {
			return n
		}
		return cmp.Compare(a.id.String(), b.id.String())
	})
	page, err := c.Repository.TrashRepository.ListTrash(ctx, owner.ID, 1)
	require.NoError(t, err)
	require.Len(t, page.Items, len(want))
	for i, item := range page.Items {
		assert.Equal(t, want[i].id, item.UUID, "row %d: compare instants, then UUID", i)
	}
}

func TestTrash_RetentionComparesInstantsAndExactCutoff(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	summer, winter := time.FixedZone("summer", 2*60*60), time.FixedZone("winter", 60*60)
	cutoff := time.Date(2026, 10, 25, 3, 0, 0, 123456789, winter)
	for _, tt := range []struct {
		name    string
		at      time.Time
		expired bool
	}{
		{"expired across offsets", time.Date(2026, 10, 25, 3, 30, 0, 0, summer), true},
		{"one nanosecond before", cutoff.Add(-time.Nanosecond).In(summer), true},
		{"exact cutoff at another offset", cutoff.In(summer), true},
		{"one nanosecond after", cutoff.Add(time.Nanosecond).In(time.UTC), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			item, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(tt.at).Save(ctx)
			require.NoError(t, err)
			require.NoError(t, c.Repository.TrashRepository.EmptyOlderThan(ctx, cutoff))
			assert.Equal(t, !tt.expired, c.ORM.Document.Query().Where(document.ID(item.ID)).ExistX(ctx))
		})
	}
}

func TestTrash_RetentionAcrossOffsetsForEveryKind(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	cutoff := time.Date(2026, 10, 25, 3, 0, 0, 123456789, time.FixedZone("winter", 60*60))
	old := cutoff.Add(-time.Nanosecond).In(time.FixedZone("summer", 2*60*60))
	targets := map[domain.TrashKind]uuid.UUID{}
	for _, kind := range domain.TrashKinds {
		var id uuid.UUID
		switch kind {
		case domain.TrashKindLink, domain.TrashKindNote:
			item, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentType(kind)).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(old).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		case domain.TrashKindCatalog:
			item, err := c.ORM.Catalog.Create().SetUserID(owner.ID).SetName("Expired").SetCatalogState(domain.CatalogStateDeleted).SetDeletedAt(old).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		case domain.TrashKindWorkpod:
			item, err := c.ORM.Workpod.Create().SetUserID(owner.ID).SetWorkpodState(domain.WorkpodStateDeleted).SetDeletedAt(old).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		case domain.TrashKindWorkspace:
			item, err := c.ORM.Workspace.Create().SetUserID(owner.ID).SetWorkspaceState(domain.WorkspaceStateDeleted).SetDeletedAt(old).Save(ctx)
			require.NoError(t, err)
			id = item.UUID
		}
		targets[kind] = id
	}
	require.NoError(t, c.Repository.TrashRepository.EmptyOlderThan(ctx, cutoff))
	for kind, id := range targets {
		_, err := c.Repository.TrashRepository.GetDeleted(ctx, owner.ID, kind, id)
		assert.True(t, ent.IsNotFound(err), "%s must expire by instant: %v", kind, err)
	}
}
