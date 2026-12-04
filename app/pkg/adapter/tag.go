package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TagRepository manages tags and memberships for one user at a time.
type TagRepository interface {
	// CountsByTag batches counts for every owned tag, including unused tags.
	CountsByTag(context.Context, int) (map[uuid.UUID]domain.TagCounts, error)
	CreateTag(context.Context, int, domain.TagParams) (*ent.Tag, error)
	UpdateTag(context.Context, int, uuid.UUID, domain.TagParams) (*ent.Tag, error)
	GetTagByUUID(context.Context, int, uuid.UUID) (*ent.Tag, error)
	ListTags(context.Context, int) ([]*ent.Tag, error)
	OrderTags(context.Context, int, []uuid.UUID) error
	DeleteTag(context.Context, int, uuid.UUID) error
	SetDocumentTags(context.Context, int, uuid.UUID, []uuid.UUID) error
	ChangeDocumentTags(context.Context, int, []uuid.UUID, uuid.UUID, bool) error
	ListTagsOfDocument(context.Context, int, uuid.UUID) ([]*ent.Tag, error)
	ListTagsOfDocuments(context.Context, int, []uuid.UUID) (map[uuid.UUID][]*ent.Tag, error)
	CountByTag(context.Context, int, uuid.UUID) (domain.TagCounts, error)
}
