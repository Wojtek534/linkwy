package main

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The scopes a variable is set in, as the stylesheet writes them.
const (
	scopeDark   = ".theme-dark"
	scopeMedia  = "@media"
	scopeNoEmit = "@theme reference" // names for Tailwind's utilities: no variable is set there
	iconSuffix  = ".svg"
)

var (
	cssComment  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssImport   = regexp.MustCompile(`@import\s+"\./([^"]+)"`)
	cssVariable = regexp.MustCompile(`^(--[a-z0-9-]+)\s*:\s*(.+)$`)
	cssVarUse   = regexp.MustCompile(`^var\((--[a-z0-9-]+)\)$`)
	cssHook     = regexp.MustCompile(`\.(lw-[a-z0-9-]+)`)
	cssAttr     = regexp.MustCompile(`\[(data-[a-z-]+)(?:="([^"]*)")?\]`)
	spaces      = regexp.MustCompile(`\s+`)
)

// A variable is one custom property as one file sets it in one scope.
type variable struct {
	name  string
	value string
	dark  bool
}

// A sheet is what one file of the stylesheet gives the reference.
type sheet struct {
	name      string
	variables []variable
	hooks     map[string]map[string][]string // a hook's class, then each attribute and the values it is written with
	colors    []string                       // the values of data-color, in the file's order
}

// buildReference reads the stylesheet from its entry file and returns the reference of the theme API.
func buildReference(files fs.FS) ([]byte, error) {
	sheets, err := readSheets(files)
	if err != nil {
		return nil, err
	}
	icons, err := iconNames(files)
	if err != nil {
		return nil, err
	}
	return renderReference(sheets, icons), nil
}

// readSheets supplies both the reference and the stylesheet a new theme starts from.
func readSheets(files fs.FS) ([]sheet, error) {
	entry, err := fs.ReadFile(files, path.Join(stylesDir, entryFile))
	if err != nil {
		return nil, fmt.Errorf("reading the stylesheet's entry: %w", err)
	}
	var sheets []sheet
	for _, match := range cssImport.FindAllStringSubmatch(cssComment.ReplaceAllString(string(entry), ""), -1) {
		content, err := fs.ReadFile(files, path.Join(stylesDir, match[1]))
		if err != nil {
			return nil, fmt.Errorf("reading %s, which the entry imports: %w", match[1], err)
		}
		sheets = append(sheets, parseSheet(match[1], string(content)))
	}
	return sheets, nil
}

// buildThemeTemplate writes the semantic colours alone, resolved to Linkwy's values in each mode.
func buildThemeTemplate(files fs.FS) ([]byte, error) {
	sheets, err := readSheets(files)
	if err != nil {
		return nil, err
	}
	light, dark := map[string]string{}, map[string]string{}
	var semantic sheet
	for _, s := range sheets {
		if s.name == "tokens/semantic.css" {
			semantic = s
		}
		for _, v := range s.variables {
			if v.dark {
				dark[v.name] = v.value
			} else {
				light[v.name] = v.value
			}
		}
	}
	var css strings.Builder
	css.WriteString("/* data/theme-template.css — the starting colours of a new theme.\n * Written by: cmd/styles (make theme-ref) — never by hand.\n * Read by: pkg/services/themes.go.\n */\n")
	for _, mode := range []struct {
		selector string
		dark     bool
	}{{".theme-light", false}, {".theme-dark", true}} {
		values := make(map[string]string, len(light))
		maps.Copy(values, light)
		if mode.dark {
			maps.Copy(values, dark)
		}
		css.WriteString("\n" + mode.selector + " {\n")
		for _, v := range semantic.variables {
			// Scrollbars and the scrim are outside the palette's published semantic roles.
			if v.dark || strings.HasPrefix(v.name, "--color-scroll-") || v.name == "--color-scrim" {
				continue
			}
			value := values[v.name]
			for range len(values) {
				match := cssVarUse.FindStringSubmatch(value)
				if match == nil {
					break
				}
				next, ok := values[match[1]]
				if !ok {
					break
				}
				value = next
			}
			fmt.Fprintf(&css, "  %s: %s;\n", v.name, value)
		}
		css.WriteString("}\n")
	}
	return []byte(css.String()), nil
}

// parseSheet reads one file: every variable with the scope it is set in, and every hook with its attributes.
func parseSheet(name, text string) sheet {
	s := sheet{name: name, hooks: map[string]map[string][]string{}}
	var scopes []string
	var piece strings.Builder
	for _, char := range cssComment.ReplaceAllString(text, "") {
		switch char {
		case '{':
			selector := spaces.ReplaceAllString(strings.TrimSpace(piece.String()), " ")
			scopes = append(scopes, selector)
			s.readSelector(selector)
			piece.Reset()
		case '}', ';':
			s.readDeclaration(strings.TrimSpace(piece.String()), scopes)
			piece.Reset()
			if char == '}' && len(scopes) > 0 {
				scopes = scopes[:len(scopes)-1]
			}
		default:
			piece.WriteRune(char)
		}
	}
	return s
}

// readSelector records the hooks a selector names, and the colours an object can carry.
func (s *sheet) readSelector(selector string) {
	attributes := cssAttr.FindAllStringSubmatch(selector, -1)
	for _, hook := range cssHook.FindAllStringSubmatch(selector, -1) {
		if s.hooks[hook[1]] == nil {
			s.hooks[hook[1]] = map[string][]string{}
		}
		for _, attribute := range attributes {
			if !slices.Contains(s.hooks[hook[1]][attribute[1]], attribute[2]) {
				s.hooks[hook[1]][attribute[1]] = append(s.hooks[hook[1]][attribute[1]], attribute[2])
			}
		}
	}
	for _, attribute := range attributes {
		if attribute[1] == "data-color" && !strings.Contains(selector, ".lw-") {
			s.colors = append(s.colors, attribute[2])
		}
	}
}

// readDeclaration records a variable, unless it stands where no variable is set or only for reduced motion.
func (s *sheet) readDeclaration(declaration string, scopes []string) {
	match := cssVariable.FindStringSubmatch(declaration)
	if match == nil {
		return
	}
	v := variable{name: match[1], value: spaces.ReplaceAllString(match[2], " ")}
	for _, scope := range scopes {
		switch {
		case strings.HasPrefix(scope, scopeNoEmit), strings.HasPrefix(scope, scopeMedia):
			return
		case strings.Contains(scope, scopeDark):
			v.dark = true
		}
	}
	s.variables = append(s.variables, v)
}

// iconNames returns the name of every icon of the built-in pack.
func iconNames(files fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(files, iconsDir)
	if err != nil {
		return nil, fmt.Errorf("listing the icons: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if name, isIcon := strings.CutSuffix(entry.Name(), iconSuffix); isIcon {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

// renderReference writes the reference as Markdown: the variables tier by tier, the hooks, the object colours
// and the icons. The same stylesheet always gives the same bytes.
func renderReference(sheets []sheet, icons []string) []byte {
	values := map[string]string{} // what each variable is set to outside the dark scope, to follow a var() to its end
	for _, s := range sheets {
		for _, v := range s.variables {
			if !v.dark {
				values[v.name] = v.value
			}
		}
	}
	var out strings.Builder
	out.WriteString("<!-- styles/reference.md — the reference of Linkwy's theme API: every variable a theme may set, every hook a snippet may select and every icon a pack may replace.\n")
	out.WriteString("     Written by: cmd/styles (make theme-ref) — never by hand.\n")
	out.WriteString("     Read by: a theme's author; make check, which fails when this file is not what styles/ gives. -->\n\n")
	out.WriteString("# Linkwy's theme API\n\n")
	out.WriteString("Everything here is versioned with the app: a name that is renamed or removed is a change of the theme API, named in the release notes.\n")
	for _, s := range sheets {
		if len(s.variables) == 0 {
			continue
		}
		fmt.Fprintf(&out, "\n## Variables of `%s`\n\n", path.Join(stylesDir, s.name))
		writeVariables(&out, s, values)
	}
	out.WriteString("\n## Hooks\n\nA hook is a class a component always carries; its variants, sizes and parts are attributes.\n\n| Class | Attributes | File |\n|---|---|---|\n")
	for _, s := range sheets {
		for _, hook := range sortedKeys(s.hooks) {
			var attributes []string
			for _, attribute := range sortedKeys(s.hooks[hook]) {
				attributes = append(attributes, fmt.Sprintf("`%s`: %s", attribute, quoted(s.hooks[hook][attribute])))
			}
			fmt.Fprintf(&out, "| `.%s` | %s | `%s` |\n", hook, orDash(strings.Join(attributes, "; ")), path.Join(stylesDir, s.name))
		}
	}
	out.WriteString("\n## Object colours\n\nAn object's colour is `data-color` on its markup; what stands under it reads `--object-color`.\n\n")
	for _, s := range sheets {
		if len(s.colors) > 0 {
			out.WriteString(quoted(s.colors) + "\n")
		}
	}
	fmt.Fprintf(&out, "\n## Icons\n\nThe %d icons of the Linkwy pack. A file of this name in the pack in use replaces the drawing.\n\n%s\n", len(icons), quoted(icons))
	return []byte(out.String())
}

// writeVariables writes one file's variables: in two columns where the file sets any for the dark mode.
func writeVariables(out *strings.Builder, s sheet, values map[string]string) {
	dark := map[string]string{}
	for _, v := range s.variables {
		if v.dark {
			dark[v.name] = v.value
		}
	}
	if len(dark) == 0 {
		out.WriteString("| Variable | Value |\n|---|---|\n")
	} else {
		out.WriteString("| Variable | Linkwy Light | Linkwy Dark |\n|---|---|---|\n")
	}
	for _, v := range s.variables {
		switch {
		case v.dark:
		case len(dark) == 0:
			fmt.Fprintf(out, "| `%s` | %s |\n", v.name, described(v.value, values))
		default:
			darkValue, ok := dark[v.name]
			if !ok {
				darkValue = v.value
			}
			fmt.Fprintf(out, "| `%s` | %s | %s |\n", v.name, described(v.value, values), described(darkValue, values))
		}
	}
}

// described returns a value as the reference shows it: itself, and where it names another variable, what
// that one comes to in the end.
func described(value string, values map[string]string) string {
	end := value
	for range len(values) { // a chain is never longer than the variables there are
		match := cssVarUse.FindStringSubmatch(end)
		if match == nil {
			break
		}
		next, ok := values[match[1]]
		if !ok {
			break
		}
		end = next
	}
	if end == value {
		return "`" + value + "`"
	}
	return "`" + value + "` — `" + end + "`"
}

// sortedKeys returns a map's keys in the alphabet's order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// quoted returns the words as code, with commas between; a word that is empty stands for an attribute with no value.
func quoted(words []string) string {
	marked := make([]string, 0, len(words))
	for _, word := range words {
		if word != "" {
			marked = append(marked, "`"+word+"`")
		}
	}
	return orDash(strings.Join(marked, ", "))
}

// orDash returns the text, or a dash where there is none.
func orDash(text string) string {
	if text == "" {
		return "—"
	}
	return text
}
