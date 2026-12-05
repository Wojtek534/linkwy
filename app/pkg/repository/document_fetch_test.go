package repository_test

import (
	"context"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

func TestDocumentRepository_SetFetched_ConcurrentDeleteOrEdit(t *testing.T) {
	for _, tt := range []struct {
		name       string
		deleted    bool
		clearWords bool
	}{{name: "deleted between read and write", deleted: true}, {name: "edited between read and write"}, {name: "user clears words between read and write", clearWords: true}} {
		t.Run(tt.name, func(t *testing.T) {
			c, owner, _ := twoUsers(t)
			ctx := t.Context()
			original, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://fetch-race.invalid/"})
			require.NoError(t, err)
			// This client's hook runs after SetFetched has read the live row, before its SQL UPDATE.
			orm := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, c.Database.DB)))
			interleaved := false
			var before *ent.Document
			orm.Document.Use(func(next ent.Mutator) ent.Mutator {
				return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
					if m.Op().Is(ent.OpUpdate|ent.OpUpdateOne) && !interleaved {
						interleaved = true
						if tt.deleted {
							_, err := c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{original.UUID})
							require.NoError(t, err)
						} else {
							words := domain.LinkUpdateParams{Title: "User title", Description: "User description"}
							if tt.clearWords {
								words = domain.LinkUpdateParams{}
							}
							_, err := c.Repository.DocumentRepository.UpdateLink(ctx, owner.ID, original.UUID, words)
							require.NoError(t, err)
						}
						before = c.ORM.Document.GetX(ctx, original.ID)
					}
					return next.Mutate(ctx, m)
				})
			})
			r := repository.NewDocumentRepository(orm)
			err = r.SetFetched(ctx, owner.ID, original.UUID, domain.LinkFacts{Title: "Fetched title", Description: "Fetched description", Heading: "Fetched heading"})
			require.True(t, interleaved, "the concurrent change must run between the read and SQL write")
			after := c.ORM.Document.GetX(ctx, original.ID)
			if tt.deleted {
				assert.True(t, ent.IsNotFound(err), "the conditional write must report the lost live row: %v", err)
				assert.EqualExportedValues(t, before, after, "a deleted row must receive no fetched metadata, state or timestamp writes")
			} else {
				require.NoError(t, err)
				assert.Equal(t, before.Title, after.Title)
				assert.Equal(t, before.Description, after.Description)
				assert.True(t, after.HasDocumentChanged)
				assert.Equal(t, "Fetched heading", after.Header)
				assert.Equal(t, domain.DocumentStateActive, after.DocumentState)
			}
		})
	}
}
