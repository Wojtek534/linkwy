package repository

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/userdashboard"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// GetDashboard returns defaults without creating a row for a user who has not customized anything.
func (r *PinRepository) GetDashboard(ctx context.Context, userID int) ([]domain.DashboardGroup, error) {
	return dashboardIn(ctx, r.orm, userID)
}

func dashboardIn(ctx context.Context, orm *ent.Client, userID int) ([]domain.DashboardGroup, error) {
	record, err := orm.UserDashboard.Query().Where(userdashboard.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		return domain.DashboardDefaults(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading dashboard preferences: %w", err)
	}
	groups := []domain.DashboardGroup{{Kind: domain.PinTypeLink, Visible: record.PinLinkVisible}, {Kind: domain.PinTypeNote, Visible: record.PinNoteVisible}, {Kind: domain.PinTypeCatalog, Visible: record.PinCatalogVisible}, {Kind: domain.PinTypeWorkspace, Visible: record.PinWorkspaceVisible}, {Kind: domain.PinTypeWorkpod, Visible: record.PinWorkpodVisible}}
	order := map[domain.PinType]int{domain.PinTypeLink: record.PinLinkOrder, domain.PinTypeNote: record.PinNoteOrder, domain.PinTypeCatalog: record.PinCatalogOrder, domain.PinTypeWorkspace: record.PinWorkspaceOrder, domain.PinTypeWorkpod: record.PinWorkpodOrder}
	sort.SliceStable(groups, func(i, j int) bool { return order[groups[i].Kind] < order[groups[j].Kind] })
	return groups, nil
}

// SaveDashboard replaces the complete five-kind order and visibility atomically.
func (r *PinRepository) SaveDashboard(ctx context.Context, userID int, groups []domain.DashboardGroup) error {
	seen := map[domain.PinType]bool{}
	for _, g := range groups {
		if !g.Kind.IsValid() || seen[g.Kind] {
			return domain.NewValidationError("Order each pinned group once.")
		}
		seen[g.Kind] = true
	}
	if len(groups) != len(domain.PinTypes) {
		return domain.NewValidationError("Order all five pinned groups.")
	}
	return NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		return saveDashboard(ctx, orm, userID, groups)
	})
}

func saveDashboard(ctx context.Context, orm *ent.Client, userID int, groups []domain.DashboardGroup) error {
	record, err := orm.UserDashboard.Query().Where(userdashboard.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		record, err = orm.UserDashboard.Create().SetUserID(userID).Save(ctx)
	}
	if err != nil {
		return fmt.Errorf("creating dashboard preferences: %w", err)
	}
	update := orm.UserDashboard.Update().Where(userdashboard.ID(record.ID), userdashboard.UserID(userID))
	for i, g := range groups {
		switch g.Kind {
		case domain.PinTypeLink:
			update.SetPinLinkOrder(i).SetPinLinkVisible(g.Visible)
		case domain.PinTypeNote:
			update.SetPinNoteOrder(i).SetPinNoteVisible(g.Visible)
		case domain.PinTypeCatalog:
			update.SetPinCatalogOrder(i).SetPinCatalogVisible(g.Visible)
		case domain.PinTypeWorkspace:
			update.SetPinWorkspaceOrder(i).SetPinWorkspaceVisible(g.Visible)
		case domain.PinTypeWorkpod:
			update.SetPinWorkpodOrder(i).SetPinWorkpodVisible(g.Visible)
		}
	}
	if _, err := update.Save(ctx); err != nil {
		return fmt.Errorf("saving dashboard preferences: %w", err)
	}
	return nil
}

// UpdateDashboardGroup applies one explicit visibility or relative order intent to the latest preferences.
func (r *PinRepository) UpdateDashboardGroup(ctx context.Context, userID int, kind domain.PinType, visible *bool, move int) error {
	if !kind.IsValid() || (visible == nil && move != -1 && move != 1) || (visible != nil && move != 0) {
		return domain.NewValidationError("Choose a visibility or order change.")
	}
	return NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		groups, err := dashboardIn(ctx, orm, userID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(groups, func(g domain.DashboardGroup) bool { return g.Kind == kind })
		if visible != nil {
			groups[i].Visible = *visible
		} else if j := i + move; j >= 0 && j < len(groups) {
			groups[i], groups[j] = groups[j], groups[i]
		}
		return saveDashboard(ctx, orm, userID, groups)
	})
}
