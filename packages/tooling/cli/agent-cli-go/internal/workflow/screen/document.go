package screen

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Record is what every document page shows besides its own parts: the
// notices, the typed facts, the body, the links in both directions and the
// runs that changed it.
type Record struct {
	Notices []Notice
	Facts   []Fact
	Body    Body
	Links   Links
	History []Run
}

// Links are the links of a document to other documents and of other
// documents to it, each entry with the key that holds the link.
type Links struct {
	Out []Entry
	In  []Entry
}

// Count is the number of links in both directions.
func (l Links) Count() int { return len(l.Out) + len(l.In) }

// documentPage builds the page of one document.
func (s site) documentPage(b *bundle, d document) content {
	switch x := d.typed.(type) {
	case workflow.WorkItem:
		if x.Kind == workflow.WorkPackage {
			return s.packageFile(b, d, x)
		}
		return s.workItem(b, d, x)
	case workflow.Verdict:
		return s.verdict(b, d, x)
	case workflow.ImplementationNotes:
		return s.notes(b, d, x)
	case workflow.Decision:
		return s.decision(b, d, x)
	case workflow.Plan:
		return s.plan(b, d, x)
	case workflow.Research:
		return s.researchFile(b, d, x)
	case workflow.Critique:
		return s.critiqueFile(b, d, x)
	case workflow.LogEntry:
		return s.logEntry(b, d, x)
	case workflow.CloseOut:
		return s.closeOut(b, d, x)
	case snapshot.Extension:
		return s.extension(b, d, x)
	}
	return s.delivery(b, d)
}

// head is the head of a document page: its kind and concept ID, its title,
// its description and the meta line of its origin and age.
func (s site) head(b *bundle, d document) Head {
	h := Head{Eyebrow: []Value{text(d.kind), code(string(d.meta.ID))}, Title: d.meta.Header.Title}
	if d.meta.Header.Description != "" {
		h.Lead = []Value{text(d.meta.Header.Description)}
	}
	h.Meta = s.meta(b, d)
	return h
}

// meta is the meta line of a document: who wrote it, the verified mark of a
// plan, a decision or a work item, and its last change.
func (s site) meta(b *bundle, d document) []Value {
	p := provenance.Of(d.meta)
	out := []Value{text("written by " + origin(p.Written))}
	switch d.typed.(type) {
	case workflow.Plan, workflow.Decision, workflow.WorkItem:
		out = append(out, text(verification(p).Text))
	}
	changed := s.changed(b, d.meta)
	changed.Text = "changed"
	return append(out, changed)
}

// record is the record of a document with its notices and facts: the common
// facts first, then the typed ones.
func (s site) record(b *bundle, d document, notices []Notice, facts ...Fact) Record {
	p := provenance.Of(d.meta)
	r := Record{Notices: notices, Body: s.body(b, d), Links: b.trace(d), History: s.history(b, d.meta.ID)}
	// A decision says itself what its deprecation withdraws.
	if _, isDecision := d.typed.(workflow.Decision); !isDecision && d.meta.Header.Status == workflow.Deprecated {
		r.Notices = append(r.Notices, Notice{Tone: Neutral, Text: []Value{text("This document is deprecated.")}})
	}
	r.Facts = append(facts,
		Fact{Label: "File", Values: []Value{code(d.meta.Path)}},
		Fact{Label: "Written by", Values: []Value{text(actor(p.Written)), instant(p.At, s.snapshot.At)}},
	)
	switch d.typed.(type) {
	case workflow.Plan, workflow.Decision, workflow.WorkItem:
		r.Facts = append(r.Facts, Fact{Label: "Verified", Values: []Value{verification(p)}})
	}
	return r
}

// bodyID is the id of the part of a document page that shows its body.
const bodyID = "description"

// body is the body of a document with the resolver of its directory.
func (s site) body(b *bundle, d document) Body {
	r := resolver{site: s, at: b, dir: path.Dir(d.meta.Path)}
	heading := "Text"
	switch x := d.typed.(type) {
	case workflow.WorkItem:
		heading = "Description"
	case workflow.Verdict:
		heading = "Report"
	case workflow.CommitMessage:
		return Body{Heading: "Message", ID: bodyID, Verbatim: x.Body}
	}
	return Body{Heading: heading, ID: bodyID, Markdown: d.meta.Body, Resolver: r, Outline: markdown.Outline(d.meta.Body, r, markdown.Whole)}
}

// changed is the instant of the last change of a document: the newest run
// that touched it, or its generation when no run did.
func (s site) changed(b *bundle, meta workflow.Meta) Value {
	at := meta.Header.Generated.At
	for _, e := range b.View.Activity {
		if e.Touches(meta.ID) {
			if e.At.After(at) {
				at = e.At
			}
			break
		}
	}
	return instant(at, s.snapshot.At)
}

// history lists the runs that changed the document, newest first.
func (s site) history(b *bundle, id workflow.ConceptID) []Run {
	var out []Run
	for _, e := range b.View.Activity {
		if e.Touches(id) {
			out = append(out, s.run(b, e.At, e.Log, e.By))
		}
	}
	return out
}

func (s site) run(b *bundle, at time.Time, l workflow.LogEntry, by provenance.Actor) Run {
	return Run{At: instant(at, s.snapshot.At), Skill: l.Skill, Action: runActions[l.Action], By: origin(by), Entry: b.link(l.ID)}
}

// outline is the outline of a document page: its own parts, then the body
// with its top headings below it, then the links and the history.
func outline(parts []NavEntry, r Record) []NavEntry {
	out := append([]NavEntry{}, parts...)
	if r.Body.Markdown != "" || r.Body.Verbatim != "" {
		out = append(out, NavEntry{Text: r.Body.Heading, URL: "#" + r.Body.ID, Level: 1})
		for _, h := range r.Body.Outline {
			if h.Level == 1 {
				out = append(out, NavEntry{Text: h.Text, URL: "#" + h.ID, Level: 2})
			}
		}
	}
	out = append(out, NavEntry{Text: "Trace links", URL: "#trace", Level: 1})
	return append(out, NavEntry{Text: "History", URL: "#history", Level: 1})
}

// part is the outline entry of a part of a page.
func part(label, id string) NavEntry { return NavEntry{Text: label, URL: "#" + id, Level: 1} }

// reference is a link from one document to another that a key of the first
// one holds, named by the key.
type reference struct {
	from  workflow.ConceptID
	label string
	to    workflow.ConceptID
}

// references lists the links that the typed facts of a document hold.
func references(d document) []reference {
	var out []reference
	add := func(label string, ids ...workflow.ConceptID) {
		for _, id := range ids {
			if id != "" {
				out = append(out, reference{from: d.meta.ID, label: label, to: id})
			}
		}
	}
	switch x := d.typed.(type) {
	case workflow.Decision:
		add("depends on", x.DependsOn...)
		add("blocks", x.Blocks...)
		add("supersedes", x.Supersedes...)
		add("superseded by", x.SupersededBy)
		for _, a := range x.Answers {
			add("answers a question of", a.Research)
		}
		var accepted []workflow.ConceptID
		for _, a := range x.Accepts {
			if !slices.Contains(accepted, a.Work) {
				accepted = append(accepted, a.Work)
			}
		}
		add("accepts a criterion of", accepted...)
	case workflow.WorkItem:
		add("part of", x.Parent)
		add("waits on", x.WaitsOn...)
		add("depends on", x.DependsOn...)
		add("applies", x.Decisions...)
	case workflow.LogEntry:
		add("touched", x.Touched...)
	case workflow.Research:
		add("corrects", x.Corrects...)
	case workflow.Critique:
		add("reviews", x.Plan)
	case workflow.ImplementationNotes:
		add("implements", x.Work)
		for _, n := range x.DecisionNotes {
			add("notes the use of", n.Decision)
		}
	case workflow.Verdict:
		add("validates", x.Work)
	case workflow.CommitMessage:
		add("delivers", x.Work)
	case workflow.PullRequest:
		add("delivers", x.Work)
		add("cites the verdict", x.Verdict)
	case workflow.InlineComment:
		add("comments on", x.Work)
		add("explains", x.Decision)
	case workflow.CloseOut:
		add("closes out", x.Plan)
		add("closes out the package", x.Package)
	}
	return out
}

// links lists the links of the document to other documents and the links of
// other documents to it, in concept ID order.
func (b *bundle) trace(d document) Links {
	var out Links
	for _, r := range references(d) {
		out.Out = append(out.Out, Entry{Main: []Value{text(r.label), b.link(r.to)}})
	}
	for _, other := range b.ordered() {
		for _, r := range references(other) {
			if r.to == d.meta.ID {
				out.In = append(out.In, Entry{Main: []Value{b.link(r.from), text(r.label)}, Meta: []Value{text(other.kind)}})
			}
		}
	}
	return out
}

// ordered lists the documents of the bundle in concept ID order.
func (b *bundle) ordered() []document {
	var out []document
	for _, d := range b.documents {
		out = append(out, d)
	}
	slices.SortFunc(out, func(x, y document) int { return cmp.Compare(x.meta.ID, y.meta.ID) })
	return out
}

// codes shows each string as code.
func codes(list []string) []Value {
	var out []Value
	for _, s := range list {
		out = append(out, code(s))
	}
	return out
}

// texts shows each string as text.
func texts[T ~string](list []T) []Value {
	var out []Value
	for _, s := range list {
		out = append(out, text(string(s)))
	}
	return out
}

// external links a name to a resource of another site, or shows the name
// alone when the resource is not a link of a kept scheme.
func external(name, resource string) Value {
	if scheme, found := schemeOf(resource); found && schemes[scheme] {
		return Value{Text: name, URL: resource, External: true}
	}
	return text(name)
}

// hash shows a hash with its method; the method none records no hash.
func hash(method workflow.HashMethod, h string) []Value {
	if h == "" {
		return []Value{text("method " + string(method) + ", no hash")}
	}
	return []Value{text("method " + string(method)), code(h)}
}

// anchor is the id of the row of an entry of a document, such as the finding
// F1 of a critique.
func anchor(kind, id string) string { return kind + "-" + slugOf(id) }

// slugOf keeps the letters, digits, hyphens and underscores of an id, so it
// is a valid fragment of a URL.
func slugOf(id string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, id)
}

// numbered joins a count with "of" and a total, such as "2 of 3 criteria".
func numbered(n, total int, singular, plural string) string {
	return strconv.Itoa(n) + " of " + count(total, singular, plural)
}
