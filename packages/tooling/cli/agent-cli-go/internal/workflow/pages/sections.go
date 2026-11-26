package pages

import (
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/pages/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
)

type sectionPage struct {
	Lead   []value
	Blocks []block
}

// sectionPage lists the documents of one type with their typed facts.
func (s site) sectionPage(b *bundle, sec *section) content {
	var blocks []block
	switch sec {
	case researchSection:
		blocks = s.researchBlocks(b)
	case decisionsSection:
		blocks = s.decisionBlocks(b)
	case critiquesSection:
		blocks = s.critiqueBlocks(b)
	case workSection:
		blocks = s.workBlocks(b)
	case validationSection:
		blocks = s.validationBlocks(b, b.sectionURL(sec))
	case deliverySection:
		blocks = s.deliveryBlocks(b)
	case logSection:
		blocks = s.logBlocks(b)
	default:
		blocks = s.diagramBlocks(b)
	}
	return content{title: sec.label + " of " + b.Path, template: "section", main: sectionPage{Blocks: blocks}}
}

// listing is a table of documents whose first column links each document and
// whose last columns name the origin and the last change of it.
type listing struct {
	table
	site   site
	bundle *bundle
}

func (s site) listing(b *bundle, id, caption string, head ...string) *listing {
	all := append(append([]string{"Document"}, head...), "Written by", "Last change")
	return &listing{table: table{ID: id, Caption: caption, Head: all}, site: s, bundle: b}
}

func (l *listing) add(meta workflow.Meta, cells ...[]value) {
	all := append(append([][]value{{l.bundle.link(meta.ID)}}, cells...), []value{text(actor(provenance.Of(meta).Written))}, []value{l.site.changed(l.bundle, meta)})
	l.Rows = append(l.Rows, row{Cells: all})
}

// changed is the instant of the last change of a document: the newest run
// that touched it, or its generation when no run did.
func (s site) changed(b *bundle, meta workflow.Meta) value {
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

// tableBlock is a block of one table, or a sentence when the table is empty.
func tableBlock(id, heading, none string, t table) block {
	if len(t.Rows) == 0 {
		return block{ID: id, Heading: heading, Intro: []value{text(none)}}
	}
	return block{ID: id, Heading: heading, Tables: []table{t}}
}

// foldInto adds the table to the block as a part the person opens, when it
// has rows.
func foldInto(b block, summary string, t table) block {
	if len(t.Rows) > 0 {
		b.Folded = &folded{Summary: summary + " (" + strconv.Itoa(len(t.Rows)) + ")", Table: t}
	}
	return b
}

func (s site) researchBlocks(b *bundle) []block {
	m := b.View.Model
	corrected := map[workflow.ConceptID]bool{}
	for _, r := range m.Research {
		for _, id := range r.Corrects {
			corrected[id] = true
		}
	}
	answered := map[workflow.ConceptID]int{}
	for _, q := range b.View.Trace.Questions {
		if !q.Open() {
			answered[q.Research]++
		}
	}
	head := []string{"Subject", "Kind", "Questions", "Status"}
	current := s.listing(b, "research-files", "The research files", head...)
	old := s.listing(b, "corrected-research", "The research files that later research corrects", head...)
	for _, r := range m.Research {
		l := current
		if corrected[r.ID] {
			l = old
		}
		l.add(r.Meta, []value{text(r.Subject)}, []value{text(r.Kind)}, []value{text(strconv.Itoa(answered[r.ID]) + " of " + count(len(r.Questions), "question", "questions") + " answered")}, []value{lifecycle(r.Header.Status)})
	}
	files := foldInto(tableBlock("research", "Research files", "The bundle has no research.", current.table), "Corrected research", old.table)
	questions := table{Caption: "The questions of the research and the decisions that answer them", Head: []string{"Research", "Question", "Text", "Answered by"}}
	for _, q := range b.View.Trace.Questions {
		questions.Rows = append(questions.Rows, row{Cells: [][]value{{b.link(q.Research)}, {code(q.Question.ID)}, {text(q.Question.Text)}, answers(b, q)}})
	}
	pages := table{Caption: "The corrections that research asks of pages", Head: []string{"Research", "Correction", "Page", "Text", "Disposition"}}
	for _, c := range b.View.Trace.PageCorrections {
		pages.Rows = append(pages.Rows, row{Cells: [][]value{{b.link(c.Research)}, {code(c.Correction.ID)}, {text(c.Correction.Page)}, {text(c.Correction.Text)}, dispositions(b, c.Records)}})
	}
	corrections := table{Caption: "The research that corrects earlier research", Head: []string{"Research", "Corrects", "Disposition"}}
	for _, c := range b.View.Trace.ResearchCorrections {
		corrections.Rows = append(corrections.Rows, row{Cells: [][]value{{b.link(c.Research)}, b.links(c.Corrects), dispositions(b, c.Records)}})
	}
	return []block{
		files,
		tableBlock("questions", "Questions", "The research asks no question.", questions),
		tableBlock("page-corrections", "Page corrections", "The research asks no correction of a page.", pages),
		tableBlock("research-corrections", "Research corrections", "No research corrects earlier research.", corrections),
	}
}

// answers lists the decisions that answer a question, or says it is open.
func answers(b *bundle, q trace.Question) []value {
	if q.Open() {
		return []value{word("open", attention)}
	}
	return b.links(q.AnsweredBy)
}

// dispositions lists the dispositions that runs recorded for an entry, each
// with the run, or says that it has none.
func dispositions(b *bundle, records []trace.Record) []value {
	if len(records) == 0 {
		return []value{word("no disposition", attention)}
	}
	var out []value
	for _, r := range records {
		out = append(out, word(spoken(r.Disposition.Disposition), neutral), b.link(r.Log))
	}
	return out
}

// superseded reports a decision that a later decision replaces or that is
// deprecated.
func superseded(d workflow.Decision) bool {
	return d.SupersededBy != "" || d.Header.Status == workflow.Deprecated
}

func (s site) decisionBlocks(b *bundle) []block {
	head := []string{"State", "Owner", "Depends on", "Verified"}
	current := s.listing(b, "decision-list", "The current decisions", head...)
	old := s.listing(b, "superseded-decisions", "The superseded and deprecated decisions", append(head, "Superseded by")...)
	for _, d := range b.View.Model.Decisions {
		cells := [][]value{{decisionState(d.State)}, {text(d.Owner)}, b.links(d.DependsOn), {verification(provenance.Of(d.Meta))}}
		if superseded(d) {
			old.add(d.Meta, append(cells, []value{b.link(d.SupersededBy)})...)
			continue
		}
		current.add(d.Meta, cells...)
	}
	return []block{foldInto(tableBlock("decisions", "Decisions", "The bundle has no current decision.", current.table), "Superseded decisions", old.table)}
}

func (s site) critiqueBlocks(b *bundle) []block {
	list := s.listing(b, "critique-list", "The critiques of the plan", "Reviews", "Lenses", "Blind", "Findings")
	for _, c := range b.View.Model.Critiques {
		list.add(c.Meta, []value{b.link(c.Plan)}, texts(c.Lenses), []value{yesNo(c.Blind)}, []value{text(strconv.Itoa(len(c.Findings)))})
	}
	found := table{Caption: "Every finding with its disposition", Head: findingHead(true)}
	for _, f := range b.View.Trace.Findings {
		found.Rows = append(found.Rows, row{Cells: append([][]value{{b.link(f.Critique)}}, findingCells(b, f)...)})
	}
	return []block{
		tableBlock("critiques", "Critiques", "The bundle has no critique.", list.table),
		tableBlock("findings-of-critiques", "Findings", "The critiques have no finding.", found),
	}
}

// findingHead is the head of a table of findings, which shows severity and
// confidence in their own columns.
func findingHead(withCritique bool) []string {
	head := []string{"Finding", "Title", "Severity", "Confidence", "Pass", "Review", "Section", "Disposition"}
	if withCritique {
		return append([]string{"Critique"}, head...)
	}
	return head
}

func findingCells(b *bundle, f trace.Finding) [][]value {
	x := f.Finding
	return [][]value{{code(x.ID)}, {text(x.Title)}, {severity(x.Severity)}, {text(string(x.Confidence))}, {text(string(x.Pass))}, {text(string(x.Review))}, {text(x.Section)}, dispositions(b, f.Records)}
}

func yesNo(v bool) value {
	if v {
		return text("yes")
	}
	return text("no")
}

func (s site) workBlocks(b *bundle) []block {
	m := b.View.Model
	packages := table{ID: "package-list", Caption: "The work packages and their next step", Head: []string{"Package", "Next step", "Reason"}}
	for _, p := range b.View.Packages {
		name := text("the work items outside a package")
		if p.ID != "" {
			name = b.link(p.ID)
		}
		packages.Rows = append(packages.Rows, row{Cells: [][]value{{name}, {text(spoken(p.Next.Step))}, {text(spoken(p.Next.Reason))}}})
	}
	head := []string{"Kind", "Team", "Readiness", "Stage", "Proof", "Next step", "Depends on", "Verified"}
	current := s.listing(b, "work-list", "The current work items", head...)
	old := s.listing(b, "deprecated-work", "The deprecated work items", head...)
	deps := newDependencies("work-graph", "work item", "work items")
	for _, w := range m.WorkItems {
		if w.Header.Status != workflow.Deprecated {
			deps.node(string(w.ID), b.link(w.ID), b.workStatus(w.ID))
		}
	}
	for _, w := range m.WorkItems {
		item, has := b.item(w.ID)
		stageCell, proofCell, nextCell := []value{text("")}, []value{text("")}, []value{text("")}
		if has {
			stageCell, proofCell, nextCell = []value{stage(item.Stage)}, []value{proofClass(item.Class)}, []value{text(spoken(item.Next.Step))}
		}
		cells := [][]value{{text(spoken(w.Kind))}, {text(w.Team)}, {readiness(w.Readiness)}, stageCell, proofCell, nextCell, b.links(w.DependsOn), {verification(provenance.Of(w.Meta))}}
		if w.Header.Status == workflow.Deprecated {
			old.add(w.Meta, cells...)
			continue
		}
		current.add(w.Meta, cells...)
		self := deps.node(string(w.ID), b.link(w.ID), b.workStatus(w.ID))
		for _, on := range w.DependsOn {
			deps.depend(self, deps.node(string(on), b.link(on), b.workStatus(on)))
		}
	}
	items := foldInto(tableBlock("work-items", "Work items", "The bundle has no current work item.", current.table), "Deprecated work items", old.table)
	items.Graph = deps.view()
	notes := s.listing(b, "notes-list", "The implementation notes of the work items", "Work item", "Branch")
	for _, n := range m.ImplementationNotes {
		notes.add(n.Meta, []value{b.link(n.Work)}, []value{code(n.Branch)})
	}
	return []block{
		tableBlock("packages", "Work packages", "The bundle has no work package.", packages),
		items,
		tableBlock("implementation-notes", "Implementation notes", "No work item has implementation notes.", notes.table),
	}
}

// workStatus is the status of a work item in the dependency graph: its
// readiness until it has implementation notes, then how far it has come; a
// deprecated item or a package shows its lifecycle or its readiness, and a
// dependency that names no work item of the bundle says so.
func (b *bundle) workStatus(id workflow.ConceptID) value {
	if item, has := b.item(id); has && item.Stage != progress.Defined {
		return stage(item.Stage)
	}
	w, isWork := b.documents[id].typed.(workflow.WorkItem)
	switch {
	case !isWork:
		return word("not in the bundle", attention)
	case w.Header.Status == workflow.Deprecated:
		return lifecycle(w.Header.Status)
	}
	return readiness(w.Readiness)
}

func (s site) validationBlocks(b *bundle, back string) []block {
	checks := table{ID: "tree-checks", Caption: "The proof of each current work item and its last tree check", Head: []string{"Work item", "Proof", "Verdict", "Tree check", "Checked", "Check"}}
	for _, item := range b.View.Items {
		c := s.check(b, item, back)
		checks.Rows = append(checks.Rows, row{Cells: [][]value{{b.link(item.Work)}, {proofClass(item.Class)}, proofOf(item.Proof), {c.State}, {c.At}, {link("Check "+string(item.Work), c.Action)}}})
	}
	proof := tableBlock("proof", "Proof", "The bundle has no current work item.", checks)
	if len(checks.Rows) > 0 {
		proof.Intro = []value{link("Check every work item now", b.checkURL("", back))}
	}
	verdicts := s.listing(b, "verdict-list", "The verdicts", "Work item", "Source", "Results")
	for _, v := range b.View.Model.Verdicts {
		passed := 0
		for _, r := range v.Results {
			if r.Outcome == workflow.Pass {
				passed++
			}
		}
		verdicts.add(v.Meta, []value{b.link(v.Work)}, []value{text(spoken(v.Source))}, []value{text(strconv.Itoa(passed) + " of " + count(len(v.Results), "criterion", "criteria") + " pass")})
	}
	return []block{proof, tableBlock("verdicts", "Verdicts", "The bundle has no verdict.", verdicts.table)}
}

func (s site) deliveryBlocks(b *bundle) []block {
	m := b.View.Model
	commits := s.listing(b, "commit-list", "The commit messages", "Work item", "Branch")
	for _, c := range m.CommitMessages {
		commits.add(c.Meta, []value{b.link(c.Work)}, []value{code(c.Branch)})
	}
	pulls := s.listing(b, "pull-request-list", "The pull request descriptions", "Work item", "Base", "Head", "Verdict", "Matches the verdict")
	for _, p := range m.PullRequests {
		pulls.add(p.Meta, []value{b.link(p.Work)}, []value{code(p.Base)}, []value{code(p.Head)}, []value{b.link(p.Verdict)}, []value{yesNo(p.VerdictMatches)})
	}
	comments := s.listing(b, "comment-list", "The inline comments", "Work item", "File", "Line", "Label", "Decision")
	for _, c := range m.InlineComments {
		decision := []value{}
		if c.Decision != "" {
			decision = []value{b.link(c.Decision)}
		}
		comments.add(c.Meta, []value{b.link(c.Work)}, []value{code(c.FilePath)}, []value{text(strconv.Itoa(c.Line))}, []value{text(string(c.Label))}, decision)
	}
	return []block{
		tableBlock("commit-messages", "Commit messages", "The bundle has no commit message.", commits.table),
		tableBlock("pull-requests", "Pull request descriptions", "The bundle has no pull request description.", pulls.table),
		tableBlock("inline-comments", "Inline comments", "The bundle has no inline comment.", comments.table),
	}
}

func (s site) logBlocks(b *bundle) []block {
	runs := table{ID: "run-list", Caption: "Every run, newest first", Head: []string{"When", "Skill", "Action", "By", "Log entry", "Touched", "Dispositions"}}
	for _, e := range b.View.Activity {
		runs.Rows = append(runs.Rows, row{Cells: [][]value{{instant(e.At, s.snapshot.At)}, {code(e.Log.Skill)}, {text(string(e.Log.Action))}, {text(actor(e.By))}, {b.link(e.Log.ID)}, {text(count(len(e.Log.Touched), "document", "documents"))}, {text(strconv.Itoa(len(e.Log.Dispositions)))}}})
	}
	return []block{tableBlock("runs", "Runs", "No skill has run on this bundle yet.", runs)}
}

// diagramEntry is one file of the diagrams directory: an image, the hint to
// fetch a file that Git LFS has not fetched, or a file to download.
type diagramEntry struct {
	Name    string
	URL     string
	Image   bool
	Pointer bool
	Hint    string
}

func (s site) diagramBlocks(b *bundle) []block {
	diagrams := block{ID: "diagram-files", Heading: "Diagrams"}
	for _, d := range b.View.Diagrams {
		shown := b.image(d)
		diagrams.Diagrams = append(diagrams.Diagrams, diagramEntry{Name: d.Name, URL: serve.FileURL(b.Bundle, d.Name), Image: shown.Kind == markdown.Shown, Pointer: d.Pointer, Hint: d.Name + ": " + markdown.PointerHint})
	}
	if len(diagrams.Diagrams) == 0 {
		diagrams.Intro = []value{text("The bundle has no diagram.")}
	}
	extensions := table{ID: "extension-list", Caption: "The documents of types that the workflow does not define", Head: []string{"Document", "File"}}
	for _, e := range b.View.Extensions {
		extensions.Rows = append(extensions.Rows, row{Cells: [][]value{{b.link(e.ID)}, {code(e.Path)}}})
	}
	return []block{diagrams, tableBlock("extensions", "Extension documents", "The bundle has no document of an extension type.", extensions)}
}
