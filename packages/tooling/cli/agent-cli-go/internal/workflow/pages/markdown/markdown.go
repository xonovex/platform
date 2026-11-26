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

// Resolver resolves the destinations of the links and images of a body, as
// the body writes them.
type Resolver interface {
	Link(destination string) Link
	Image(destination string) Image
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
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(hintRenderer{}, 500))),
)

// Render renders the Markdown body with the resolver. The headings move one
// level down, because the title of the document is the one top heading of
// the page.
func Render(markdown string, r Resolver) Rendered {
	source := []byte(markdown)
	document := engine.Parser().Parse(text.NewReader(source), parser.WithContext(parser.NewContext()))
	ids := rewrite(document, source, r)
	var out bytes.Buffer
	// A buffer takes every write, and no node renderer returns an error.
	_ = engine.Renderer().Render(&out, source, document)
	// The engine escapes the text of the body and renders none of its HTML.
	rendered := Rendered{HTML: template.HTML(out.String())}
	for _, h := range body.Outline(markdown) {
		if heading, found := ids[h.Line]; found {
			rendered.Outline = append(rendered.Outline, Heading{Level: h.Level, Text: heading.text, ID: heading.id})
		}
	}
	return rendered
}

// heading is a rendered heading by the line of the body it starts on.
type heading struct{ text, id string }

// rewrite resolves the links and images of the document, gives each heading
// an id and moves it one level down. It returns the headings by line.
func rewrite(document ast.Node, source []byte, r Resolver) map[int]heading {
	var images []*ast.Image
	var links []ast.Node
	var headings []*ast.Heading
	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch node := n.(type) {
			case *ast.Image:
				images = append(images, node)
			case *ast.Link, *ast.AutoLink:
				links = append(links, node)
			case *ast.Heading:
				headings = append(headings, node)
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
	out := map[int]heading{}
	used := map[string]bool{}
	for _, h := range headings {
		label := plain(h, source)
		id := unique(used, headingPrefix+slug(label))
		h.SetAttributeString("id", []byte(id))
		h.Level = min(h.Level+1, 6)
		if lines := h.Lines(); lines.Len() > 0 {
			out[bytes.Count(source[:lines.At(0).Start], []byte("\n"))+1] = heading{text: label, id: id}
		}
	}
	return out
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
