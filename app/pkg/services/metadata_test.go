package services

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestReadPage_ReadsWhatAPageSaysOfItself(t *testing.T) {
	tests := []struct {
		name string
		page string
		want domain.LinkFacts
	}{
		{
			name: "a whole page",
			page: `<html><head><title> The Go
				Blog </title><meta name="description" content="News from the Go team."></head><body><h2>Earlier</h2><h1>Go 1.27 is out</h1></body></html>`,
			want: domain.LinkFacts{Title: "The Go Blog", Description: "News from the Go team.", Heading: "Go 1.27 is out"},
		},
		{
			name: "the title and description it gives for sharing",
			page: `<head><meta property="og:title" content="Shared title"><meta property="og:description" content="Shared words."></head><body><h3>Only a small heading</h3></body>`,
			want: domain.LinkFacts{Title: "Shared title", Description: "Shared words.", Heading: "Only a small heading"},
		},
		{
			name: "an h2 where there is no h1",
			page: `<title>Docs</title><body><h3>Third</h3><h2>Second</h2></body>`,
			want: domain.LinkFacts{Title: "Docs", Heading: "Second"},
		},
		{
			name: "a title that says nothing",
			page: `<title>Just a moment...</title><body><h1>Checking your browser</h1></body>`,
			want: domain.LinkFacts{Heading: "Checking your browser"},
		},
		{
			name: "markup in a title is text",
			page: `<title>&lt;script&gt;alert(1)&lt;/script&gt;</title>`,
			want: domain.LinkFacts{Title: "<script>alert(1)</script>"},
		},
		{name: "no page at all", page: ``, want: domain.LinkFacts{}},
		{name: "bytes that are no text", page: "\xff\xfe\x00", want: domain.LinkFacts{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ReadPage([]byte(tt.page)))
		})
	}
}

func TestImdbFacts_NamesAPageByItsAddress(t *testing.T) {
	tests := []struct {
		address string
		want    string
	}{
		{address: "https://www.imdb.com/title/tt0091605/", want: "IMDb title tt0091605"},
		{address: "https://www.imdb.com/name/nm0000125/bio", want: "IMDb person nm0000125"},
		{address: "https://www.imdb.com/chart/top/", want: ""},
		{address: "https://www.imdb.com/title", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			target, err := url.Parse(tt.address)
			require.NoError(t, err)
			assert.Equal(t, tt.want, imdbFacts(target).Title)
		})
	}
}
