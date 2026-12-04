package repository_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// It needs SQLite: targets are owned and live, patterns are unique per target, and state survives reloads.
func TestRuleRepository_RulesAndOwnership(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.RuleRepository
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Reading", Color: domain.ColorBlue})
	require.NoError(t, err)
	tag, err := c.Repository.TagRepository.CreateTag(ctx, owner.ID, domain.TagParams{Name: "Reading", Color: domain.ColorPink})
	require.NoError(t, err)
	target := domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID}
	tagTarget := domain.RuleTarget{Kind: domain.RuleTypeTag, UUID: tag.UUID}
	first, err := r.CreateRule(ctx, owner.ID, domain.RuleParams{Target: target, Pattern: " HTTPS://WWW.GitHub.com/ "})
	require.NoError(t, err)
	assert.Equal(t, "github.com", first.MatchPattern)
	assert.Equal(t, domain.RuleMatchTypeDomain, first.MatchType)
	_, err = r.CreateRule(ctx, owner.ID, domain.RuleParams{Target: target, Pattern: "github.com"})
	require.ErrorIs(t, err, domain.ErrRuleExists)
	tagged, err := r.CreateRule(ctx, owner.ID, domain.RuleParams{Target: tagTarget, Pattern: "github.com"})
	require.NoError(t, err, "another target may use the same pattern")
	second, err := r.CreateRule(ctx, owner.ID, domain.RuleParams{Target: target, Pattern: "example.com/*"})
	require.NoError(t, err)
	assert.Equal(t, domain.RuleMatchTypeURL, second.MatchType)
	_, err = r.UpdateRule(ctx, owner.ID, second.UUID, "github.com")
	require.ErrorIs(t, err, domain.ErrRuleExists)
	require.NoError(t, r.SetRuleActive(ctx, owner.ID, first.UUID, false))
	active, err := r.ListActiveRules(ctx, owner.ID)
	require.NoError(t, err)
	assert.Len(t, active, 2)
	for _, record := range active {
		assert.NotEqual(t, first.UUID, record.UUID)
	}
	_, err = r.GetRuleByUUID(ctx, other.ID, first.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.UpdateRule(ctx, other.ID, first.UUID, "taken.example")
	assert.True(t, ent.IsNotFound(err))
	_, err = r.CreateRule(ctx, other.ID, domain.RuleParams{Target: target, Pattern: "other.example"})
	assert.True(t, ent.IsNotFound(err))
	_, err = r.ListRulesOf(ctx, other.ID, tagTarget)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.TargetOf(ctx, other.ID, first)
	assert.True(t, ent.IsNotFound(err))
	assert.True(t, ent.IsNotFound(r.SetRuleActive(ctx, other.ID, first.UUID, true)))
	assert.True(t, ent.IsNotFound(r.DeleteRule(ctx, other.ID, first.UUID)))
	others, err := r.ListRules(ctx, other.ID)
	require.NoError(t, err)
	assert.Empty(t, others)
	for _, pattern := range []string{"", strings.Repeat("a", 501), "bad\npattern", "example.com/#fragment"} {
		_, err := r.CreateRule(ctx, owner.ID, domain.RuleParams{Target: target, Pattern: pattern})
		require.Error(t, err)
	}
	require.NoError(t, c.Repository.CatalogRepository.MarkCatalogDeleted(ctx, owner.ID, catalog.UUID))
	active, err = r.ListActiveRules(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, active, 1)
	assert.Equal(t, tagged.UUID, active[0].UUID)
	_, err = r.GetRuleByUUID(ctx, owner.ID, first.UUID)
	assert.True(t, ent.IsNotFound(err), "a deleted catalog is no rule target")
	require.NoError(t, r.DeleteRule(ctx, owner.ID, tagged.UUID))
	_, err = r.GetRuleByUUID(ctx, owner.ID, tagged.UUID)
	assert.True(t, ent.IsNotFound(err))
}
