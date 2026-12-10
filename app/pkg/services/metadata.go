package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// The addresses the two sites that answer a program are asked at.
const (
	youTubeOEmbed = "https://www.youtube.com/oembed"
	redditJSON    = "https://www.reddit.com"
)

// Metadata reads what a link's page says of itself: its title, its description and its first heading. Three
// sites are asked another way, since their pages say nothing to a program: YouTube through its oEmbed, Reddit
// through its JSON, and IMDb not at all — its address names the title.
type Metadata struct {
	fetcher *Fetcher
	youTube string
	reddit  string
}

// NewMetadata returns the reader on the program's fetcher.
func NewMetadata(fetcher *Fetcher) *Metadata {
	return &Metadata{fetcher: fetcher, youTube: youTubeOEmbed, reddit: redditJSON}
}

// Page is what was read of a link's page: its facts, and the page itself where one was fetched, for whoever
// looks for the site's icon in it.
type Page struct {
	Facts       domain.LinkFacts
	Body        []byte
	Address     string
	ContentType string
}

// Describe fetches the page of an address and returns what it says.
func (m *Metadata) Describe(ctx context.Context, address string) (*Page, error) {
	target, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("%w: it cannot be read", ErrFetchRefused)
	}
	host := strings.TrimPrefix(strings.ToLower(target.Hostname()), "www.")
	switch {
	case host == "youtu.be" || host == "youtube.com" || strings.HasSuffix(host, ".youtube.com"):
		return m.describeYouTube(ctx, address)
	case host == "reddit.com" || strings.HasSuffix(host, ".reddit.com"):
		return m.describeReddit(ctx, target)
	case host == "imdb.com" || strings.HasSuffix(host, ".imdb.com"):
		return &Page{Facts: imdbFacts(target)}, nil
	}
	fetched, err := m.fetcher.Get(ctx, address, nil)
	if err != nil {
		return nil, err
	}
	page := &Page{Facts: ReadPage(fetched.Body), Address: fetched.Address}
	contentType := fetched.ContentType
	if contentType == "" {
		contentType = http.DetectContentType(fetched.Body)
	}
	mediaType, _, _ := mime.ParseMediaType(contentType)
	if mediaType == "text/html" || mediaType == "application/xhtml+xml" {
		page.Body = fetched.Body
		page.ContentType = contentType
	}
	return page, nil
}

// describeYouTube asks YouTube's oEmbed for a video's title and its channel; it needs no key.
func (m *Metadata) describeYouTube(ctx context.Context, address string) (*Page, error) {
	fetched, err := m.fetcher.Get(ctx, m.youTube+"?format=json&url="+url.QueryEscape(address), nil)
	if err != nil {
		return nil, err
	}
	var video struct {
		Title  string `json:"title"`
		Author string `json:"author_name"`
	}
	if err := json.Unmarshal(fetched.Body, &video); err != nil {
		return nil, fmt.Errorf("reading YouTube's answer: %w", err)
	}
	facts := domain.LinkFacts{Title: tidy(video.Title)}
	if author := tidy(video.Author); author != "" {
		facts.Description = "A video by " + author + " on YouTube."
	}
	return &Page{Facts: facts}, nil
}

// describeReddit asks Reddit's JSON for a post's title, or for a subreddit's own words.
func (m *Metadata) describeReddit(ctx context.Context, target *url.URL) (*Page, error) {
	parts := strings.Split(strings.Trim(target.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "r" {
		return &Page{}, nil
	}
	if len(parts) < 4 || parts[2] != "comments" {
		fetched, err := m.fetcher.Get(ctx, m.reddit+"/r/"+url.PathEscape(parts[1])+"/about.json", nil)
		if err != nil {
			return nil, err
		}
		var about struct {
			Data struct {
				Title       string `json:"title"`
				Description string `json:"public_description"`
			} `json:"data"`
		}
		if err := json.Unmarshal(fetched.Body, &about); err != nil {
			return nil, fmt.Errorf("reading Reddit's answer: %w", err)
		}
		return &Page{Facts: domain.LinkFacts{Title: "r/" + parts[1] + titleAfter(tidy(about.Data.Title)), Description: tidy(about.Data.Description)}}, nil
	}
	fetched, err := m.fetcher.Get(ctx, m.reddit+"/"+strings.Join(parts[:4], "/")+".json", nil)
	if err != nil {
		return nil, err
	}
	var listing []struct {
		Data struct {
			Children []struct {
				Data struct {
					Title     string `json:"title"`
					Subreddit string `json:"subreddit"`
					Author    string `json:"author"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(fetched.Body, &listing); err != nil {
		return nil, fmt.Errorf("reading Reddit's answer: %w", err)
	}
	if len(listing) == 0 || len(listing[0].Data.Children) == 0 {
		return &Page{}, nil
	}
	post := listing[0].Data.Children[0].Data
	return &Page{Facts: domain.LinkFacts{
		Title:       tidy(post.Title),
		Description: "Posted in r/" + tidy(post.Subreddit) + " by u/" + tidy(post.Author) + ".",
	}}, nil
}

// titleAfter returns a title set after a name, or nothing where there is none.
func titleAfter(title string) string {
	if title == "" {
		return ""
	}
	return " — " + title
}

// imdbFacts names an IMDb page by what its address holds: a title's or a person's number.
func imdbFacts(target *url.URL) domain.LinkFacts {
	parts := strings.Split(strings.Trim(target.Path, "/"), "/")
	for i, part := range parts {
		if i+1 >= len(parts) {
			break
		}
		switch part {
		case "title":
			return domain.LinkFacts{Title: "IMDb title " + parts[i+1]}
		case "name":
			return domain.LinkFacts{Title: "IMDb person " + parts[i+1]}
		}
	}
	return domain.LinkFacts{}
}

// ReadPage returns what an HTML page says of itself: its title — the page's own, or the one it gives for
// sharing — its description, and its first heading: an h1, or else an h2 or an h3. A title that names no page
// is dropped. A body that is no HTML says nothing.
func ReadPage(body []byte) domain.LinkFacts {
	document, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return domain.LinkFacts{}
	}
	meta := func(selectors ...string) string {
		for _, selector := range selectors {
			if content := tidy(document.Find(selector).First().AttrOr("content", "")); content != "" {
				return content
			}
		}
		return ""
	}
	var facts domain.LinkFacts
	if facts.Title = tidy(document.Find("head title").First().Text()); facts.Title == "" {
		facts.Title = meta(`meta[property="og:title"]`, `meta[name="twitter:title"]`)
	}
	if domain.TitleSaysNothing(facts.Title) {
		facts.Title = ""
	}
	facts.Description = meta(`meta[name="description"]`, `meta[property="og:description"]`, `meta[name="twitter:description"]`)
	for _, level := range []string{"h1", "h2", "h3"} {
		if facts.Heading = tidy(document.Find("body " + level).First().Text()); facts.Heading != "" {
			break
		}
	}
	return facts
}

// tidy returns text as one line of valid characters: its runs of space made one, its ends cut.
func tidy(text string) string {
	return strings.Join(strings.Fields(strings.ToValidUTF8(text, "")), " ")
}
