package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database: the sample is added once, whole, to the local user's library, and never on a server.
func TestRun_AddsTheSampleOnce(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	ctx := t.Context()

	var first bytes.Buffer
	require.NoError(t, run(ctx, c, &first))
	assert.Contains(t, first.String(), "added 6 catalogs, 10 tags, 2 workspaces, 3 workpods, a link and a note")
	assert.Regexp(t, `the link's page: /link/[0-9a-f-]{36}\n`, first.String())
	assert.Regexp(t, `the note's page: /note/[0-9a-f-]{36}\n`, first.String())
	counts := func() []int {
		return []int{
			c.ORM.Catalog.Query().CountX(ctx), c.ORM.Tag.Query().CountX(ctx), c.ORM.Workspace.Query().CountX(ctx),
			c.ORM.Workpod.Query().CountX(ctx), c.ORM.WorkpodToWorkspace.Query().CountX(ctx), c.ORM.Document.Query().CountX(ctx),
		}
	}
	assert.Equal(t, []int{6, 10, 2, 3, 2, 2}, counts())
	catalogs, err := c.Repository.PlaceRepository.ListCatalogs(ctx, c.LocalUser.ID)
	require.NoError(t, err)
	require.Len(t, catalogs, 6)
	assert.Equal(t, 1, catalogs[5].Level, "a catalog under another stands a level below it")

	var second bytes.Buffer
	require.NoError(t, run(ctx, c, &second))
	assert.Contains(t, second.String(), "nothing was added")
	assert.Equal(t, []int{6, 10, 2, 3, 2, 2}, counts())

	server, _ := tests.NewContainer(t, domain.EditionServer)
	require.ErrorContains(t, run(ctx, server, &second), "a server has no local user")
}
