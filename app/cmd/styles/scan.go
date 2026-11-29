package main

import (
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

// The utilities that paint, the hues of a fixed palette and the words after `text-` that set no colour.
const (
	paintPrefix = `(?:bg|text|border|ring|outline|fill|stroke|from|via|to|divide|decoration|shadow|accent|caret|placeholder)`
	paletteHue  = `(?:slate|gray|grey|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|` +
		`indigo|violet|purple|fuchsia|pink|rose|brown|brand|white|black)`
)

var (
	// What stands between two class names, in a template's attribute and in a Go string alike.
	classBreak = regexp.MustCompile("[\\s\"'`<>=]+")
	// A fixed palette class: `bg-red-500`, `text-slate-200/50`, `border-white`.
	paletteClass = regexp.MustCompile(`^` + paintPrefix + `-(?:` + paletteHue + `-\d{2,3}|white|black)(?:/\d{1,3})?$`)
	// A colour written in place: `bg-[#fff]`, `text-[rgb(0,0,0)]`.
	literalColor = regexp.MustCompile(`^` + paintPrefix + `-\[(?:#|rgb|hsl|oklch|oklab|color)`)
	// A utility that paints, whatever it paints with.
	paintClass = regexp.MustCompile(`^` + paintPrefix + `-.`)
	// What `text-` and its like set besides a colour: a size, an alignment, a width, a style.
	notColor = regexp.MustCompile(`^(?:text-(?:xs|sm|base|lg|[2-9]?xl|left|center|right|justify|start|end|wrap|nowrap|balance|pretty|ellipsis|clip)` +
		`|border-(?:\d+|[xytrblse](?:-\d+)?|solid|dashed|dotted|double|hidden|none|collapse|separate|spacing-.+)` +
		`|ring-(?:\d+|inset|offset-\d+)|outline-(?:\d+|none|hidden|solid|dashed|dotted|double|offset-\d+)` +
		`|divide-(?:[xy](?:-\d+|-reverse)?|solid|dashed|dotted|double|none)|decoration-(?:\d+|auto|from-font|solid|double|dotted|dashed|wavy|clone|slice)` +
		`|shadow-(?:none|sm|md|lg|xl|2xl|inner)|stroke-\d+|fill-none|bg-(?:none|fixed|local|scroll|clip-.+|origin-.+|repeat.*|no-repeat|cover|contain|auto|center|top|bottom|left|right))$`)
)

const darkVariant = "dark:" // the mode is a scope of the tokens, never a variant that sets a colour

// scanTree reads every template and Go file of the folders and returns one line a finding, with the number of
// files read. A folder that does not exist yet is passed over.
func scanTree(files fs.FS, folders []string) ([]string, int, error) {
	var findings []string
	count := 0
	for _, folder := range folders {
		if _, err := fs.Stat(files, folder); err != nil {
			continue
		}
		err := fs.WalkDir(files, folder, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if !strings.HasSuffix(name, ".gohtml") && !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			content, err := fs.ReadFile(files, name)
			if err != nil {
				return err
			}
			count++
			findings = append(findings, scanText(name, string(content))...)
			return nil
		})
		if err != nil {
			return nil, 0, fmt.Errorf("scanning %s: %w", folder, err)
		}
	}
	return findings, count, nil
}

// scanText returns the findings of one file, each as `path:line: what was found`.
func scanText(name, text string) []string {
	var findings []string
	for number, line := range strings.Split(text, "\n") {
		var found []string
		for _, word := range classBreak.Split(line, -1) {
			// A class is its variants, each ended by a colon, then the utility itself.
			utility := word[strings.LastIndex(word, ":")+1:]
			switch {
			case paletteClass.MatchString(utility):
				found = append(found, "the palette class `"+utility+"`")
			case literalColor.MatchString(utility):
				found = append(found, "the colour written in place `"+utility+"`")
			case strings.Contains(word, darkVariant) && paintClass.MatchString(utility) && !notColor.MatchString(utility):
				found = append(found, "the dark variant `"+word+"`")
			}
		}
		for _, what := range slices.Compact(found) {
			findings = append(findings, fmt.Sprintf("%s:%d: %s — use a semantic token", name, number+1, what))
		}
	}
	return findings
}
