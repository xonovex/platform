// Package okf is the Open Knowledge Format v0.2 layer of a bundle: the files
// of a directory as concept documents with frontmatter, the reserved index.md
// and log.md files, and the conformance rules of the format. It knows no
// Workflow type. The files arrive as values and the YAML decoder as a port, so
// the package does no I/O.
package okf

import (
	"errors"
	"regexp"
	"sort"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// Version is the Open Knowledge Format version a bundle root declares.
const Version = "0.2"

// File is one markdown file of a bundle: its bundle-relative slash path and
// its text.
type File struct {
	Path string
	Text string
}

// Source holds the files of a bundle as values. Files holds every markdown
// regular file, Links every symbolic link and Directories every directory; the
// parents of files and links count as directories without being listed.
type Source struct {
	Files       []File
	Directories []string
	Links       []string
}

// BlockKind tells whether a file starts with a frontmatter block.
type BlockKind int

const (
	// Absent is a file whose first line is not a --- fence.
	Absent BlockKind = iota
	// Unclosed is a file whose opening fence has no closing fence.
	Unclosed
	// Present is a file with a complete frontmatter block.
	Present
)

// Block is the frontmatter split of a file. YAML ends every line with a line
// feed; FirstLine and BodyLine are file line numbers.
type Block struct {
	Kind      BlockKind
	YAML      string
	FirstLine int
	Body      string
	BodyLine  int
}

// Document is one file of a bundle. ID is the concept ID, the path without
// .md. Data is the frontmatter when it decodes to a mapping and nil otherwise;
// Problem is the decoding error, if any. Keys holds the source order of the
// keys of each mapping, by JSON Pointer.
type Document struct {
	Path      string
	ID        string
	Directory string
	Name      string
	Reserved  bool
	Block     Block
	Value     any
	Problem   *frontmatter.SyntaxError
	Data      map[string]any
	Lines     map[string]int
	Keys      map[string][]string
	Body      string
	BodyLine  int
}

// Bundle is a loaded bundle. Directories and Documents follow the order of a
// depth-first walk with sorted entries. Concepts holds the documents that are
// not reserved, by concept ID. Findings holds what loading found, such as a
// symbolic link that was not followed.
type Bundle struct {
	Directories []string
	Documents   []Document
	Concepts    map[string]Document
	Findings    []findings.Finding
}

var lineBreak = regexp.MustCompile(`\r\n?`)

func isReserved(name string) bool { return name == "index.md" || name == "log.md" }

// Split separates the frontmatter block of a text from its body.
func Split(text string) Block {
	lines := strings.Split(lineBreak.ReplaceAllString(strings.TrimPrefix(text, "\ufeff"), "\n"), "\n")
	if ecma.TrimEnd(lines[0]) != "---" {
		return Block{Kind: Absent}
	}
	for i := 1; i < len(lines); i++ {
		if ecma.TrimEnd(lines[i]) == "---" {
			var yaml strings.Builder
			for _, line := range lines[1:i] {
				yaml.WriteString(line)
				yaml.WriteByte('\n')
			}
			return Block{
				Kind:      Present,
				YAML:      yaml.String(),
				FirstLine: 2,
				Body:      strings.Join(lines[i+1:], "\n"),
				BodyLine:  i + 2,
			}
		}
	}
	return Block{Kind: Unclosed}
}

// Read turns one file into a document, decoding its frontmatter with decoder.
func Read(file File, decoder frontmatter.Decoder) Document {
	slash := strings.LastIndexByte(file.Path, '/')
	document := Document{
		Path:     file.Path,
		ID:       strings.TrimSuffix(file.Path, ".md"),
		Name:     file.Path[slash+1:],
		Block:    Split(file.Text),
		Lines:    map[string]int{},
		Body:     lineBreak.ReplaceAllString(file.Text, "\n"),
		BodyLine: 1,
	}
	if slash >= 0 {
		document.Directory = file.Path[:slash]
	}
	document.Reserved = isReserved(document.Name)
	if document.Block.Kind != Present {
		return document
	}
	document.Body, document.BodyLine = document.Block.Body, document.Block.BodyLine
	decoded, err := decoder.Decode(document.Block.YAML, document.Block.FirstLine)
	if err != nil {
		var syntax *frontmatter.SyntaxError
		if !errors.As(err, &syntax) {
			syntax = &frontmatter.SyntaxError{Line: document.Block.FirstLine, Message: err.Error()}
		}
		document.Problem = syntax
		return document
	}
	document.Value, document.Lines, document.Keys = decoded.Value, decoded.Lines, decoded.Keys
	if data, ok := decoded.Value.(map[string]any); ok {
		document.Data = data
	}
	return document
}

// walkLess orders paths by their segments, the order of a depth-first walk
// with sorted entries.
func walkLess(a, b string) bool {
	x, y := segments(a), segments(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		if c := ecma.Compare(x[i], y[i]); c != 0 {
			return c < 0
		}
	}
	return len(x) < len(y)
}

func segments(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

// Load reads every file of a source into a bundle.
func Load(source Source, decoder frontmatter.Decoder) Bundle {
	directories := map[string]bool{"": true}
	for _, directory := range source.Directories {
		directories[directory] = true
	}
	addAncestors := func(path string) {
		parts := strings.Split(path, "/")
		for count := 1; count < len(parts); count++ {
			directories[strings.Join(parts[:count], "/")] = true
		}
	}
	for _, file := range source.Files {
		addAncestors(file.Path)
	}
	for _, link := range source.Links {
		addAncestors(link)
	}
	bundle := Bundle{Concepts: map[string]Document{}}
	for directory := range directories {
		bundle.Directories = append(bundle.Directories, directory)
	}
	sort.Slice(bundle.Directories, func(i, j int) bool { return walkLess(bundle.Directories[i], bundle.Directories[j]) })
	files := append([]File(nil), source.Files...)
	sort.SliceStable(files, func(i, j int) bool { return walkLess(files[i].Path, files[j].Path) })
	for _, file := range files {
		document := Read(file, decoder)
		bundle.Documents = append(bundle.Documents, document)
		if !document.Reserved {
			bundle.Concepts[document.ID] = document
		}
	}
	for _, link := range source.Links {
		bundle.Findings = append(bundle.Findings, report.Warning(report.OKF, link, 1, "symbolic link is not followed"))
	}
	return bundle
}

// LineOf returns the line of the value at a JSON Pointer, or of its nearest
// located ancestor, or 1.
func (d Document) LineOf(pointer string) int {
	for {
		if line, ok := d.Lines[pointer]; ok {
			return line
		}
		if pointer == "" {
			return 1
		}
		pointer = pointer[:strings.LastIndexByte(pointer, '/')]
	}
}

// Ordered returns the frontmatter with every mapping as an ecma.Object in
// source order, the order the reference validator reads an object in.
func (d Document) Ordered() any { return d.ordered(d.Value, "") }

func (d Document) ordered(value any, at string) any {
	switch v := value.(type) {
	case map[string]any:
		order, known := d.Keys[at]
		if !known {
			order = ecma.Keys(v)
		}
		object := &ecma.Object{Order: order, Values: make(map[string]any, len(v))}
		for key, item := range v {
			object.Values[key] = d.ordered(item, pointer.Key(at, key))
		}
		return object
	case []any:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = d.ordered(item, pointer.Index(at, i))
		}
		return items
	}
	return value
}

// Type returns the trimmed type of a document, or "" when it has none.
func (d Document) Type() string {
	if value, ok := d.Data["type"].(string); ok {
		return ecma.Trim(value)
	}
	return ""
}

// SortedIDs returns the concept IDs of a bundle in UTF-16 order.
func (b Bundle) SortedIDs() []string {
	ids := make([]string, 0, len(b.Concepts))
	for id := range b.Concepts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ecma.Less(ids[i], ids[j]) })
	return ids
}
