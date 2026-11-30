package screen

import (
	"path"
	"strconv"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// latestRuns is the number of runs the overview lists; the log page lists
// every run.
const latestRuns = 5

// needsShown is the number of entries that a group of the "needs you" panel
// shows before it folds the others.
const needsShown = 3

// Overview is the overview of a change: the phases as a map with what waits
// in each, what each figure counts and the link to the flow of the documents,
// the key numbers, what needs the reader, the work items by state with one
// row for each work package, and the latest runs. Needs is empty when nothing
// needs the reader, and Needing is the number of its entries. The headline of
// the page names the next action.
type Overview struct {
	Needs    []NeedGroup
	Needing  int
	Stats    []Stat
	Phases   Pipeline
	Counts   []PhaseCount
	Flow     Value
	Work     Meter
	Legend   Legend
	Packages []MeterRow
	All      Value
	Activity []Run
	Log      Value
}

// NeedGroup is what needs the reader for one action: the action with its
// count, the skill that takes it, the entries that show at once and the
// entries behind a disclosure. need is the need of its entries, empty for the
// findings of the read.
type NeedGroup struct {
	ID      string
	Heading string
	Skill   string
	Entries []NeedEntry
	More    []NeedEntry
	need    snapshot.Need
}

// NeedEntry is one thing that needs the reader: the link to it, its word and
// the age of its document.
type NeedEntry struct {
	Link Value
	Word Value
	Age  Value
}

// needs are the actions of the "needs you" list in their order, each with
// its noun and its skill. The findings of the read come last.
var needs = []struct {
	need             snapshot.Need
	verb             string
	singular, plural string
	skill            string
}{
	{snapshot.DecisionOpen, "Settle", "decision", "decisions", "settling-questions"},
	{snapshot.CriterionFailing, "Fix", "failing criterion", "failing criteria", "implementing-work-item"},
	{snapshot.QuestionOpen, "Answer", "research question", "research questions", "settling-questions"},
	{snapshot.FindingOpen, "Resolve", "critique finding", "critique findings", "revising-plan"},
	{snapshot.NoteOpen, "Apply", "FIXME note", "FIXME notes", "revising-plan"},
	{snapshot.PageCorrectionOpen, "Apply", "page correction", "page corrections", "revising-plan"},
	{snapshot.ResearchCorrectionOpen, "Apply", "research correction", "research corrections", "revising-plan"},
}

var phaseLabels = map[snapshot.PhaseName]string{
	snapshot.Research:   "Research",
	snapshot.Decisions:  "Decisions",
	snapshot.Plan:       "Plan",
	snapshot.Critique:   "Critique",
	snapshot.Work:       "Work",
	snapshot.Validation: "Validation",
	snapshot.Delivery:   "Delivery",
	snapshot.CloseOut:   "Close-out",
}

var phaseSections = map[snapshot.PhaseName]*section{
	snapshot.Research:   researchSection,
	snapshot.Decisions:  decisionsSection,
	snapshot.Critique:   critiquesSection,
	snapshot.Work:       workSection,
	snapshot.Validation: validationSection,
	snapshot.Delivery:   deliverySection,
}

func (s site) overview(b *bundle) content {
	v := b.View
	groups, owner := s.needGroups(b)
	next, due := b.due(groups, owner)
	page := Overview{
		Needs:    groups,
		Phases:   b.phaseMap(groups, next, due),
		Counts:   phaseCounts(v.Phases),
		Flow:     link("Flow of the documents", b.flowURL(route.FlowView{}, "")),
		Work:     workMeter(v.Counts),
		Legend:   legend(),
		Packages: s.packageRows(b),
		All:      link("All work", b.sectionURL(workSection)),
		Log:      link("Full log", b.sectionURL(logSection)),
	}
	page.Stats = []Stat{
		{Label: "Phases done", Count: donePhases(v.Phases), Unit: "of " + itoa(len(v.Phases))},
		{Label: "Work items", Count: v.Counts.WorkItems},
	}
	if len(v.Activity) > 0 {
		page.Stats = append(page.Stats, runStat(v.Activity[0].At, s.snapshot.At))
	}
	for i, e := range v.Activity {
		if i == latestRuns {
			break
		}
		page.Activity = append(page.Activity, s.run(b, e.At, e.Log, e.By))
	}
	for _, g := range groups {
		page.Needing += len(g.Entries) + len(g.More)
	}
	parts := []NavEntry{part("Phases", "phases")}
	if len(groups) > 0 {
		parts = append(parts, part("Needs you", "needs-you"))
	}
	h := Head{Eyebrow: []Value{text("Change"), code(path.Base(b.Path))}, Title: b.title()}
	h.Headline, h.Lead = b.standing(next, due)
	h.Length = lengthOf(h.Headline)
	parts = append(parts, part("Work", "work-summary"), part("Latest activity", "activity"))
	return content{head: h, body: page, outline: parts}
}

// runStat is the age of the latest run as a number with its unit. An age of
// less than a minute has no number, so its count is zero and its unit says
// it whole.
func runStat(at, now time.Time) Stat {
	if at.IsZero() {
		return Stat{Label: "Latest run", Words: []Value{instant(at, now)}}
	}
	n, unit := elapsed(now.Sub(at))
	return Stat{Label: "Latest run", Count: n, Unit: unit, At: at}
}

// workMeter is the work items of a change by state, the furthest state
// first. A state without items has no part, and a change without work items
// has no meter.
func workMeter(c snapshot.Counts) Meter {
	return NewMeter("Work items by state", stateParts(func(state snapshot.ItemState) int { return c.States[state] }))
}

// stateParts is the part of each item state that has items, in the order of
// the summaries.
func stateParts(items func(snapshot.ItemState) int) []MeterPart {
	var parts []MeterPart
	for _, each := range itemStates {
		if n := items(each.state); n > 0 {
			parts = append(parts, MeterPart{Word: each.word, Count: n})
		}
	}
	return parts
}

// packageRows is one row for each work package of a change that has a
// package file: its title, its state, its items by state and how many of
// them are delivered. The items without a package are a row only beside a
// package, because without one the meter of the change already shows them.
func (s site) packageRows(b *bundle) []MeterRow {
	packages := s.packages(b)
	grouped := false
	for _, p := range packages {
		grouped = grouped || p.State.Text != ""
	}
	if !grouped {
		return nil
	}
	var out []MeterRow
	for _, p := range packages {
		states := map[string]int{}
		for _, r := range p.Rows {
			states[r.State.Text]++
		}
		figure := "no current work item"
		if len(p.Rows) > 0 {
			figure = numbered(states[itemState(snapshot.ItemDelivered).Text], len(p.Rows), "work item", "work items") + " delivered"
		}
		parts := stateParts(func(state snapshot.ItemState) int { return states[itemState(state).Text] })
		out = append(out, NewMeterRow(link(p.Title, b.sectionURL(workSection)+"#"+p.ID), p.State, figure, parts))
	}
	return out
}

// progressSentence names the furthest phase that has started and its status.
func progressSentence(phases []snapshot.Phase) string {
	var last snapshot.Phase
	for _, p := range phases {
		if p.Status != snapshot.NotStarted {
			last = p
		}
	}
	switch last.Status {
	case "":
		return "No phase has started."
	case snapshot.Done:
		return phaseLabels[last.Name] + " is done."
	case snapshot.NeedsYou:
		return phaseLabels[last.Name] + " needs you."
	}
	return phaseLabels[last.Name] + " is in progress."
}

func needSentence(n int) string {
	switch n {
	case 0:
		return "Nothing needs you now."
	case 1:
		return "1 thing needs you."
	}
	return strconv.Itoa(n) + " things need you."
}

// needGroups groups what needs the reader by the action it asks for, and
// adds the findings of the latest read last. A group shows its first entries
// and folds the others; one entry more than it shows stays in sight, because
// the disclosure takes the room of an entry. The second result is the one
// owner of every document of the first group, empty when the bundle names
// none or more than one.
func (s site) needGroups(b *bundle) ([]NeedGroup, string) {
	var out []NeedGroup
	owner := ""
	for _, n := range needs {
		var entries []NeedEntry
		var owners []string
		for _, a := range b.View.Attention {
			if a.Need == n.need {
				entries, owners = append(entries, s.needEntry(b, a)), append(owners, b.owner(a.Document))
			}
		}
		if len(entries) > 0 {
			if len(out) == 0 {
				owner = same(owners)
			}
			group := NeedGroup{ID: anchor("needs", string(n.need)), Heading: n.verb + " " + count(len(entries), n.singular, n.plural), Skill: n.skill, Entries: entries, need: n.need}
			if len(entries) > needsShown+1 {
				group.Entries, group.More = entries[:needsShown], entries[needsShown:]
			}
			out = append(out, group)
		}
	}
	if n := len(b.Findings); n > 0 {
		out = append(out, NeedGroup{ID: "needs-findings", Heading: "Fix " + count(n, "finding", "findings") + " of the bundle", Entries: []NeedEntry{{Link: link("Findings of the latest read", b.sectionURL(findingsSection))}}})
	}
	return out, owner
}

// needEntry is one entry of the "needs you" list: the link to the row of the
// entry on the page of its document, or the document itself, with the word
// of the entry and the age of the document.
func (s site) needEntry(b *bundle, a snapshot.Attention) NeedEntry {
	e := NeedEntry{Link: text(a.Text)}
	d, known := b.documents[a.Document]
	if known {
		e.Age = s.changed(b, d.meta)
		e.Age.Text = "changed"
	}
	if url, found := b.fileURL(string(a.Document) + ".md"); found {
		e.Link.URL = url
		switch a.Need {
		case snapshot.CriterionFailing:
			e.Link.URL += "#" + anchor("criterion", a.Item)
		case snapshot.FindingOpen:
			e.Link.URL += "#" + anchor("finding", a.Item)
		case snapshot.QuestionOpen:
			e.Link.URL += "#" + anchor("question", a.Item)
		case snapshot.PageCorrectionOpen:
			e.Link.URL += "#" + anchor("correction", a.Item)
		case snapshot.NoteOpen:
			e.Link.Text += " (line " + strconv.Itoa(a.Line) + ")"
		}
	}
	switch x := d.typed.(type) {
	case workflow.Decision:
		e.Word = decisionState(x)
	case workflow.WorkItem:
		item, _ := b.item(x.ID)
		for _, c := range item.Progress.Criteria {
			if c.Criterion.ID == a.Item {
				e.Word = outcome(c.Outcome)
			}
		}
	case workflow.Critique:
		for _, f := range b.View.Trace.Findings {
			if f.Critique == x.ID && f.Finding.ID == a.Item {
				e.Word = severity(f.Finding.Severity)
			}
		}
	case workflow.Research:
		e.Word = word("open", Attention)
	}
	return e
}

// phaseLink is the page of a phase: the section of its documents, or the
// plan or the close-out, which a bundle may not have yet.
func (b *bundle) phaseLink(name snapshot.PhaseName) Value {
	label := phaseLabels[name]
	if sec, found := phaseSections[name]; found {
		return link(label, b.sectionURL(sec))
	}
	m := b.View.Model
	switch {
	case name == snapshot.Plan && m.Plan != nil:
		return link(label, b.documentURL(m.Plan.ID))
	case name == snapshot.CloseOut && m.CloseOut != nil:
		return link(label, b.documentURL(m.CloseOut.ID))
	}
	return text(label)
}
