// Package route is the URL scheme of the workflow viewer. It names every page
// by a Page key, parses the URL path of a request into the key, builds the URL
// of each kind of page and of each other resource, and escapes what it joins.
// It is pure: the server and the page renderer share it and know nothing of
// each other.
//
// The URL scheme of the pages of a bundle, below its base: the base of a lone
// bundle is empty and that of a member of a family is /<name>.
//
//	<base>/              the overview
//	<base>/<section>/    a page of one type, such as /decisions/
//	<base>/flow/         the flow of the documents, with the view in its query
//	<base>/<concept ID>  the page of a document, such as /decisions/web-pages-epb2
//
// A concept ID never ends in a slash, so no document page has the URL of a
// section page or of the flow page. The plan and the close-out are one document each, so the page
// of the document is the page of its type. The page of a family is /.
package route

import (
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// The fixed paths of the viewer. Every other path is a page.
const (
	// Events streams a server-sent event for each new Snapshot.
	Events = "/_/events"
	// Check runs a tree check and returns to a page.
	Check = "/_/check"
	// Assets is the prefix of the stylesheet, the scripts and the fonts that
	// the pages load.
	Assets = "/_/assets/"
	// Files is the prefix of the diagram files.
	Files = "/_/files/"
)

// Kind is the kind of a page.
type Kind int

const (
	// Family is the page of a family, which follows its roadmap.
	Family Kind = iota + 1
	// Overview is the page of a bundle that opens it.
	Overview
	// Section is the page of the documents of one type of a bundle.
	Section
	// Document is the page of one document of a bundle.
	Document
	// Flow is the page of the flow of the documents of a bundle.
	Flow
)

// Slug is the path element of a section page.
type Slug string

// The sections of a bundle, in the order of its navigation. Findings lists the
// findings of the latest read.
const (
	Research   Slug = "research"
	Decisions  Slug = "decisions"
	Critiques  Slug = "critiques"
	Work       Slug = "work"
	Validation Slug = "verdicts"
	Delivery   Slug = "deliveries"
	Log        Slug = "log"
	Diagrams   Slug = "diagrams"
	Findings   Slug = "findings"
)

// diagramsDir is the directory of a bundle that holds the diagram files the
// scheme serves.
const diagramsDir = "diagrams"

var slugs = map[Slug]bool{
	Research: true, Decisions: true, Critiques: true, Work: true, Validation: true,
	Delivery: true, Log: true, Diagrams: true, Findings: true,
}

// flowSlug is the path element of the flow page.
const flowSlug = "flow"

// Page is the key of a page: its kind, the member of the family that holds it
// (empty for a lone bundle), and for a Section page its slug, for a Document
// page its concept ID or for the Flow page its view.
type Page struct {
	Kind     Kind
	Bundle   string
	Section  Slug
	Document workflow.ConceptID
	View     FlowView
}

// Parse returns the page at the decoded URL path. family tells whether the
// viewer shows a family, whose first path element then names a member. It
// reports false for a path that is no page of the scheme. Whether the bundle or
// the document exists is for the renderer to say.
func Parse(p string, family bool) (Page, bool) {
	if !strings.HasPrefix(p, "/") {
		return Page{}, false
	}
	if !family {
		return inBundle("", p)
	}
	if p == "/" {
		return Page{Kind: Family}, true
	}
	member, rest, _ := strings.Cut(p[1:], "/")
	if member == "" || !strings.HasPrefix(p, "/"+member+"/") {
		return Page{}, false
	}
	return inBundle(member, "/"+rest)
}

// inBundle parses the path p below the base of the bundle.
func inBundle(bundle, p string) (Page, bool) {
	rest := p[1:]
	switch {
	case rest == "":
		return Page{Kind: Overview, Bundle: bundle}, true
	case rest == flowSlug+"/":
		return Page{Kind: Flow, Bundle: bundle}, true
	case strings.HasSuffix(rest, "/"):
		slug := Slug(strings.TrimSuffix(rest, "/"))
		return Page{Kind: Section, Bundle: bundle, Section: slug}, slugs[slug]
	}
	return Page{Kind: Document, Bundle: bundle, Document: workflow.ConceptID(rest)}, true
}

// URL is the URL of the page: its path, and for the Flow page the query of
// the canonical form of its view.
func (p Page) URL() string {
	switch p.Kind {
	case Flow:
		if q := p.View.query(); q != "" {
			return base(p.Bundle) + "/" + flowSlug + "/?" + q
		}
		return base(p.Bundle) + "/" + flowSlug + "/"
	case Overview:
		return base(p.Bundle) + "/"
	case Section:
		return base(p.Bundle) + "/" + string(p.Section) + "/"
	case Document:
		return base(p.Bundle) + "/" + escapePath(string(p.Document))
	}
	return "/"
}

// base is the URL path that every page of the bundle starts with.
func base(bundle string) string {
	if bundle == "" {
		return ""
	}
	return "/" + escapePath(bundle)
}

// CheckURL runs the tree check of the item of the bundle, or of every item
// when item is empty, and returns to the page at back.
func CheckURL(bundle string, item workflow.ConceptID, back string) string {
	query := "?bundle=" + escapeComponent(bundle)
	if item != "" {
		query += "&item=" + escapeComponent(string(item))
	}
	return Check + query + "&return=" + escapeComponent(back)
}

// ParseCheck returns the bundle, the item and the page to return to that a
// request of Check names, each empty when the query leaves it out.
func ParseCheck(query url.Values) (bundle string, item workflow.ConceptID, back string) {
	return query.Get("bundle"), workflow.ConceptID(query.Get("item")), query.Get("return")
}

// EventsURL is the URL of the event stream for a page that shows the version:
// the stream names every later version.
func EventsURL(version uint64) string {
	return Events + "?since=" + strconv.FormatUint(version, 10)
}

// ParseEvents returns the version that a request of Events says its page
// shows, empty when the query leaves it out.
func ParseEvents(query url.Values) string { return query.Get("since") }

// AssetURL is the URL path of the asset at the name.
func AssetURL(name string) string { return Assets + name }

// FileURL is the URL path of the file name in the diagrams directory of the
// bundle.
func FileURL(bundle, name string) string {
	return Files + path.Join(escapeComponent(bundle), diagramsDir, escapeComponent(name))
}

// ParseFile returns the bundle and the name of the diagram file at the path
// below Files. ok is false for a path outside the diagrams directory of a
// bundle. family tells whether the first path element names a member.
func ParseFile(rest string, family bool) (bundle, name string, ok bool) {
	name = rest
	if family {
		bundle, name, _ = strings.Cut(rest, "/")
	}
	name, ok = strings.CutPrefix(name, diagramsDir+"/")
	return bundle, name, ok
}

// escapePath escapes a path for a URL, keeping its slashes.
func escapePath(p string) string { return escape(p, "/") }

// escapeComponent escapes a value of a query parameter or one path element.
func escapeComponent(v string) string { return escape(v, "") }

const hexDigits = "0123456789ABCDEF"

// escape percent-encodes every byte of s but the unreserved characters of
// RFC 3986 and the bytes in keep.
func escape(s, keep string) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~"+keep, c) >= 0 {
			out.WriteByte(c)
			continue
		}
		out.WriteByte('%')
		out.WriteByte(hexDigits[c>>4])
		out.WriteByte(hexDigits[c&0xf])
	}
	return out.String()
}
