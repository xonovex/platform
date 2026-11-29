// Package markdown renders the body of a bundle document to HTML for the
// viewer. A body comes from a file the viewer does not trust, so raw HTML in it
// is never rendered, and a Resolver decides where every link and image goes:
// a link to another site carries rel="noreferrer", and an image is shown only
// from a source the Resolver gives. It also lists the headings of the body
// with the ids it gives them, for navigation inside the same document.
package markdown

import (
	"bytes"
	"html/template"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
)

// Link is where a link of a body goes. An empty Href renders the text of the
// link without a link. External marks a link to another site.
type Link struct {
	Href     string
	External bool
}

// ImageKind tells how an image of a body is shown.
type ImageKind int

const (
	// NoImage shows the alternative text of the image in its place.
	NoImage ImageKind = iota
	// Shown shows the image from the Source of the Image.
	Shown
	// Pointer shows, in place of the image, the hint to fetch the file the
	// checkout holds as a Git LFS pointer.
	Pointer
)

// Image is how an image of a body is shown.
type Image struct {
	Kind   ImageKind
	Source string
}

// Entry is the record of the page that a numbered entry of a body names:
// the id that the entry takes, and the link back to the record with its
// text. An Entry without an ID names no record.
type Entry struct {
	ID   string
	Back string
	Text string
}

// Resolver resolves the destinations of the links and images of a body, as
// the body writes them, and the record that a numbered entry of the body
// names: an item of an ordered list of the top level, by its number.
type Resolver interface {
	Link(destination string) Link
	Image(destination string) Image
	Entry(number int) Entry
}

// Heading is one entry of the outline of a body: its level as the body writes
// it, its text without markup and the id of the rendered heading.
type Heading struct {
	Level int
	Text  string
	ID    string
}

// Rendered is a body rendered to HTML with its outline.
type Rendered struct {
	HTML    template.HTML
	Outline []Heading
}

// PointerHint is the text a page shows in place of a diagram that the
// checkout holds as a Git LFS pointer.
const PointerHint = "diagram not fetched; run git lfs pull"

// engine renders without the unsafe option, so raw HTML of a body becomes a
// comment that says it was omitted, and a dangerous URL scheme renders empty.
var engine = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.NewFootnote(extension.WithFootnoteBacklinkHTML("back to the text")),
	),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(hintRenderer{}, 500), util.Prioritized(scrollRenderer{}, 500), util.Prioritized(codeRenderer{}, 500))),
)

// Part is the part of a body that a page shows in one place.
type Part int

const (
	// Whole is the whole body, under a heading of the page.
	Whole Part = iota
	// Opening is the first section of a body that opens with a heading,
	// without that heading: the page shows the heading as the title of a
	// part of its own.
	Opening
	// Rest is the body after its opening section. Its headings continue at
	// the level of the heading of that section, so each of them is a part of
	// the page as the opening section is.
	Rest
)

// Section is the opening section of a body: its heading, and whether more
// of the body follows it.
type Section struct {
	Heading Heading
	More    bool
}

// Render renders the part of the Markdown body with the resolver. The
// headings of the whole body move so that the shallowest of them has level
// 3, one below the heading of the page around the body, whatever level the
// body starts at. Those of the opening section and of the rest move so that
// the heading of the opening section has level 2, a part of the page, and no
// heading has a level above it.
func Render(markdown string, r Resolver, part Part) Rendered {
	source, document, outline := parse(markdown, r, part)
	var out bytes.Buffer
	// A buffer takes every write, and no node renderer returns an error.
	_ = engine.Renderer().Render(&out, source, document)
	// The engine escapes the text of the body and renders none of its HTML.
	return Rendered{HTML: template.HTML(out.String()), Outline: outline}
}

// Outline returns the outline that Render gives the part of the markdown,
// without rendering it.
func Outline(markdown string, r Resolver, part Part) []Heading {
	_, _, outline := parse(markdown, r, part)
	return outline
}

// Entries returns the entries that the body gives an id, in their order: for
// each number that names a record, the first item with that number.
func Entries(markdown string, r Resolver) []Entry {
	source := []byte(markdown)
	document := engine.Parser().Parse(text.NewReader(source), parser.WithContext(parser.NewContext()))
	var out []Entry
	for _, e := range numbered(document, r) {
		out = append(out, e.entry)
	}
	return out
}

// OpeningOf returns the opening section of a body. A body has one when its
// first block is a heading with a text, and a block follows that heading
// before the next heading of the same or a higher level.
func OpeningOf(markdown string, r Resolver) (Section, bool) {
	source, document := rewritten(markdown, r)
	opening, rest := sections(document, source)
	if opening == nil {
		return Section{}, false
	}
	id, _ := opening.AttributeString("id")
	return Section{Heading: Heading{Level: opening.Level, Text: plain(opening, source), ID: string(id.([]byte))}, More: rest != nil}, true
}

// parse parses the markdown, resolves its links and images, gives every
// heading of the whole body its id and keeps the part. The ids depend on the
// resolved images, so the outline needs the same resolver as the rendering.
func parse(markdown string, r Resolver, part Part) ([]byte, ast.Node, []Heading) {
	source, document := rewritten(markdown, r)
	levels := keep(document, source, part)
	kept := map[int]heading{}
	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering {
			id, _ := h.AttributeString("id")
			if lines := h.Lines(); lines.Len() > 0 {
				kept[bytes.Count(source[:lines.At(0).Start], []byte("\n"))+1] = heading{text: plain(h, source), id: string(id.([]byte))}
			}
			h.Level = min(max(h.Level+levels, 2), 6)
		}
		return ast.WalkContinue, nil
	})
	var outline []Heading
	for _, h := range body.Outline(markdown) {
		if heading, found := kept[h.Line]; found {
			outline = append(outline, Heading{Level: h.Level, Text: heading.text, ID: heading.id})
		}
	}
	return source, document, outline
}

// heading is a rendered heading by the line of the body it starts on.
type heading struct{ text, id string }

// rewritten is the parsed markdown with its links and images resolved and
// an id on every heading.
func rewritten(markdown string, r Resolver) ([]byte, ast.Node) {
	source := []byte(markdown)
	document := engine.Parser().Parse(text.NewReader(source), parser.WithContext(parser.NewContext()))
	rewrite(document, source, r)
	return source, document
}

// sections returns the heading that opens the document and the first block
// of the rest, nil when the body ends with the opening section. The heading
// is nil when the document has no opening section.
func sections(document ast.Node, source []byte) (*ast.Heading, ast.Node) {
	opening, ok := document.FirstChild().(*ast.Heading)
	if !ok || plain(opening, source) == "" {
		return nil, nil
	}
	rest := opening.NextSibling()
	for ; rest != nil; rest = rest.NextSibling() {
		if h, ok := rest.(*ast.Heading); ok && h.Level <= opening.Level {
			break
		}
	}
	if rest == opening.NextSibling() {
		return nil, nil
	}
	return opening, rest
}

// keep removes from the document every block outside the part, and returns
// how many levels the headings of the part move down.
func keep(document ast.Node, source []byte, part Part) int {
	opening, rest := sections(document, source)
	switch {
	case part == Opening && opening == nil:
		document.RemoveChildren(document)
	case part == Opening:
		for rest != nil {
			next := rest.NextSibling()
			document.RemoveChild(document, rest)
			rest = next
		}
		document.RemoveChild(document, opening)
		return 2 - opening.Level
	case part == Rest && opening != nil:
		for n := document.FirstChild(); n != rest; n = document.FirstChild() {
			document.RemoveChild(document, n)
		}
		return 2 - opening.Level
	}
	return 3 - shallowest(document)
}

// shallowest is the smallest level of a heading of the document.
func shallowest(document ast.Node) int {
	level := 6
	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering {
			level = min(level, h.Level)
		}
		return ast.WalkContinue, nil
	})
	return level
}

// backClass is the class of the link from an entry of a body back to the
// record that it names.
const backClass = "document-text__back"

// item is an item of a list with the record that it names.
type item struct {
	node  ast.Node
	entry Entry
}

// numbered returns the items of the ordered lists of the top level that name
// a record, each record at the first item with its number.
func numbered(document ast.Node, r Resolver) []item {
	var out []item
	taken := map[int]bool{}
	for block := document.FirstChild(); block != nil; block = block.NextSibling() {
		list, ok := block.(*ast.List)
		if !ok || !list.IsOrdered() {
			continue
		}
		number := list.Start
		for n := list.FirstChild(); n != nil; n = n.NextSibling() {
			if e := r.Entry(number); e.ID != "" && !taken[number] {
				taken[number] = true
				out = append(out, item{node: n, entry: e})
			}
			number++
		}
	}
	return out
}

// mark gives the item the id of its record and ends its first line with the
// link back to the record.
func mark(i item) {
	i.node.SetAttributeString("id", []byte(i.entry.ID))
	line := i.node.FirstChild()
	switch line.(type) {
	case *ast.Paragraph, *ast.TextBlock:
	default:
		line = ast.NewTextBlock()
		i.node.InsertBefore(i.node, i.node.FirstChild(), line)
	}
	back := ast.NewLink()
	back.Destination = []byte(i.entry.Back)
	back.SetAttributeString("class", []byte(backClass))
	back.AppendChild(back, ast.NewString([]byte(i.entry.Text)))
	line.AppendChild(line, ast.NewString([]byte(" ")))
	line.AppendChild(line, back)
}

// rewrite resolves the links and images of the document, gives each heading
// an id, puts each table in a box that scrolls and marks each entry that
// names a record.
func rewrite(document ast.Node, source []byte, r Resolver) {
	var images []*ast.Image
	var links []ast.Node
	var headings []*ast.Heading
	var tables []*east.Table
	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch node := n.(type) {
			case *ast.Image:
				images = append(images, node)
			case *ast.Link, *ast.AutoLink:
				links = append(links, node)
			case *ast.Heading:
				headings = append(headings, node)
			case *east.Table:
				tables = append(tables, node)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, image := range images {
		resolveImage(image, source, r)
	}
	for _, link := range links {
		resolveLink(link, source, r)
	}
	for _, table := range tables {
		box := &scroll{}
		table.Parent().ReplaceChild(table.Parent(), table, box)
		box.AppendChild(box, table)
	}
	used := map[string]bool{}
	for _, h := range headings {
		h.SetAttributeString("id", []byte(unique(used, headingPrefix+slug(plain(h, source)))))
	}
	for _, i := range numbered(document, r) {
		mark(i)
	}
}

func resolveImage(image *ast.Image, source []byte, r Resolver) {
	shown := r.Image(string(image.Destination))
	switch shown.Kind {
	case Shown:
		image.Destination = []byte(shown.Source)
	case Pointer:
		image.Parent().ReplaceChild(image.Parent(), image, &hint{alt: plain(image, source)})
	default:
		unwrap(image)
	}
}

func resolveLink(n ast.Node, source []byte, r Resolver) {
	link, ok := n.(*ast.Link)
	if !ok {
		auto := n.(*ast.AutoLink)
		destination := string(auto.URL(source))
		if auto.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(strings.ToLower(destination), "mailto:") {
			destination = "mailto:" + destination
		}
		link = ast.NewLink()
		link.Destination = []byte(destination)
		link.AppendChild(link, ast.NewString(auto.Label(source)))
		auto.Parent().ReplaceChild(auto.Parent(), auto, link)
	}
	target := r.Link(string(link.Destination))
	if target.Href == "" {
		unwrap(link)
		return
	}
	link.Destination = []byte(target.Href)
	if target.External {
		link.SetAttributeString("rel", []byte("noreferrer"))
	}
}

// unwrap replaces a node with its children.
func unwrap(n ast.Node) {
	parent := n.Parent()
	for child := n.FirstChild(); child != nil; child = n.FirstChild() {
		parent.InsertBefore(parent, n, child)
	}
	parent.RemoveChild(parent, n)
}

// plain is the text of a node without markup.
func plain(n ast.Node, source []byte) string {
	var out strings.Builder
	_ = ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch leaf := child.(type) {
			case *ast.Text:
				out.Write(leaf.Value(source))
				if leaf.SoftLineBreak() || leaf.HardLineBreak() {
					out.WriteByte(' ')
				}
			case *ast.String:
				out.Write(leaf.Value)
			}
		}
		return ast.WalkContinue, nil
	})
	return out.String()
}

// headingPrefix starts the id of every heading of a body, so no heading
// takes the id of a part of the page around the body.
const headingPrefix = "section-"

// Anchor is the id that a heading of a body takes for the fragment that a
// link of a body names, as the slug of its text.
func Anchor(fragment string) string { return headingPrefix + slug(fragment) }

// slug keeps the letters and digits of a text in lower case and joins each
// run of them with a hyphen.
func slug(s string) string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.Join(words, "-")
}

// unique returns base, or base with the first number that makes it an id no
// other heading has, and marks the id taken. A base that ends in a hyphen,
// from a heading without a letter or a digit, always takes a number.
func unique(used map[string]bool, base string) string {
	id := base
	for n := 2; strings.HasSuffix(id, "-") || used[id]; n++ {
		id = strings.TrimSuffix(base, "-") + "-" + strconv.Itoa(n)
	}
	used[id] = true
	return id
}

// hint is the inline node that stands in for a diagram the checkout holds as
// a Git LFS pointer.
type hint struct {
	ast.BaseInline
	alt string
}

var hintKind = ast.NewNodeKind("LFSPointerHint")

func (h *hint) Kind() ast.NodeKind { return hintKind }

func (h *hint) Dump(source []byte, level int) { ast.DumpHelper(h, source, level, nil, nil) }

type hintRenderer struct{}

func (hintRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(hintKind, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(`<span class="lfs-hint">`)
			if alt := n.(*hint).alt; alt != "" {
				_, _ = w.WriteString(template.HTMLEscapeString(alt) + ": ")
			}
			_, _ = w.WriteString(PointerHint + "</span>")
		}
		return ast.WalkContinue, nil
	})
}

// scroll is the block node around a table: a box that scrolls on its own, so
// a wide table never makes the page wider than the screen.
type scroll struct {
	ast.BaseBlock
}

var scrollKind = ast.NewNodeKind("TableScroll")

func (s *scroll) Kind() ast.NodeKind { return scrollKind }

func (s *scroll) Dump(source []byte, level int) { ast.DumpHelper(s, source, level, nil, nil) }

// codeRenderer renders a block of code as a box that takes the keyboard
// focus: a line of code does not wrap, so the box scrolls on its own, and a
// reader without a pointer must be able to scroll it.
type codeRenderer struct{}

func (codeRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	block := func(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			_, _ = w.WriteString("</code></pre>\n")
			return ast.WalkContinue, nil
		}
		_, _ = w.WriteString(`<pre role="group" tabindex="0" aria-label="Code"><code>`)
		lines := n.Lines()
		for i := range lines.Len() {
			line := lines.At(i)
			_, _ = w.Write(util.EscapeHTML(line.Value(source)))
		}
		return ast.WalkContinue, nil
	}
	r.Register(ast.KindFencedCodeBlock, block)
	r.Register(ast.KindCodeBlock, block)
}

type scrollRenderer struct{}

func (scrollRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(scrollKind, func(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			// The box takes the keyboard focus, so a reader without a pointer
			// can scroll it.
			_, _ = w.WriteString(`<div class="document-text__table" role="group" tabindex="0" aria-label="Table">` + "\n")
		} else {
			_, _ = w.WriteString("</div>\n")
		}
		return ast.WalkContinue, nil
	})
}
