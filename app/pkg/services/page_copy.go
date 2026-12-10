package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	readability "codeberg.org/readeck/go-readability/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	pageCopyTimeout = 5 * time.Second
	pageCopyNodes   = 20_000
	pageCopyDepth   = 128
)

// ErrPageCopyLimit reports a page that exceeds the extractor's byte, node or nesting limit.
var ErrPageCopyLimit = errors.New("the page exceeds the copy's parser limits")

// Readability has no cancellation hook. Two slots bound even the workers finishing after a deadline;
// a caller waiting for a slot shares the same five-second budget and starts no extra goroutine.
var pageCopySlots = make(chan struct{}, 2)

// PageCopy extracts an article from already fetched HTML, with no network access. It returns no copy
// for a page that fails Readability's article check, and at most LinkCopyMax bytes of UTF-8 Markdown.
func PageCopy(ctx context.Context, body []byte, address string) (string, error) {
	return pageCopy(ctx, body, address, "")
}

func pageCopy(ctx context.Context, body []byte, address, contentType string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, pageCopyTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(body) > fetchBodyMax {
		return "", ErrPageCopyLimit
	}
	target, err := url.Parse(address)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return "", fmt.Errorf("extracting page copy: %w", domain.ErrAddressInvalid)
	}
	select {
	case pageCopySlots <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	type result struct {
		text string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		defer func() { <-pageCopySlots }()
		text, err := extractPageCopy(ctx, body, target, contentType)
		done <- result{text, err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case result := <-done:
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return result.text, result.err
	}
}

func extractPageCopy(ctx context.Context, body []byte, address *url.URL, contentType string) (string, error) {
	reader, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return "", fmt.Errorf("reading page charset: %w", err)
	}
	decoded, err := io.ReadAll(io.LimitReader(reader, fetchBodyMax*4+1))
	if err != nil {
		return "", fmt.Errorf("decoding page: %w", err)
	}
	if len(decoded) > fetchBodyMax*4 {
		return "", ErrPageCopyLimit
	}
	if err := checkPageCopyHTML(ctx, decoded); err != nil {
		return "", err
	}
	doc, err := html.Parse(bytes.NewReader(decoded))
	if err != nil {
		return "", fmt.Errorf("parsing page: %w", err)
	}
	if err := checkPageCopyTree(ctx, doc); err != nil {
		return "", err
	}
	if !readability.CheckDocument(doc) {
		return "", nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	parser := readability.NewParser()
	parser.MaxElemsToParse = pageCopyNodes
	article, err := parser.ParseAndMutate(doc, address)
	if err != nil {
		return "", fmt.Errorf("extracting article: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if article.Node == nil {
		return "", nil
	}
	linkPagePictures(article.Node, address)
	conv := converter.NewConverter(converter.WithPlugins(base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(), table.NewTablePlugin(), strikethrough.NewStrikethroughPlugin()))
	markdown, err := conv.ConvertNode(article.Node, converter.WithContext(ctx), converter.WithDomain(address.String()))
	if err != nil {
		return "", fmt.Errorf("converting article: %w", err)
	}
	return clipPageCopy(strings.TrimSpace(string(markdown)), address.String()), nil
}

// checkPageCopyHTML bounds work before the HTML tree builder or Readability's recursive walks run.
// This conservative lexical depth also refuses malformed opening-tag runs rather than repairing them.
func checkPageCopyHTML(ctx context.Context, body []byte) error {
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	depth, nodes := 0, 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			if errors.Is(tokenizer.Err(), io.EOF) {
				return nil
			}
			return fmt.Errorf("tokenizing page: %w", tokenizer.Err())
		}
		nodes++
		switch kind {
		case html.StartTagToken:
			name, _ := tokenizer.TagName()
			if !strings.Contains(" area base br col embed hr img input link meta param source track wbr ", " "+string(name)+" ") {
				depth++
			}
		case html.EndTagToken:
			depth = max(0, depth-1)
		}
		if nodes > pageCopyNodes || depth > pageCopyDepth {
			return ErrPageCopyLimit
		}
	}
}

// checkPageCopyTree validates the parser's actual element depth, including implied
// elements. Parent and sibling links let the walk use constant auxiliary space.
func checkPageCopyTree(ctx context.Context, root *html.Node) error {
	depth := 0
	for node := root; ; {
		if err := ctx.Err(); err != nil {
			return err
		}
		if node.Type == html.ElementNode && depth > pageCopyDepth {
			return ErrPageCopyLimit
		}
		if node.FirstChild != nil {
			node = node.FirstChild
			depth++
			continue
		}
		for node != root && node.NextSibling == nil {
			node = node.Parent
			depth--
		}
		if node == root {
			return nil
		}
		node = node.NextSibling
	}
}

// linkPagePictures makes images ordinary links, so reading the stored Markdown never loads a pixel.
func linkPagePictures(node *html.Node, baseURL *url.URL) {
	if node.Type == html.ElementNode {
		if node.Data == "img" {
			var source, label string
			for _, attr := range node.Attr {
				switch attr.Key {
				case "src":
					source = attr.Val
				case "alt":
					label = attr.Val
				}
			}
			if label == "" {
				label = "Image"
			}
			node.Data, node.Attr = "a", []html.Attribute{{Key: "href", Val: source}}
			node.AppendChild(&html.Node{Type: html.TextNode, Data: label})
		}
		for i := range node.Attr {
			if node.Attr[i].Key != "href" {
				continue
			}
			target, err := url.Parse(node.Attr[i].Val)
			if err == nil {
				target = baseURL.ResolveReference(target)
			}
			if err != nil || (target.Scheme != "http" && target.Scheme != "https" && target.Scheme != "mailto") {
				node.Attr[i].Val = ""
			} else {
				node.Attr[i].Val = target.String()
			}
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		linkPagePictures(child, baseURL)
	}
}

func clipPageCopy(markdown, address string) string {
	if len(markdown) <= domain.LinkCopyMax {
		return markdown
	}
	// An autolink escapes delimiters in an address rather than letting it form Markdown syntax.
	tail := "\n\nContinued at <" + strings.NewReplacer("<", "%3C", ">", "%3E", "\n", "", "\r", "").Replace(address) + ">."
	// A redirect may end at an address longer than a saved link allows. Keep no truncated URL.
	if len(tail) > domain.LinkCopyMax {
		return ""
	}
	limit := domain.LinkCopyMax - len(tail)

	input := []byte(markdown)
	document := goldmark.New().Parser().Parse(text.NewReader(input))
	end := 0
	for block := document.FirstChild(); block != nil; block = block.NextSibling() {
		// Top-level paragraphs cannot end inside a list, table or fenced block.
		if block.Kind() != ast.KindParagraph || block.Lines().Len() == 0 {
			continue
		}
		stop := block.Lines().At(block.Lines().Len() - 1).Stop
		if stop > limit {
			break
		}
		end = stop
	}
	return strings.TrimSpace(markdown[:end]) + tail
}
