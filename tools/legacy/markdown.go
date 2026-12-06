package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
)

// NoteMarkdown renders the bounded HTML of a legacy note as GitHub-flavoured Markdown.
func NoteMarkdown(html string) (string, error) {
	if len(html) > 50000*utf8.UTFMax || !utf8.ValidString(html) {
		return "", errors.New("invalid or oversized note HTML")
	}
	conv := converter.NewConverter(converter.WithPlugins(base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(), table.NewTablePlugin(), strikethrough.NewStrikethroughPlugin()))
	result, err := conv.ConvertString(html)
	if err != nil {
		return "", fmt.Errorf("converting note HTML: %w", err)
	}
	// Indented blank lines in nested lists carry no Markdown content. Keep the two
	// spaces before a hard line break and whitespace inside literal code.
	lines := strings.Split(result, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = ""
		}
	}
	return strings.TrimRight(strings.Join(lines, "\n"), " \t\r\n"), nil
}
