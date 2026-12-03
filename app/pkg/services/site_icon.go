package services

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const (
	siteIconMax = 512 << 10 // bytes: an icon larger than this is not kept
	// iconService is Google's icon service, asked only where the user's Services setting allows it.
	iconService = "https://www.google.com/s2/favicons?sz=64&domain="
)

// iconTypes are the kinds of picture an icon is kept as, by what its bytes are, with the extension of each.
// An SVG is none of them: it is a program's text, and is kept only once a cleaner reads it.
var iconTypes = map[string]string{
	"image/png":                "png",
	"image/x-icon":             "ico",
	"image/vnd.microsoft.icon": "ico",
	"image/jpeg":               "jpg",
	"image/gif":                "gif",
	"image/webp":               "webp",
}

// SiteIcons fetches a site's icon once and keeps it for every link of that site.
type SiteIcons struct {
	sites   adapter.SiteRepository
	fetcher *Fetcher
	service string
}

// NewSiteIcons returns the service on the program's fetcher and store.
func NewSiteIcons(sites adapter.SiteRepository, fetcher *Fetcher) *SiteIcons {
	return &SiteIcons{sites: sites, fetcher: fetcher, service: iconService}
}

// Ensure keeps the icon of a site that has none yet: the one its page names, else the one at the site's root,
// else — where useService allows it — the icon service's. A site that gives no picture simply has no icon:
// nothing here fails a link's fetch, so what goes wrong is logged and passed over.
func (s *SiteIcons) Ensure(ctx context.Context, site string, page *Page, useService bool) {
	if site == "" {
		return
	}
	if has, err := s.sites.HasIcon(ctx, site); err != nil || has {
		if err != nil {
			logx.Warn("a site's icon could not be looked for", logx.Err(err), "site", site)
		}
		return
	}
	candidates := iconAddresses(page)
	if useService {
		candidates = append(candidates, s.service+url.QueryEscape(site))
	}
	for _, address := range candidates {
		fetched, err := s.fetcher.Get(ctx, address, http.Header{"Accept": {"image/*"}})
		if err != nil || fetched.Cut || len(fetched.Body) == 0 || len(fetched.Body) > siteIconMax {
			continue
		}
		contentType := http.DetectContentType(fetched.Body)
		extension, known := iconTypes[contentType]
		if !known {
			continue
		}
		if err := s.sites.SaveIcon(ctx, site, extension, contentType, fetched.Body); err != nil {
			logx.Warn("a site's icon could not be kept", logx.Err(err), "site", site)
		}
		return
	}
}

// iconAddresses returns where a page's icon may stand: what the page names as its icon, then /favicon.ico at
// the site's root. A page that was not fetched names nothing.
func iconAddresses(page *Page) []string {
	if page == nil || page.Address == "" {
		return nil
	}
	base, err := url.Parse(page.Address)
	if err != nil {
		return nil
	}
	var addresses []string
	if document, err := goquery.NewDocumentFromReader(bytes.NewReader(page.Body)); err == nil {
		document.Find("head link[rel]").Each(func(_ int, link *goquery.Selection) {
			rel := " " + strings.ToLower(link.AttrOr("rel", "")) + " "
			href, err := url.Parse(strings.TrimSpace(link.AttrOr("href", "")))
			if !strings.Contains(rel, " icon ") || err != nil || href.String() == "" {
				return
			}
			if found := base.ResolveReference(href); found.Scheme == "http" || found.Scheme == "https" {
				addresses = append(addresses, found.String())
			}
		})
	}
	return append(addresses, base.ResolveReference(&url.URL{Path: "/favicon.ico"}).String())
}
