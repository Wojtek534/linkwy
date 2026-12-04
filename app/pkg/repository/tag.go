package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TagRepository reads and writes user-scoped tags and their memberships.
type TagRepository struct{ orm *ent.Client }

// NewTagRepository returns the tag store on the given client.
func NewTagRepository(orm *ent.Client) *TagRepository { return &TagRepository{orm: orm} }

func tagIn(ctx context.Context, orm *ent.Client, userID int, id uuid.UUID) (*ent.Tag, error) {
	record, err := orm.Tag.Query().Where(tag.UserID(userID), tag.UUID(id)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting tag %s: %w", id, err)
	}
	return record, nil
}

func (r *TagRepository) transaction(ctx context.Context, work func(*ent.Client) error) error {
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting tag change: %w", err)
	}
	if err := work(tx.Client()); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return fmt.Errorf("rolling back tag change (%w): %w", err, rollbackErr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing tag change: %w", err)
	}
	return nil
}

func validTag(params domain.TagParams) error {
	if err := (domain.IconParams{Icon: params.Icon}).Validate(); err != nil {
		return err
	}
	if err := validate(params); err != nil {
		return err
	}
	if strings.TrimSpace(params.Name) == "" || len(params.Name) > 25 || len(params.Description) > 150 || !params.Color.IsValid() {
		return domain.NewValidationError("Give the tag a name and description within their limits, and choose a colour.")
	}
	return nil
}

// checkTagName compares whole names with the same Unicode simple folding used by library search.
func checkTagName(ctx context.Context, tags *ent.TagQuery, name string) error {
	names, err := tags.Select(tag.FieldName).Strings(ctx)
	if err != nil {
		return fmt.Errorf("checking tag name: %w", err)
	}
	for _, existing := range names {
		if strings.EqualFold(existing, name) {
			return domain.ErrTagExists
		}
	}
	return nil
}

// CreateTag saves a tag at the end of the user's order, refusing an existing name.
func (r *TagRepository) CreateTag(ctx context.Context, userID int, params domain.TagParams) (*ent.Tag, error) {
	params.Name = strings.TrimSpace(params.Name)
	if err := validTag(params); err != nil {
		return nil, fmt.Errorf("validating tag: %w", err)
	}
	var created *ent.Tag
	err := r.transaction(ctx, func(orm *ent.Client) error {
		if err := checkTagName(ctx, orm.Tag.Query().Where(tag.UserID(userID)), params.Name); err != nil {
			return err
		}
		last, err := orm.Tag.Query().Where(tag.UserID(userID)).Order(ent.Desc(tag.FieldOrder)).First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("reading tag order: %w", err)
		}
		order := 0
		if last != nil {
			order = last.Order + 1
		}
		created, err = orm.Tag.Create().SetUserID(userID).SetName(params.Name).SetDescription(params.Description).SetIcon(params.Icon).SetColor(params.Color).SetOrder(order).Save(ctx)
		if err != nil {
			return fmt.Errorf("creating tag: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Unwrap(), nil
}

// UpdateTag saves a tag's words, colour and icon, refusing another tag's name.
func (r *TagRepository) UpdateTag(ctx context.Context, userID int, id uuid.UUID, params domain.TagParams) (*ent.Tag, error) {
	params.Name = strings.TrimSpace(params.Name)
	var updated *ent.Tag
	err := r.transaction(ctx, func(orm *ent.Client) error {
		record, err := tagIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		if err := validTag(params); err != nil {
			return fmt.Errorf("validating tag: %w", err)
		}
		if err := checkTagName(ctx, orm.Tag.Query().Where(tag.UserID(userID), tag.IDNEQ(record.ID)), params.Name); err != nil {
			return err
		}
		updated, err = record.Update().SetName(params.Name).SetDescription(params.Description).SetIcon(params.Icon).SetColor(params.Color).Save(ctx)
		if err != nil {
			return fmt.Errorf("updating tag: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated.Unwrap(), nil
}

// GetTagByUUID returns only the user's own tag.
func (r *TagRepository) GetTagByUUID(ctx context.Context, userID int, id uuid.UUID) (*ent.Tag, error) {
	return tagIn(ctx, r.orm, userID, id)
}

// ListTags returns the user's tags in their saved order.
func (r *TagRepository) ListTags(ctx context.Context, userID int) ([]*ent.Tag, error) {
	records, err := r.orm.Tag.Query().Where(tag.UserID(userID)).Order(tag.ByOrder(), tag.ByName(), tag.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing tags: %w", err)
	}
	return records, nil
}

// OrderTags saves a complete permutation of the user's tags in one transaction.
func (r *TagRepository) OrderTags(ctx context.Context, userID int, ids []uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		records, err := NewTagRepository(orm).ListTags(ctx, userID)
		if err != nil {
			return err
		}
		owned := make(map[uuid.UUID]int, len(records))
		for _, record := range records {
			owned[record.UUID] = record.ID
		}
		for _, id := range ids {
			if _, ok := owned[id]; !ok {
				return &ent.NotFoundError{}
			}
		}
		if len(ids) != len(records) {
			return domain.NewValidationError("Order every tag once.")
		}
		for order, id := range ids {
			row, ok := owned[id]
			if !ok {
				return domain.NewValidationError("Order every tag once.")
			}
			delete(owned, id)
			if _, err := orm.Tag.Update().Where(tag.ID(row), tag.UserID(userID)).SetOrder(order).Save(ctx); err != nil {
				return fmt.Errorf("ordering tags: %w", err)
			}
		}
		return nil
	})
}
