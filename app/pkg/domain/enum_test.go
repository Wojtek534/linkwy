package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValues_KeepsOrder(t *testing.T) {
	assert.Equal(t, []string{"desktop", "server"}, Values(Editions))
	assert.Empty(t, Values([]Edition{}))
}

func TestEnums_HoldDistinctValues(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   int
	}{
		{name: "editions", values: Values(Editions), want: 2},
		{name: "user roles", values: Values(UserRoles), want: 2},
		{name: "appearance modes", values: Values(AppearanceModes), want: 3},
		{name: "API key statuses", values: Values(APIKeyStatuses), want: 3},
		{name: "API key kinds", values: Values(APIKeyKinds), want: 2},
		{name: "colours", values: Values(Colors), want: 13},
		{name: "document types", values: Values(DocumentTypes), want: 3},
		{name: "document states", values: Values(DocumentStates), want: 3},
		{name: "document sources", values: Values(DocumentSources), want: 4},
		{name: "catalog states", values: Values(CatalogStates), want: 2},
		{name: "catalog sources", values: Values(CatalogSources), want: 3},
		{name: "tag sources", values: Values(TagSources), want: 2},
		{name: "workspace states", values: Values(WorkspaceStates), want: 2},
		{name: "workspace sources", values: Values(WorkspaceSources), want: 2},
		{name: "workpod states", values: Values(WorkpodStates), want: 2},
		{name: "workpod sources", values: Values(WorkpodSources), want: 2},
		{name: "workpod sizes", values: Values(WorkpodSizes), want: 6},
		{name: "workpod document limits", values: Values(WorkpodDocumentLimits), want: 14},
		{name: "rule types", values: Values(RuleTypes), want: 2},
		{name: "rule match types", values: Values(RuleMatchTypes), want: 2},
		{name: "pin types", values: Values(PinTypes), want: 5},
		{name: "trash kinds", values: Values(TrashKinds), want: 5},
		{name: "pin targets", values: Values(PinTargets), want: 1},
		{name: "attachment types", values: Values(AttachmentTypes), want: 1},
		{name: "trusted domain sources", values: Values(TrustedDomainSources), want: 3},
		{name: "trusted domain trust levels", values: Values(TrustedDomainTrustLevels), want: 3},
		{name: "trusted domain states", values: Values(TrustedDomainStates), want: 2},
		{name: "search kinds", values: Values(SearchKinds), want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Len(t, tt.values, tt.want)
			seen := map[string]bool{}
			for _, value := range tt.values {
				assert.NotEmpty(t, value)
				assert.False(t, seen[value], "%q stands twice", value)
				seen[value] = true
			}
		})
	}
}

func TestDocumentState_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		state DocumentState
		want  bool
	}{
		{name: "a known state", state: DocumentStateProcessing, want: true},
		{name: "empty", state: "", want: false},
		{name: "unknown", state: "archived", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.state.IsValid())
		})
	}
}
