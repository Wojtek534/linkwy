package services

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestPageCopy_KeptPages(t *testing.T) {
	for _, tc := range []struct {
		file, contains string
		empty, limited bool
	}{
		{file: "article.html", contains: "observatory"},
		{file: "front.html", empty: true},
		{file: "windows1250.html", contains: "Zażółć gęślą jaźń"},
		{file: "long.html", contains: "Continued at <https://example.com/journal/article>"},
		{file: "table_code.html", contains: "fmt.Println"},
		{file: "nested.html", limited: true},
	} {
		t.Run(tc.file, func(t *testing.T) {
			body, err := os.ReadFile("testdata/page-copy/" + tc.file)
			require.NoError(t, err)
			start := time.Now()
			markdown, err := PageCopy(t.Context(), body, "https://example.com/journal/article")
			if tc.limited {
				require.ErrorIs(t, err, ErrPageCopyLimit)
				return
			}
			require.NoError(t, err)
			assert.Less(t, time.Since(start), pageCopyTimeout)
			assert.True(t, utf8.ValidString(markdown))
			assert.LessOrEqual(t, len(markdown), domain.LinkCopyMax)
			if tc.empty {
				assert.Empty(t, markdown)
				return
			}
			assert.Contains(t, markdown, tc.contains)
			assert.NotContains(t, markdown, "![")
			rendered, err := RenderMarkdown(markdown)
			require.NoError(t, err)
			for _, bad := range []string{"<script", "<img", "onerror=", `href="javascript:`, `href="data:`, `href="file:`} {
				assert.NotContains(t, string(rendered.HTML), bad)
			}
			if tc.file == "article.html" {
				assert.Contains(t, markdown, "https://example.com/sources")
				assert.Contains(t, markdown, "[Telescope](https://example.com/journal/telescope.png)")
				assert.NotContains(t, markdown, "javascript:")
			}
			if tc.file == "table_code.html" {
				assert.Contains(t, markdown, "| Instrument")
				assert.Contains(t, markdown, "~~obsolete~~")
				assert.Contains(t, markdown, "```")
			}
		})
	}
}

func TestPageCopy_LimitsAndCancellation(t *testing.T) {
	_, err := PageCopy(t.Context(), make([]byte, fetchBodyMax+1), "https://example.com/")
	require.ErrorIs(t, err, ErrPageCopyLimit)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = PageCopy(ctx, []byte("<p>Text</p>"), "https://example.com/")
	require.ErrorIs(t, err, context.Canceled)
	// All parser slots occupied: the caller's deadline bounds waiting without creating a worker.
	pageCopySlots <- struct{}{}
	pageCopySlots <- struct{}{}
	defer func() { <-pageCopySlots; <-pageCopySlots }()
	ctx, cancel = context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err = PageCopy(ctx, []byte("<p>Text</p>"), "https://example.com/")
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestClipPageCopy_WholeParagraphs(t *testing.T) {
	first := "A complete paragraph."
	huge := strings.Repeat("ż", domain.LinkCopyMax)
	markdownCopy := clipPageCopy(first+"\n\n"+huge, "https://example.com/")
	assert.Equal(t, first+"\n\nContinued at <https://example.com/>.", markdownCopy)
	assert.LessOrEqual(t, len(markdownCopy), domain.LinkCopyMax)
	assert.Empty(t, clipPageCopy("", "https://example.com/"))
	markdownCopy = clipPageCopy(first+"\n\n```go\nstart\n\n"+huge+"\n```", "https://example.com/")
	assert.NotContains(t, markdownCopy, "```")
}

func TestClipPageCopy_LongAddresses(t *testing.T) {
	for _, tc := range []struct {
		name, address string
		empty         bool
	}{
		{name: "longest saved address", address: "https://example.com/" + strings.Repeat("a", domain.LinkAddressMax-len("https://example.com/"))},
		{name: "redirect beyond copy budget", address: "https://example.com/" + strings.Repeat("a", domain.LinkCopyMax), empty: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			markdownCopy := clipPageCopy("Zażółć gęślą jaźń.\n\n"+strings.Repeat("ż", domain.LinkCopyMax), tc.address)
			assert.True(t, utf8.ValidString(markdownCopy))
			assert.LessOrEqual(t, len(markdownCopy), domain.LinkCopyMax)
			if tc.empty {
				assert.Empty(t, markdownCopy)
			} else {
				assert.Equal(t, "Zażółć gęślą jaźń.\n\nContinued at <"+tc.address+">.", markdownCopy)
			}
		})
	}
}

func TestPageCopy_NormalizedLongAddresses(t *testing.T) {
	body, err := os.ReadFile("testdata/page-copy/long.html")
	require.NoError(t, err)
	for _, tc := range []struct {
		name, path string
		empty      bool
	}{
		{name: "longest plain address", path: "a"},
		{name: "escaping exceeds copy budget", path: "<", empty: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			address, err := domain.NormalizeAddress("https://example.com/" + strings.Repeat(tc.path, domain.LinkAddressMax-len("https://example.com/")))
			require.NoError(t, err)
			markdownCopy, err := PageCopy(t.Context(), body, address)
			require.NoError(t, err)
			assert.True(t, utf8.ValidString(markdownCopy))
			assert.LessOrEqual(t, len(markdownCopy), domain.LinkCopyMax)
			if tc.empty {
				assert.Empty(t, markdownCopy)
			} else {
				assert.True(t, strings.HasSuffix(markdownCopy, "Continued at <"+address+">."))
			}
		})
	}
}

// Exercise the tree boundary independently of the HTML tokenizer and article parser.
func TestPageCopy_ParsedTreeDepth(t *testing.T) {
	root := &html.Node{Type: html.DocumentNode}
	parent := root
	for range pageCopyDepth {
		child := &html.Node{Type: html.ElementNode, Data: "section"}
		parent.AppendChild(child)
		parent = child
	}
	parent.AppendChild(&html.Node{Type: html.TextNode, Data: "Article"})
	require.NoError(t, checkPageCopyTree(t.Context(), root))
	parent.AppendChild(&html.Node{Type: html.ElementNode, Data: "p"})
	require.ErrorIs(t, checkPageCopyTree(t.Context(), root), ErrPageCopyLimit)
}
