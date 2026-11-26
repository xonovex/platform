package pages

import (
	"path"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/pages/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// The URL scheme of the pages of a bundle, below its base: the base of a lone
// bundle is empty and that of a member of a family is /<name>.
//
//	<base>/              the overview
//	<base>/<section>/    a page of one type, such as /decisions/
//	<base>/<concept ID>  the page of a document, such as /decisions/web-pages-epb2
//	<base>/findings/     the findings of the latest read
//
// A concept ID never ends in a slash, so no document page has the URL of a
// section page. The plan and the close-out are one document each, so the page
// of the document is the page of its type. The page of a family is /.

// section is one page of a bundle that lists the documents of a type.
type section struct {
	slug  string
	label string
}

var (
	researchSection   = &section{"research", "Research"}
	decisionsSection  = &section{"decisions", "Decisions"}
	critiquesSection  = &section{"critiques", "Critiques"}
	workSection       = &section{"work", "Work"}
	validationSection = &section{"verdicts", "Validation"}
	deliverySection   = &section{"deliveries", "Delivery"}
	logSection        = &section{"log", "Log"}
	diagramsSection   = &section{"diagrams", "Diagrams and extensions"}
	findingsSection   = &section{"findings", "Findings"}
)

// sections are the section pages of a bundle with a valid read, and the
// sections that a directory of a bundle belongs to.
var (
	sections = []*section{researchSection, decisionsSection, critiquesSection, workSection, validationSection, deliverySection, logSection, diagramsSection, findingsSection}

	directories = map[string]*section{
		"research":       researchSection,
		"decisions":      decisionsSection,
		"critiques":      critiquesSection,
		"work":           workSection,
		"implementation": workSection,
		"verdicts":       validationSection,
		"deliveries":     deliverySection,
		"log":            logSection,
		"diagrams":       diagramsSection,
	}
)

// document is one document of a bundle: its identity and header, the section
// that lists it, nil for the plan and the close-out, the name of its type and
// the typed document, or the snapshot.Extension of an extension type.
type document struct {
	meta  workflow.Meta
	home  *section
	kind  string
	typed any
}

// bundle is one bundle of the Snapshot with the index of its documents, which
// is empty while no read of it has been valid.
type bundle struct {
	snapshot.Bundle
	documents map[workflow.ConceptID]document
}

func indexOf(b snapshot.Bundle) *bundle {
	out := &bundle{Bundle: b, documents: map[workflow.ConceptID]document{}}
	if b.View == nil {
		return out
	}
	m := b.View.Model
	add := func(meta workflow.Meta, home *section, kind string, typed any) {
		out.documents[meta.ID] = document{meta: meta, home: home, kind: kind, typed: typed}
	}
	if m.Plan != nil {
		add(m.Plan.Meta, nil, "Plan", *m.Plan)
	}
	for _, d := range m.Decisions {
		add(d.Meta, decisionsSection, "Decision", d)
	}
	for _, w := range m.WorkItems {
		kind := "Work item"
		if w.Kind == workflow.WorkPackage {
			kind = "Work package"
		}
		add(w.Meta, workSection, kind, w)
	}
	for _, l := range m.LogEntries {
		add(l.Meta, logSection, "Log entry", l)
	}
	for _, r := range m.Research {
		add(r.Meta, researchSection, "Research", r)
	}
	for _, c := range m.Critiques {
		add(c.Meta, critiquesSection, "Critique", c)
	}
	for _, n := range m.ImplementationNotes {
		add(n.Meta, workSection, "Implementation notes", n)
	}
	for _, v := range m.Verdicts {
		add(v.Meta, validationSection, "Verdict", v)
	}
	for _, c := range m.CommitMessages {
		add(c.Meta, deliverySection, "Commit message", c)
	}
	for _, p := range m.PullRequests {
		add(p.Meta, deliverySection, "Pull request description", p)
	}
	for _, c := range m.InlineComments {
		add(c.Meta, deliverySection, "Inline comment", c)
	}
	if m.CloseOut != nil {
		add(m.CloseOut.Meta, nil, "Close-out record", *m.CloseOut)
	}
	for _, e := range b.View.Extensions {
		add(workflow.Meta{ID: e.ID, Path: e.Path, Header: workflow.Header{Title: e.Path}, Body: e.Body}, diagramsSection, "Extension document", e)
	}
	return out
}

// base is the URL path that every page of the bundle starts with.
func (b *bundle) base() string {
	if b.Name == "" {
		return ""
	}
	return "/" + escapePath(b.Name)
}

func (b *bundle) overviewURL() string { return b.base() + "/" }

func (b *bundle) sectionURL(s *section) string { return b.base() + "/" + s.slug + "/" }

func (b *bundle) documentURL(id workflow.ConceptID) string {
	return b.base() + "/" + escapePath(string(id))
}

// link is a link to the page of a document of the bundle, named by its title,
// or the concept ID alone when the bundle has no such document.
func (b *bundle) link(id workflow.ConceptID) value {
	if d, found := b.documents[id]; found {
		return link(d.meta.Header.Title, b.documentURL(id))
	}
	return code(string(id))
}

func (b *bundle) links(ids []workflow.ConceptID) []value {
	var out []value
	for _, id := range ids {
		out = append(out, b.link(id))
	}
	return out
}

// checkURL runs the tree check of the item, or of every item when item is
// empty, and returns to the page at back.
func (b *bundle) checkURL(item workflow.ConceptID, back string) string {
	query := "?bundle=" + escapeQuery(b.Name)
	if item != "" {
		query += "&item=" + escapeQuery(string(item))
	}
	return serve.CheckPath + query + "&return=" + escapeQuery(back)
}

// diagram returns the diagram file name of the bundle.
func (b *bundle) diagram(name string) (snapshot.Diagram, bool) {
	if b.View != nil {
		for _, d := range b.View.Diagrams {
			if d.Name == name {
				return d, true
			}
		}
	}
	return snapshot.Diagram{}, false
}

// image is how a page shows the diagram file name of the bundle.
func (b *bundle) image(d snapshot.Diagram) markdown.Image {
	switch {
	case d.Pointer:
		return markdown.Image{Kind: markdown.Pointer}
	case serve.Image(d.Name):
		return markdown.Image{Kind: markdown.Shown, Source: serve.FileURL(b.Bundle, d.Name)}
	}
	return markdown.Image{}
}

// site is the Snapshot as the pages see it: the index of every bundle.
type site struct {
	snapshot snapshot.Snapshot
	version  uint64
	bundles  []*bundle
}

func siteOf(s snapshot.Snapshot, version uint64) site {
	out := site{snapshot: s, version: version}
	for _, b := range s.Bundles {
		out.bundles = append(out.bundles, indexOf(b))
	}
	return out
}

func (s site) member(name string) (*bundle, bool) {
	for _, b := range s.bundles {
		if b.Name == name {
			return b, true
		}
	}
	return nil, false
}

// resolver resolves the links and images of the body of one document: of a
// document of the bundle at, in the directory dir of it, or of the roadmap of
// a family when at is nil. A path that starts with a slash starts at the root
// of the bundle, or of the family for the roadmap; any other path starts at
// dir. A link of a member of a family may lead into another member.
type resolver struct {
	site site
	at   *bundle
	dir  string
}

// schemes are the schemes of links to other sites that a page keeps; a link
// of any other scheme shows its text only.
var schemes = map[string]bool{"http": true, "https": true, "mailto": true}

func (r resolver) Link(destination string) markdown.Link {
	if fragment, inPage := strings.CutPrefix(destination, "#"); inPage {
		return markdown.Link{Href: "#" + markdown.Anchor(fragment)}
	}
	if scheme, found := schemeOf(destination); found || strings.HasPrefix(destination, "//") {
		if !schemes[scheme] {
			return markdown.Link{}
		}
		return markdown.Link{Href: destination, External: true}
	}
	b, rest, fragment, ok := r.file(destination)
	switch {
	case !ok:
		return markdown.Link{}
	case b == nil:
		return markdown.Link{Href: "/"}
	}
	href, found := b.fileURL(rest)
	if !found {
		return markdown.Link{}
	}
	if fragment != "" {
		href += "#" + markdown.Anchor(fragment)
	}
	return markdown.Link{Href: href}
}

func (r resolver) Image(destination string) markdown.Image {
	if _, found := schemeOf(destination); found || strings.HasPrefix(destination, "//") {
		return markdown.Image{}
	}
	b, rest, _, ok := r.file(destination)
	if !ok || b == nil {
		return markdown.Image{}
	}
	name, inDiagrams := strings.CutPrefix(rest, snapshot.DiagramsDirectory+"/")
	d, found := b.diagram(name)
	if !inDiagrams || !found {
		return markdown.Image{}
	}
	return b.image(d)
}

// file resolves a relative destination to the bundle it leads into and the
// path inside it, which ends in a slash for a directory. A nil bundle is the
// family itself. ok is false for a path outside the Snapshot or in no
// member.
func (r resolver) file(destination string) (*bundle, string, string, bool) {
	p, fragment, _ := strings.Cut(destination, "#")
	p, _, _ = strings.Cut(p, "?")
	if p == "" {
		return nil, "", "", false
	}
	prefix := ""
	if r.at != nil {
		prefix = r.at.Name
	}
	full := path.Join(prefix, r.dir, p)
	if strings.HasPrefix(p, "/") {
		full = path.Join(prefix, p)
	}
	full = strings.TrimPrefix(full, "/")
	switch {
	case full == "..", strings.HasPrefix(full, "../"):
		return nil, "", "", false
	case full == ".":
		full = ""
	case strings.HasSuffix(p, "/"):
		full += "/"
	}
	if r.site.snapshot.Family == nil {
		return r.site.bundles[0], full, fragment, true
	}
	name, rest, _ := strings.Cut(full, "/")
	if name == "" || name == "roadmap.md" {
		return nil, "", fragment, true
	}
	b, found := r.site.member(name)
	return b, rest, fragment, found
}

// fileURL is the URL of the page that shows the file at the path inside the
// bundle: a document, named with or without .md, the section of a directory
// or of its index, the overview for the root, or a diagram file.
func (b *bundle) fileURL(p string) (string, bool) {
	if b.View == nil {
		return b.overviewURL(), true
	}
	if name, isDiagram := strings.CutPrefix(p, snapshot.DiagramsDirectory+"/"); isDiagram && name != "" {
		_, found := b.diagram(name)
		return serve.FileURL(b.Bundle, name), found
	}
	top, _, _ := strings.Cut(p, "/")
	switch {
	case p == "" || p == "/" || p == "index.md":
		return b.overviewURL(), true
	case p == "log.md":
		return b.sectionURL(logSection), true
	case p == top && directories[top] != nil, strings.HasSuffix(p, "/"), path.Base(p) == "index.md":
		s, found := directories[top]
		if !found {
			return "", false
		}
		return b.sectionURL(s), true
	}
	id := workflow.ConceptID(strings.TrimSuffix(p, ".md"))
	_, found := b.documents[id]
	return b.documentURL(id), found
}

// schemeOf returns the scheme of a URL that has one.
func schemeOf(destination string) (string, bool) {
	colon := strings.IndexByte(destination, ':')
	if colon < 1 {
		return "", false
	}
	scheme := destination[:colon]
	for i, c := range scheme {
		letter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		other := c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'
		if !letter && (i == 0 || !other) {
			return "", false
		}
	}
	return strings.ToLower(scheme), true
}

// escapePath escapes a path for a URL, keeping its slashes.
func escapePath(p string) string { return escape(p, "/") }

// escapeQuery escapes a value of a query parameter.
func escapeQuery(v string) string { return escape(v, "") }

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
