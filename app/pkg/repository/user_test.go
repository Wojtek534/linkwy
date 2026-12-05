package repository_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
)

func TestUser_FirstRunFlagIsOwnedAndPersistent(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.UserRepository
	first, err := r.NeedsFirstRun(ctx, owner.ID)
	require.NoError(t, err)
	assert.True(t, first)
	require.NoError(t, r.EndFirstRun(ctx, owner.ID))
	require.NoError(t, r.EndFirstRun(ctx, owner.ID))
	first, err = r.NeedsFirstRun(ctx, owner.ID)
	require.NoError(t, err)
	assert.False(t, first)
	first, err = r.NeedsFirstRun(ctx, other.ID)
	require.NoError(t, err)
	assert.True(t, first)
	assert.True(t, ent.IsNotFound(r.EndFirstRun(ctx, other.ID+10000)))
}
