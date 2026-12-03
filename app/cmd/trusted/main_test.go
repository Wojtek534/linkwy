package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRead_TakesTheFirstSitesSortedAndOnce(t *testing.T) {
	ranking := "rank,site\n1,google.com\n2,WWW.Example.com\n3,google.com\n4,not a site\n5,localhost\n6,archive.org\n7,zombo.com\n"
	sites, err := read(strings.NewReader(ranking), 4)
	require.NoError(t, err)
	assert.Equal(t, []string{"archive.org", "example.com", "google.com", "localhost"}, sites)

	_, err = read(strings.NewReader("rank,site\n"), 10)
	require.Error(t, err)
}

func TestRun_RefusesWhatItCannotRead(t *testing.T) {
	var out strings.Builder
	require.Error(t, run(nil, &out))
	require.Error(t, run([]string{"ranking.csv", "many"}, &out))
	require.Error(t, run([]string{t.TempDir() + "/missing.csv"}, &out))
	assert.Empty(t, out.String())
}
