package screen

import (
	"path"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Family is the page of a family: its key numbers, one card for each
// change, the findings of the roadmap and the roadmap. Valid says that the
// latest read of every change is valid, so the page says it once and no card
// repeats it.
type Family struct {
	Stats    []Stat
	Valid    bool
	Cards    []Card
	Findings *RoadmapFindings
	Roadmap  *Roadmap
}

// Card is one change of a family: its title and directory, what needs the
// reader, its phases as marks with the sentence of its progress, its work
// items by state, the result of its close-out when it has one and the
// changes it depends on. Read is the state of its read when that is not
// valid. A change without a valid read has no status to show: its card has
// the read state and neither needs, phases nor work.
type Card struct {
	Title     Value
	Name      string
	Read      Value
	Needs     Value
	Phases    Pipeline
	Progress  string
	Work      Meter
	CloseOut  Value
	DependsOn []Value
}

// RoadmapFindings are the findings of the latest read of the roadmap with
// the sentence that says what the page shows instead.
type RoadmapFindings struct {
	Lead  []Value
	Files []FindingFile
}

// Roadmap is the roadmap of a family: its facts and its body.
type Roadmap struct {
	Facts []Fact
	Body  Body
}

// Findings is the page of the findings of the latest read of a bundle: what
// the other pages show, the counts by level and the findings by file.
type Findings struct {
	Notice Notice
	Levels string
	Files  []FindingFile
}

// FindingFile is the findings of one file, with the page of its document
// when the bundle has one.
type FindingFile struct {
	Path  string
	Link  Value
	Items []FindingItem
}

// FindingItem is one finding: its level, line, code and message.
type FindingItem struct {
	Level   Value
	Line    string
	Code    string
	Message string
}

func (s site) familyPage() Page {
	f := s.snapshot.Family
	page := Family{}
	title := s.familyTitle()
	h := Head{Eyebrow: []Value{text("Family"), code(path.Base(s.snapshot.Path))}, Title: title}
	dependsOn := map[string][]string{}
	if f.Roadmap != nil {
		h.Lead = []Value{text(f.Roadmap.Header.Description)}
		for _, c := range f.Roadmap.Changes {
			dependsOn[c.Bundle] = c.DependsOn
		}
	}
	needing, closed := 0, 0
	page.Valid = true
	for _, b := range s.bundles {
		card := Card{Title: link(b.title(), b.overviewURL()), Name: b.Name}
		if state := b.State(); state != snapshot.Valid {
			card.Read, page.Valid = readState(state), false
		}
		for _, name := range dependsOn[b.Name] {
			on := code(name)
			if other, found := s.member(name); found {
				on = link(other.title(), other.overviewURL())
			}
			card.DependsOn = append(card.DependsOn, on)
		}
		if v := b.View; v != nil {
			card.Needs = text(needSentence(0))
			if n := v.Counts.NeedsYou; n > 0 {
				card.Needs = word(strings.TrimSuffix(needSentence(n), "."), Attention)
				needing++
			}
			card.Phases, card.Progress, card.Work = b.pipeline(), progressSentence(v.Phases)+" "+phasesDone(v.Phases)+".", workMeter(v.Counts)
			if v.Model.CloseOut != nil {
				card.CloseOut = closeOutResult(v.Model.CloseOut.Result)
				closed++
			}
		}
		page.Cards = append(page.Cards, card)
	}
	of := "of " + itoa(len(s.bundles))
	page.Stats = []Stat{
		{Label: "Changes", Count: len(s.bundles)},
		{Label: "Changes that need you", Count: needing, Unit: of},
		{Label: "Changes with a close-out", Count: closed, Unit: of},
	}
	parts := []NavEntry{part("Changes", "changes")}
	if f.State() != snapshot.Valid || len(f.Findings) > 0 {
		page.Findings = s.roadmapFindings(f)
		parts = append(parts, part("Roadmap findings", "roadmap-findings"))
	}
	if r := f.Roadmap; r != nil {
		p := provenance.Of(r.Meta)
		rs := resolver{site: s}
		page.Roadmap = &Roadmap{
			Facts: []Fact{{Label: "File", Values: []Value{code(r.Path)}}, {Label: "Written by", Values: []Value{text(actor(p.Written)), instant(p.At, s.snapshot.At)}}},
			Body:  Body{Markdown: r.Body, Resolver: rs, Outline: markdown.Outline(r.Body, rs, markdown.Whole)},
		}
		parts = append(parts, part("Roadmap", "roadmap"))
	}
	frame := Frame{Title: title, Site: title, Home: "/", Outline: parts, Read: instant(s.snapshot.At, s.snapshot.At)}
	return Page{Frame: frame, Head: h, Body: page}
}

func (s site) roadmapFindings(f *snapshot.Family) *RoadmapFindings {
	found := "The latest read of the roadmap has " + count(len(f.Findings), "finding", "findings") + "."
	lead := []Value{text(found)}
	switch f.State() {
	case snapshot.OutOfDate:
		since := instant(f.OutOfDateSince, s.snapshot.At)
		since.Text = "The roadmap is out of date since"
		lead = []Value{since, text(". " + found)}
	case snapshot.Invalid:
		lead = []Value{text("No read of the roadmap has been valid, so the changes follow in name order. " + found)}
	}
	return &RoadmapFindings{Lead: lead, Files: findingFiles(f.Findings, func(string) (string, bool) { return "", false })}
}

// findingFiles groups findings by their file, in the order of the first
// finding of each file. The page of a file is the page that url finds for it.
func findingFiles(list []findings.Finding, url func(string) (string, bool)) []FindingFile {
	var out []FindingFile
	index := map[string]int{}
	for _, f := range list {
		i, found := index[f.Path]
		if !found {
			i = len(out)
			index[f.Path] = i
			file := FindingFile{Path: f.Path}
			if u, has := url(f.Path); has {
				file.Link = link(f.Path, u)
			}
			out = append(out, file)
		}
		item := FindingItem{Level: level(f.Level), Code: f.Code, Message: f.Message}
		if f.Line > 0 {
			item.Line = "line " + strconv.Itoa(f.Line)
		}
		out[i].Items = append(out[i].Items, item)
	}
	return out
}

// findingsPage lists the findings of the latest read of a bundle.
func (s site) findingsPage(b *bundle) content {
	page := Findings{}
	switch b.State() {
	case snapshot.Invalid:
		page.Notice = Notice{Tone: Risk, Text: []Value{text("No read of this change has been valid since the viewer started, so the viewer shows only its findings. The page follows each change of the bundle.")}}
	case snapshot.OutOfDate:
		page.Notice = Notice{Tone: Attention, Text: []Value{text("The latest read failed, so the other pages show the last valid read.")}}
	default:
		page.Notice = Notice{Tone: Positive, Text: []Value{text("The latest read is valid.")}}
	}
	levels := map[findings.Level]int{}
	for _, f := range b.Findings {
		levels[f.Level]++
	}
	page.Levels = "The latest read has " + count(len(b.Findings), "finding", "findings") + "."
	if len(b.Findings) > 0 {
		page.Levels = strings.TrimSuffix(page.Levels, ".") + ": " + strconv.Itoa(levels[findings.Fail]) + " that " + plural(levels[findings.Fail], "fails", "fail") + ", " + strconv.Itoa(levels[findings.Warn]) + " that " + plural(levels[findings.Warn], "warns", "warn") + "."
	}
	page.Files = findingFiles(b.Findings, func(p string) (string, bool) {
		if b.View == nil || !strings.HasSuffix(p, ".md") {
			return "", false
		}
		return b.fileURL(p)
	})
	h := Head{Eyebrow: []Value{text("Change: " + b.title())}, Title: "Findings of " + b.title(), Lead: []Value{text(page.Levels)}}
	var parts []NavEntry
	if len(page.Files) > 0 {
		parts = []NavEntry{part("Findings", "findings")}
	}
	return content{head: h, body: page, outline: parts}
}
