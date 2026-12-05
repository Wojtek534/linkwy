package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"go.yaml.in/yaml/v3"
	"golang.org/x/net/html"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// NotesZipLimits bounds a Markdown notes upload's packed bytes, entries and expansion.
func NotesZipLimits(size int64) ZipLimits {
	return ZipLimits{Packed: size, Entries: domain.ImportMaxItems, Unpacked: 64 << 20, Ratio: 100}
}

// ReadImport reads an uploaded file to its end without writing anything. The ending is a hint;
// content selects JSON, bookmarks, CSV or a notes zip. Unknown JSON fields and trailing values fail.
func ReadImport(ending string, file io.ReaderAt, size int64) (domain.ImportFile, error) {
	if size <= 0 {
		return domain.ImportFile{}, errors.New("the file is empty")
	}
	reader := io.NewSectionReader(file, 0, size)
	prefix := make([]byte, min(size, 512))
	if _, err := io.ReadFull(reader, prefix); err != nil {
		return domain.ImportFile{}, fmt.Errorf("reading file: %w", err)
	}
	reader = io.NewSectionReader(file, 0, size)
	start := bytes.TrimSpace(bytes.TrimPrefix(prefix, []byte{0xef, 0xbb, 0xbf}))
	var found domain.ImportFile
	var err error
	switch {
	case bytes.HasPrefix(start, []byte("PK")):
		found, err = readNotesZip(file, size)
	case bytes.HasPrefix(start, []byte("{")):
		found, err = readTransferJSON(reader)
	case bytes.Contains(bytes.ToUpper(start), []byte("NETSCAPE-BOOKMARK-FILE-1")):
		found, err = readBookmarks(reader)
	case strings.EqualFold(ending, "csv") || bytes.Contains(start, []byte(",")):
		found, err = readTransferCSV(reader)
	default:
		err = errors.New("choose a bookmarks HTML, links or notes CSV, Linkwy JSON, or Markdown notes ZIP file")
	}
	if err != nil {
		return domain.ImportFile{}, err
	}
	if err = prepareImport(&found); err != nil {
		return domain.ImportFile{}, err
	}
	return found, nil
}

func strictTransferJSON(data []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("reading Linkwy JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("the JSON has data after its value")
	}
	return nil
}

func readTransferJSON(reader io.Reader) (domain.ImportFile, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return domain.ImportFile{}, fmt.Errorf("reading JSON: %w", err)
	}
	if err := validateTransferJSONKeys(json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))), 0); err != nil {
		return domain.ImportFile{}, err
	}
	var keys map[string]json.RawMessage
	if err = strictTransferJSON(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), &keys); err != nil {
		return domain.ImportFile{}, fmt.Errorf("reading JSON keys: %w", err)
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	file := domain.ImportFile{}
	count := 0
	for _, key := range []string{"links", "notes", "catalogs", "documents"} {
		if _, ok := keys[key]; ok {
			count++
		}
	}
	if count != 1 {
		return file, errors.New("the JSON must hold exactly one of links, notes, catalogs or documents")
	}
	switch {
	case keys["links"] != nil:
		var shape domain.LinksFile
		err = strictTransferJSON(data, &shape)
		file.Kind = domain.ImportLinks
		file.Documents = shape.Links
		for i := range file.Documents {
			file.Documents[i].Type = domain.DocumentTypeLink
		}
	case keys["notes"] != nil:
		var notes []map[string]json.RawMessage
		if err = json.Unmarshal(keys["notes"], &notes); err != nil {
			return file, fmt.Errorf("reading notes: %w", err)
		}
		for _, note := range notes {
			if _, ok := note["content_plain"]; ok {
				return file, errors.New("this old library's HTML notes move through the Linkwy archive; use the library exporter")
			}
		}
		var shape domain.NotesFile
		err = strictTransferJSON(data, &shape)
		file.Kind = domain.ImportNotes
		file.Documents = shape.Notes
		for i := range file.Documents {
			file.Documents[i].Type = domain.DocumentTypeNote
		}
	case keys["catalogs"] != nil:
		var shape domain.CatalogsFile
		err = strictTransferJSON(data, &shape)
		file.Kind = domain.ImportCatalogs
		file.Catalogs = shape.Catalogs
	default:
		var shape domain.WorkpodFile
		err = strictTransferJSON(data, &shape)
		file.Kind = domain.ImportWorkpod
		file.Workpod = &shape
	}
	if err == nil {
		err = validateTransferJSONDocuments(keys, file.Kind)
	}
	return file, err
}

func readTransferCSV(reader io.Reader) (domain.ImportFile, error) {
	data, readErr := io.ReadAll(reader)
	if readErr != nil {
		return domain.ImportFile{}, fmt.Errorf("reading CSV: %w", readErr)
	}
	csvReader := csv.NewReader(bytes.NewReader(preserveCSVLines(data)))
	header, err := csvReader.Read()
	if err != nil {
		return domain.ImportFile{}, fmt.Errorf("reading CSV header: %w", err)
	}
	columns := map[string]int{}
	for i, name := range header {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
		if _, ok := columns[key]; ok {
			return domain.ImportFile{}, errors.New("the CSV repeats a column name")
		}
		columns[key] = i
	}
	value := func(row []string, names ...string) string {
		for _, name := range names {
			if i, ok := columns[name]; ok {
				text := row[i]
				if encoding, marked := columns[strings.ToLower(transferCSVEncodingColumn)]; marked && row[encoding] == transferCSVEncoding {
					// Marked exports escape both formula prefixes and literal apostrophes.
					if len(text) > 1 && text[0] == '\'' && strings.ContainsRune("'=+-@\t\r", rune(text[1])) {
						text = text[1:]
					}
				}
				return text
			}
		}
		return ""
	}
	_, notes := columns["content"]
	kind := domain.ImportLinks
	docType := domain.DocumentTypeLink
	if notes {
		kind = domain.ImportNotes
		docType = domain.DocumentTypeNote
	} else {
		hasURL := false
		for _, name := range []string{"url", "link", "href", "address"} {
			if _, ok := columns[name]; ok {
				hasURL = true
			}
		}
		if !hasURL {
			return domain.ImportFile{}, errors.New("the CSV needs URL, Link, Href or Address, or Content for notes")
		}
	}
	file := domain.ImportFile{Kind: kind}
	for {
		row, err := csvReader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return file, fmt.Errorf("reading CSV row: %w", err)
		}
		if len(file.Documents) >= domain.ImportMaxItems {
			return file, errors.New("a file may hold at most 10,000 items")
		}
		item := domain.TransferDocument{Type: docType, URL: value(row, "url", "link", "href", "address"), Title: value(row, "title", "name"), Description: value(row, "description", "excerpt", "note"), Content: value(row, "content"), Tags: transferTags(value(row, "tags"))}
		if value(row, strings.ToLower(transferTagsEncodingColumn)) == transferTagsEncoding {
			if err := json.Unmarshal([]byte(value(row, "tags")), &item.Tags); err != nil {
				return file, fmt.Errorf("reading Linkwy tags: %w", err)
			}
		}
		item.CreatedAt = transferDate(value(row, "created at", "created_at"))
		if path := value(row, "folder", "catalog"); path != "" {
			item.CatalogPath = strings.Split(path, "/")
		}
		file.Documents = append(file.Documents, item)
	}
	return file, nil
}

func transferTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var tags []string
	for tag := range strings.SplitSeq(raw, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func transferDate(raw string) time.Time { found, _ := time.Parse(time.RFC3339, raw); return found }

func readBookmarks(reader io.Reader) (domain.ImportFile, error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return domain.ImportFile{}, fmt.Errorf("reading bookmarks: %w", err)
	}
	file := domain.ImportFile{Kind: domain.ImportLinks}
	// Browser HTML omits DT end tags. Walk tokens in document order instead of relying on repaired ancestry.
	var tagErr error
	var walk func(*html.Node, []string)
	browserRoots := []string{"bookmarks bar", "bookmarks menu", "bookmarks toolbar", "other bookmarks", "mobile bookmarks", "unfiled bookmarks", "favorites"}
	walk = func(node *html.Node, path []string) {
		current := slices.Clone(path)
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type != html.ElementNode {
				continue
			}
			selection := goquery.NewDocumentFromNode(child).Selection
			switch child.Data {
			case "h3":
				name := strings.TrimSpace(selection.Text())
				if len(path) != 0 || !slices.Contains(browserRoots, strings.ToLower(name)) {
					current = append(slices.Clone(path), name)
					file.CatalogPaths = append(file.CatalogPaths, foldCatalogPath(current))
				}
			case "a":
				item := domain.TransferDocument{Type: domain.DocumentTypeLink, URL: selection.AttrOr("href", ""), Title: selection.Text(), Tags: transferTags(selection.AttrOr("tags", "")), CatalogPath: slices.Clone(path)}
				if raw, marked := selection.Attr("data-linkwy-tags"); marked {
					if err := json.Unmarshal([]byte(raw), &item.Tags); err != nil {
						tagErr = fmt.Errorf("reading Linkwy bookmark tags: %w", err)
					}
				}
				if stamp, e := strconv.ParseInt(selection.AttrOr("add_date", ""), 10, 64); e == nil {
					item.CreatedAt = time.Unix(stamp, 0).UTC()
				}

				file.Documents = append(file.Documents, item)
			case "dd":
				if len(file.Documents) > 0 {
					file.Documents[len(file.Documents)-1].Description = strings.TrimSpace(selection.Text())
				}
			case "dl":
				walk(child, current)
			default:
				walk(child, path)
			}
		}
	}
	walk(doc.Nodes[0], nil)
	return file, tagErr
}

func readNotesZip(reader io.ReaderAt, size int64) (domain.ImportFile, error) {
	entries, err := ReadZip(reader, size, NotesZipLimits(size))
	if err != nil {
		return domain.ImportFile{}, err
	}
	file := domain.ImportFile{Kind: domain.ImportNotes}
	for _, entry := range entries {
		if !strings.HasSuffix(strings.ToLower(entry.Name), ".md") {
			return file, fmt.Errorf("%q is not a Markdown note", entry.Name)
		}
		text := string(entry.Data)
		item := domain.TransferDocument{Type: domain.DocumentTypeNote, Title: strings.TrimSuffix(entry.Name, ".md")}
		if strings.HasPrefix(text, "---\n") || strings.HasPrefix(text, "---\r\n") {
			lineEnd := strings.IndexByte(text, '\n')
			rest := text[lineEnd+1:]
			end := -1
			offset := 0
			for _, line := range strings.SplitAfter(rest, "\n") {
				if strings.TrimRight(line, "\r\n") == "---" {
					end = offset
					offset += len(line)
					break
				}
				offset += len(line)
			}
			if end < 0 {
				return file, fmt.Errorf("%q has unclosed front matter", entry.Name)
			}
			var meta struct {
				Title     string    `yaml:"title"`
				Tags      []string  `yaml:"tags"`
				CreatedAt time.Time `yaml:"created_at"`
				UpdatedAt time.Time `yaml:"updated_at"`
			}
			decoder := yaml.NewDecoder(strings.NewReader(rest[:end]))
			decoder.KnownFields(true)
			if err := decoder.Decode(&meta); err != nil {
				return file, fmt.Errorf("reading %q front matter: %w", entry.Name, err)
			}
			item.Title, item.Tags, item.CreatedAt, item.UpdatedAt = meta.Title, meta.Tags, meta.CreatedAt, meta.UpdatedAt
			text = rest[offset:]
		}
		item.Content = text
		file.Documents = append(file.Documents, item)
	}
	return file, nil
}

func transferClip(text string, limit int, cut *int) string {
	if len(text) <= limit {
		return text
	}
	*cut++
	text = text[:limit]
	for !utf8.ValidString(text) && len(text) > 0 {
		text = text[:len(text)-1]
	}
	return text
}

func prepareTransferDocument(item *domain.TransferDocument) {
	item.Title = transferClip(item.Title, 250, &item.Truncated)
	item.URL = transferClip(strings.TrimSpace(item.URL), domain.LinkAddressMax, &item.Truncated)
	item.Description = transferClip(item.Description, 2000, &item.Truncated)
	for i, tag := range item.Tags {
		item.Tags[i] = transferClip(strings.TrimSpace(tag), 25, &item.Truncated)
	}
	item.CatalogPath = foldCatalogPath(item.CatalogPath)
	for i, name := range item.CatalogPath {
		item.CatalogPath[i] = transferClip(strings.TrimSpace(name), 100, &item.Truncated)
	}
	if !utf8.ValidString(item.Title + item.Description + item.Content + strings.Join(item.Tags, "")) {
		item.Refusal = "The text is not UTF-8"
		return
	}
	switch item.Type {
	case domain.DocumentTypeLink:
		// Unlike the manual form, an import must explicitly name a web scheme.
		if !strings.HasPrefix(strings.ToLower(item.URL), "http://") && !strings.HasPrefix(strings.ToLower(item.URL), "https://") {
			item.Refusal = "Only http and https addresses are imported"
			return
		}
		address, err := domain.NormalizeAddress(item.URL)
		if err != nil {
			item.Refusal = "Invalid web address"
			return
		}
		item.URL = address
		item.Domain = domain.SiteOf(address)
	case domain.DocumentTypeNote:
		if len(item.Content) > 50000 {
			item.Refusal = "The note exceeds 50,000 bytes; its text was kept whole"
		}
	case domain.DocumentTypeHeader:
		if strings.TrimSpace(item.Title) == "" {
			item.Refusal = "A header needs a title"
		}
	default:
		item.Refusal = "Unknown document type"
	}
}

func prepareImport(file *domain.ImportFile) error {
	count := len(file.Documents) + len(file.CatalogPaths)
	var noteIDs transferNoteIDs
	for i, path := range file.CatalogPaths {
		file.CatalogPaths[i] = foldCatalogPath(path)
		for j, name := range file.CatalogPaths[i] {
			cut := 0
			file.CatalogPaths[i][j] = transferClip(strings.TrimSpace(name), 100, &cut)
		}
	}
	for i := range file.Documents {
		if err := noteIDs.prepare(&file.Documents[i], false); err != nil {
			return err
		}
	}
	var catalogs func([]domain.TransferCatalog, int) error
	catalogs = func(items []domain.TransferCatalog, level int) error {
		if level > 4 && len(items) > 0 {
			return errors.New("a catalog tree has at most five levels")
		}
		for i := range items {
			item := &items[i]
			count++
			cut := 0
			item.Name = transferClip(strings.TrimSpace(item.Name), 100, &cut)
			if item.Name == "" {
				return errors.New("a catalog needs a name")
			}
			if item.Color == "" {
				item.Color = domain.ColorGray
			}
			if !item.Color.IsValid() {
				return errors.New("unknown catalog colour")
			}
			if err := (domain.IconParams{Icon: item.Icon}).Validate(); err != nil {
				return fmt.Errorf("catalog icon: %w", err)
			}
			for j, tag := range item.Tags {
				item.Tags[j] = transferClip(strings.TrimSpace(tag), 25, &cut)
			}
			count += len(item.Documents) + len(item.Rules) + len(item.Tags)
			for j := range item.Rules {
				rule := &item.Rules[j]
				rule.MatchPattern = transferClip(rule.MatchPattern, 500, &cut)
				if _, err := domain.ValidatePattern(rule.MatchPattern); err != nil {
					return fmt.Errorf("catalog rule: %w", err)
				}
				if !rule.MatchType.IsValid() {
					return errors.New("unknown rule match type")
				}
			}
			item.Truncated += cut
			for j := range item.Documents {
				if err := noteIDs.prepare(&item.Documents[j], file.Kind == domain.ImportCatalogs); err != nil {
					return err
				}
			}
			if err := catalogs(item.Subcatalogs, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := catalogs(file.Catalogs, 0); err != nil {
		return err
	}
	if file.Workpod != nil {
		count++
		if strings.TrimSpace(file.Workpod.Name) == "" {
			file.Workpod.Name = "Imported workpod"
		}
		cut := 0
		file.Workpod.Name = transferClip(file.Workpod.Name, 150, &cut)
		if file.Workpod.Color == "" {
			file.Workpod.Color = domain.ColorGray
		}
		if !file.Workpod.Color.IsValid() {
			return errors.New("unknown workpod colour")
		}
		if err := (domain.IconParams{Icon: file.Workpod.Icon}).Validate(); err != nil {
			return fmt.Errorf("workpod icon: %w", err)
		}
		file.Workpod.Truncated += cut
		count += len(file.Workpod.Documents)
		slices.SortStableFunc(file.Workpod.Documents, func(a, b domain.TransferDocument) int { return a.Order - b.Order })
		for i := range file.Workpod.Documents {
			if err := noteIDs.prepare(&file.Workpod.Documents[i], false); err != nil {
				return err
			}
		}
	}
	if count > domain.ImportMaxItems {
		return errors.New("a file may hold at most 10,000 items")
	}
	return nil
}

// preserveCSVLines doubles CR only inside quoted fields before CRLF. encoding/csv removes
// one CR in that position, leaving Markdown's original bytes intact.
func preserveCSVLines(data []byte) []byte {
	result := make([]byte, 0, len(data))
	quoted := false
	for i := 0; i < len(data); i++ {
		b := data[i]
		if b == '"' {
			if quoted && i+1 < len(data) && data[i+1] == '"' {
				result = append(result, b, b)
				i++
				continue
			}
			quoted = !quoted
		}
		if quoted && b == '\r' && i+1 < len(data) && data[i+1] == '\n' {
			result = append(result, '\r')
		}
		result = append(result, b)
	}
	return result
}

func foldCatalogPath(path []string) []string {
	clean := make([]string, 0, len(path))
	for _, name := range path {
		if name = strings.TrimSpace(name); name != "" {
			clean = append(clean, name)
		}
	}
	if len(clean) <= 5 {
		return clean
	}
	return append(clean[:4], clean[len(clean)-1])
}

// transferNoteIDs captures catalog note identities only when a document actually declares one.
type transferNoteIDs struct {
	seen map[string]domain.TransferDocument
}

func (ids *transferNoteIDs) prepare(row *domain.TransferDocument, allowed bool) error {
	if row.NoteID != "" && !allowed {
		return errors.New("note_id is only allowed in catalog documents")
	}
	prepareTransferDocument(row)
	if row.NoteID == "" {
		return nil
	}
	if ids.seen == nil {
		ids.seen = make(map[string]domain.TransferDocument)
	}
	return validateTransferNoteID(*row, ids.seen)
}

// validateTransferNoteID rejects conflicting records within the catalog traversal.
func validateTransferNoteID(row domain.TransferDocument, seen map[string]domain.TransferDocument) error {
	if row.Type != domain.DocumentTypeNote || len(row.NoteID) > 100 || !utf8.ValidString(row.NoteID) {
		return errors.New("a file-local note identity must belong to a note and be at most 100 bytes")
	}
	if previous, exists := seen[row.NoteID]; exists {
		if previous.Title != row.Title || previous.Description != row.Description || previous.Content != row.Content ||
			!previous.CreatedAt.Equal(row.CreatedAt) || !previous.UpdatedAt.Equal(row.UpdatedAt) || !slices.Equal(previous.Tags, row.Tags) {
			return fmt.Errorf("note identity %q describes different notes", row.NoteID)
		}
	} else {
		seen[row.NoteID] = row
	}
	return nil
}

// validateTransferJSONDocuments keeps document fields and kinds within their enclosing format.
// The union remains available to writers, including metadata emitted by earlier builds.
func validateTransferJSONDocuments(keys map[string]json.RawMessage, kind domain.ImportKind) error {
	var rows []map[string]json.RawMessage
	key := string(kind)
	if kind == domain.ImportWorkpod {
		key = "documents"
	}
	if kind == domain.ImportCatalogs {
		var catalogs []map[string]json.RawMessage
		if err := json.Unmarshal(keys["catalogs"], &catalogs); err != nil {
			return err
		}
		return validateCatalogJSONDocuments(catalogs, 0)
	}
	if err := json.Unmarshal(keys[key], &rows); err != nil {
		return err
	}
	for _, row := range rows {
		if err := validateTransferJSONDocument(row, kind); err != nil {
			return err
		}
	}
	return nil
}

func validateCatalogJSONDocuments(catalogs []map[string]json.RawMessage, level int) error {
	if level > 4 && len(catalogs) > 0 {
		return errors.New("a catalog tree has at most five levels")
	}
	for _, catalog := range catalogs {
		if catalog == nil {
			return errors.New("a catalog must be a JSON object")
		}
		var rows []map[string]json.RawMessage
		if raw := catalog["documents"]; raw != nil {
			if err := json.Unmarshal(raw, &rows); err != nil {
				return err
			}
		}
		for _, row := range rows {
			if err := validateTransferJSONDocument(row, domain.ImportCatalogs); err != nil {
				return err
			}
		}
		if raw := catalog["subcatalogs"]; raw != nil {
			var children []map[string]json.RawMessage
			if err := json.Unmarshal(raw, &children); err != nil {
				return err
			}
			if err := validateCatalogJSONDocuments(children, level+1); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateTransferJSONDocument(row map[string]json.RawMessage, kind domain.ImportKind) error {
	if row == nil {
		return errors.New("a document must be a JSON object")
	}
	var docType domain.DocumentType
	if raw, exists := row["type"]; exists {
		if err := json.Unmarshal(raw, &docType); err != nil {
			return err
		}
	} else {
		switch kind {
		case domain.ImportLinks:
			docType = domain.DocumentTypeLink
		case domain.ImportNotes:
			docType = domain.DocumentTypeNote
		}
	}
	if (kind == domain.ImportLinks && docType != domain.DocumentTypeLink) ||
		(kind == domain.ImportNotes && docType != domain.DocumentTypeNote) ||
		(docType != domain.DocumentTypeLink && docType != domain.DocumentTypeNote && (kind != domain.ImportWorkpod || docType != domain.DocumentTypeHeader)) {
		return fmt.Errorf("document type %q is not allowed in %s", docType, kind)
	}
	allowed := map[string]bool{"type": true, "title": true, "description": true, "created_at": true, "updated_at": true}
	if kind == domain.ImportWorkpod {
		allowed["order"] = true
	}
	if docType != domain.DocumentTypeHeader {
		allowed["tags"] = true
	}
	switch docType {
	case domain.DocumentTypeLink:
		allowed["url"], allowed["domain"] = true, true
	case domain.DocumentTypeNote:
		allowed["content"] = true
		if kind == domain.ImportCatalogs {
			allowed["note_id"] = true
		}
	}
	for field := range row {
		if !allowed[field] {
			if field == "note_id" {
				return errors.New("note_id is only allowed in catalog documents")
			}
			return fmt.Errorf("field %q is not allowed for %s in %s", field, docType, kind)
		}
	}
	return nil
}

// validateTransferJSONKeys enforces the writer's exact field spelling before either decode pass.
// encoding/json's case-insensitive struct matching must not bypass the raw validation walk.
func validateTransferJSONKeys(decoder *json.Decoder, depth int) error {
	if depth > 32 {
		return errors.New("the JSON is nested too deeply")
	}
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("reading JSON fields: %w", err)
	}
	delimiter, container := token.(json.Delim)
	if !container {
		return nil
	}
	var fields map[string]bool
	if delimiter == '{' {
		fields = make(map[string]bool)
	}
	for decoder.More() {
		if delimiter == '{' {
			token, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("reading JSON field name: %w", err)
			}
			name, ok := token.(string)
			if !ok {
				return errors.New("a JSON field needs a name")
			}
			if fields[name] {
				return fmt.Errorf("JSON field %q is repeated", name)
			}
			fields[name] = true
			for _, char := range name {
				if (char < 'a' || char > 'z') && char != '_' {
					return fmt.Errorf("JSON field %q must use its lowercase spelling", name)
				}
			}
		}
		if err := validateTransferJSONKeys(decoder, depth+1); err != nil {
			return err
		}
	}
	if _, err := decoder.Token(); err != nil {
		return fmt.Errorf("closing JSON fields: %w", err)
	}
	return nil
}
