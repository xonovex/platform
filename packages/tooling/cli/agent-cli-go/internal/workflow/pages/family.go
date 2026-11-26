package pages

import (
	"html/template"
	"path"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/pages/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// block is one section of the main part of a page, under its own heading.
type block struct {
	ID       string
	Heading  string
	Intro    []value
	Facts    []fact
	List     [][]value
	Tables   []table
	Folded   *folded
	Diagrams []diagramEntry
	Check    *checkView
	// Graph is the dependency graph that the block draws below its tables,
	// with its text list.
	Graph *graphView
}

// folded is a table that the page shows only when the person opens it: the
// superseded decisions, the corrected research and the deprecated work.
type folded struct {
	Summary string
	Table   table
}

// body is the body of a document: Markdown rendered with its outline, or a
// text shown as it is, and the frontmatter text of an extension document.
type body struct {
	BodyHeading string
	Frontmatter string
	Verbatim    string
	Outline     []markdown.Heading
	Body        template.HTML
}

type familyPage struct {
	Lead     string
	Blocks   []block
	Document body
}

// familyPage lists the changes of a family in the order of its roadmap, each
// with the state its own bundle yields, and shows the roadmap.
func (s site) familyPage() content {
	f := s.snapshot.Family
	page := familyPage{}
	title := "Family " + s.snapshot.Path
	dependsOn := map[string][]string{}
	if f.Roadmap != nil {
		title, page.Lead = f.Roadmap.Header.Title, f.Roadmap.Header.Description
		for _, c := range f.Roadmap.Changes {
			dependsOn[c.Bundle] = c.DependsOn
		}
	}
	deps := newDependencies("change-graph", "change", "changes")
	for _, b := range s.bundles {
		deps.node(b.Name, link(b.Name, b.overviewURL()), changeStatus(b))
	}
	changes := table{ID: "changes", Caption: "The changes in the order of the roadmap", Head: []string{"Change", "Read", "Furthest phase", "Needs you", "Depends on"}}
	for _, b := range s.bundles {
		var after []value
		self := deps.node(b.Name, link(b.Name, b.overviewURL()), changeStatus(b))
		for _, name := range dependsOn[b.Name] {
			on := code(name)
			status := word("no bundle", attention)
			if other, found := s.member(name); found {
				on, status = link(other.Name, other.overviewURL()), changeStatus(other)
			}
			after = append(after, on)
			deps.depend(self, deps.node(name, on, status))
		}
		needsYou := text("not known")
		if b.View != nil {
			needsYou = text(strconv.Itoa(b.View.Counts.NeedsYou))
		}
		changes.Rows = append(changes.Rows, row{Cells: [][]value{{link(b.Name, b.overviewURL())}, {readState(b.State())}, furthest(b), {needsYou}, after}})
	}
	changesBlock := block{ID: "changes-heading", Heading: "Changes", Tables: []table{changes}}
	// Without a valid read of the roadmap the dependencies are not known, so
	// the page draws no graph rather than one without edges.
	if f.Roadmap != nil {
		changesBlock.Graph = deps.view()
	}
	page.Blocks = append(page.Blocks, changesBlock)
	if f.State() != snapshot.Valid || len(f.Findings) > 0 {
		page.Blocks = append(page.Blocks, s.roadmapFindings(f))
	}
	if f.Roadmap != nil {
		r := f.Roadmap
		p := provenance.Of(r.Meta)
		page.Blocks = append(page.Blocks, block{ID: "roadmap-facts", Heading: "Roadmap", Facts: []fact{
			{Label: "File", Values: []value{code(path.Join(s.snapshot.Path, r.Path))}},
			{Label: "Written by", Values: []value{text(actor(p.Written)), instant(p.At, s.snapshot.At)}},
		}})
		rendered := markdown.Render(r.Body, resolver{site: s})
		page.Document = body{BodyHeading: "Roadmap text", Outline: rendered.Outline, Body: rendered.HTML}
	}
	return content{title: title, template: "family", main: page}
}

// furthest is the last phase of a change that has started, with its status
// and its one fact.
func furthest(b *bundle) []value {
	if b.View == nil {
		return []value{text("no valid read")}
	}
	last, started := lastPhase(b)
	if !started {
		return []value{text("not started")}
	}
	noun := phaseFacts[last.Name]
	return []value{b.phaseLink(last.Name), phaseStatus(last.Status), text(strconv.Itoa(last.Done) + " of " + count(last.Total, noun[0], noun[1]))}
}

// lastPhase is the last phase of a bundle with a valid read that has
// started.
func lastPhase(b *bundle) (snapshot.Phase, bool) {
	var last snapshot.Phase
	started := false
	for _, p := range b.View.Phases {
		if p.Status != snapshot.NotStarted {
			last, started = p, true
		}
	}
	return last, started
}

// changeStatus is the status of a change in the dependency graph of its
// family: its furthest phase with the status of that phase, as one word.
func changeStatus(b *bundle) value {
	if b.View == nil {
		return word("no valid read", risk)
	}
	last, started := lastPhase(b)
	if !started {
		return word("not started", neutral)
	}
	status := phaseStatus(last.Status)
	status.Text = phaseLabels[last.Name] + ": " + status.Text
	return status
}

func (s site) roadmapFindings(f *snapshot.Family) block {
	found := "The latest read of the roadmap has " + count(len(f.Findings), "finding", "findings") + "."
	intro := []value{text(found)}
	switch f.State() {
	case snapshot.OutOfDate:
		intro = []value{text("The roadmap is out of date since "), instant(f.OutOfDateSince, s.snapshot.At), text(". " + found)}
	case snapshot.Invalid:
		intro = []value{text("No read of the roadmap has been valid, so the changes follow in name order. " + found)}
	}
	return block{ID: "roadmap-findings", Heading: "Roadmap findings", Intro: intro, Tables: []table{findingsTable(f.Findings)}}
}

// findingsPage lists the findings of the latest read of a bundle.
func findingsPage(b *bundle) content {
	var lead string
	switch b.State() {
	case snapshot.Invalid:
		lead = "No read of " + b.Path + " has been valid since the viewer started, so the viewer shows only its findings. The page follows each change of the bundle."
	case snapshot.OutOfDate:
		lead = "The latest read of " + b.Path + " failed, so the other pages show its last valid read."
	default:
		lead = "The latest read of " + b.Path + " is valid."
	}
	levels := map[findings.Level]int{}
	for _, f := range b.Findings {
		levels[f.Level]++
	}
	summary := "It has " + count(len(b.Findings), "finding", "findings")
	if len(b.Findings) > 0 {
		summary += ": " + strconv.Itoa(levels[findings.Fail]) + " that fail, " + strconv.Itoa(levels[findings.Warn]) + " that warn"
	}
	lead += " " + summary + "."
	blocks := []block{}
	if len(b.Findings) > 0 {
		blocks = append(blocks, block{ID: "findings", Heading: "Findings", Tables: []table{findingsTable(b.Findings)}})
	}
	return content{title: "Findings of " + b.Path, template: "section", main: sectionPage{Lead: []value{text(lead)}, Blocks: blocks}}
}

func findingsTable(list []findings.Finding) table {
	t := table{Caption: "Each finding with its level and its place", Head: []string{"Level", "File", "Line", "Code", "Message"}}
	for _, f := range list {
		level := word(string(f.Level), risk)
		if f.Level != findings.Fail {
			level.Tone = attention
		}
		line := text("")
		if f.Line > 0 {
			line = text(strconv.Itoa(f.Line))
		}
		t.Rows = append(t.Rows, row{Cells: [][]value{{level}, {code(f.Path)}, {line}, {code(f.Code)}, {text(f.Message)}}})
	}
	return t
}
