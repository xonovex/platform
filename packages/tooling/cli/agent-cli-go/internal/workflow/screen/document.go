package screen

import (
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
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

// Links are the links that the bundle records between a document and other
// documents: the links that lead to it from upstream and the links that lead
// from it downstream.
type Links struct {
	Upstream   []Entry
	Downstream []Entry
}

// Count is the number of links in both directions.
func (l Links) Count() int { return len(l.Upstream) + len(l.Downstream) }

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
// its description, the meta line of its origin and age, and the link that
// shows it in the flow.
func (s site) head(b *bundle, d document) Head {
	h := Head{Eyebrow: []Value{text(d.kind), code(string(d.meta.ID))}, Title: d.meta.Header.Title}
	// A work item has the link in its status panel, and the flow shows no log
	// entry and no extension document.
	switch d.typed.(type) {
	case workflow.WorkItem, workflow.LogEntry, snapshot.Extension:
	default:
		h.Action = b.flowLink(d.meta.ID)
	}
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

// trace lists the links that end at the document, upstream, and the links
// that start at it, downstream, each with the other document, the kind of the
// link with what its entries name, and the kind of the other document.
func (b *bundle) trace(d document) Links {
	var out Links
	for _, l := range b.View.Trace.Links {
		switch d.meta.ID {
		case l.To:
			out.Upstream = append(out.Upstream, b.traceEntry(l, l.From))
		case l.From:
			out.Downstream = append(out.Downstream, b.traceEntry(l, l.To))
		}
	}
	return out
}

// traceEntry is the entry of a link at the document at its other end, or at
// the follow-up seed that a link of the kind Seeds leads to.
func (b *bundle) traceEntry(l trace.Link, other workflow.ConceptID) Entry {
	kind := linkWords(l)
	if l.Kind == trace.Seeds {
		return Entry{Main: []Value{text(b.View.Model.CloseOut.Seeds[l.Seed].Title)}, Meta: []Value{text(kind), text("Follow-up seed")}}
	}
	e := Entry{Main: []Value{b.link(other)}, Meta: []Value{text(kind)}}
	if d, found := b.documents[other]; found {
		e.Meta = append(e.Meta, text(d.kind))
	}
	return e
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
