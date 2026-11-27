package pages

import (
	"cmp"
	"path"
	"slices"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/pages/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

type documentPage struct {
	Lead    string
	Notices [][]value
	Blocks  []block
	body
}

// reference is a link from one document to another that a required key of
// the first one holds, named by the key.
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

// traceBlock lists the links of the document to other documents and the
// links of other documents to it, in the order of the bundle.
func (b *bundle) traceBlock(d document) block {
	out := table{Caption: "The documents that this document links to", Head: []string{"Link", "Document"}}
	for _, r := range references(d) {
		out.Rows = append(out.Rows, row{Cells: [][]value{{text(r.label)}, {b.link(r.to)}}})
	}
	in := table{Caption: "The documents that link to this document", Head: []string{"Document", "Type", "Link"}}
	for _, other := range b.ordered() {
		for _, r := range references(other) {
			if r.to == d.meta.ID {
				in.Rows = append(in.Rows, row{Cells: [][]value{{b.link(r.from)}, {text(other.kind)}, {text(r.label)}}})
			}
		}
	}
	t := block{ID: "trace", Heading: "Links"}
	for _, each := range []table{out, in} {
		if len(each.Rows) > 0 {
			t.Tables = append(t.Tables, each)
		}
	}
	if len(t.Tables) == 0 {
		t.Intro = []value{text("No other document links to this document, and it links to none.")}
	}
	return t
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

// historyBlock lists the runs that changed the document.
func (s site) historyBlock(b *bundle, id workflow.ConceptID) block {
	runs := table{Caption: "The runs that changed this document, newest first", Head: []string{"When", "Skill", "Action", "By", "Log entry"}}
	for _, e := range b.View.Activity {
		if e.Touches(id) {
			runs.Rows = append(runs.Rows, row{Cells: [][]value{{instant(e.At, s.snapshot.At)}, {code(e.Log.Skill)}, {text(string(e.Log.Action))}, {text(actor(e.By))}, {b.link(e.Log.ID)}}})
		}
	}
	return tableBlock("history", "History", "No run has recorded a change of this document.", runs)
}

// documentPage shows one document: its typed facts, its links in both
// directions, its history and its body.
func (s site) documentPage(b *bundle, d document) content {
	page := documentPage{Lead: d.meta.Header.Description}
	p := provenance.Of(d.meta)
	facts := []fact{
		{Label: "Type", Values: []value{text(d.kind)}},
		{Label: "File", Values: []value{code(d.meta.Path)}},
		{Label: "Written by", Values: []value{text(actor(p.Written)), instant(p.At, s.snapshot.At)}},
		{Label: "Last change", Values: []value{s.changed(b, d.meta)}},
	}
	if d.meta.Header.Status != "" {
		facts = append(facts, fact{Label: "Status", Values: []value{lifecycle(d.meta.Header.Status)}})
	}
	switch d.typed.(type) {
	case workflow.Plan, workflow.Decision, workflow.WorkItem:
		facts = append(facts, fact{Label: "Verified", Values: []value{verification(p)}})
	}
	if d.meta.Header.Status == workflow.Deprecated {
		page.Notices = append(page.Notices, []value{text("This document is deprecated.")})
	}
	typed, blocks := s.typed(b, d, &page)
	page.Blocks = append([]block{{ID: "facts", Heading: "Facts", Facts: append(facts, typed...)}}, blocks...)
	page.Blocks = append(page.Blocks, b.traceBlock(d), s.historyBlock(b, d.meta.ID))
	switch x := d.typed.(type) {
	case workflow.CommitMessage:
		page.body = body{BodyHeading: "Message", Verbatim: x.Body}
	case snapshot.Extension:
		page.body = s.rendered(b, d, "Text")
		page.Frontmatter = x.Frontmatter
	default:
		page.body = s.rendered(b, d, "Text")
	}
	return content{title: d.meta.Header.Title, template: "document", main: page}
}

func (s site) rendered(b *bundle, d document, heading string) body {
	r := markdown.Render(d.meta.Body, resolver{site: s, at: b, dir: path.Dir(d.meta.Path)})
	return body{BodyHeading: heading, Outline: r.Outline, Body: r.HTML}
}

// typed returns the typed facts of a document and the blocks of its lists.
func (s site) typed(b *bundle, d document, page *documentPage) ([]fact, []block) {
	switch x := d.typed.(type) {
	case workflow.Plan:
		return s.planFacts(b, x)
	case workflow.Decision:
		return decisionFacts(b, x, page)
	case workflow.WorkItem:
		return s.workFacts(b, x)
	case workflow.LogEntry:
		return logFacts(b, x)
	case workflow.Research:
		return s.researchFacts(b, x, page)
	case workflow.Critique:
		return s.critiqueFacts(b, x)
	case workflow.ImplementationNotes:
		return notesFacts(b, x)
	case workflow.Verdict:
		return verdictFacts(b, x)
	case workflow.CommitMessage:
		return []fact{{Label: "Work item", Values: []value{b.link(x.Work)}}, {Label: "Branch", Values: []value{code(x.Branch)}}}, nil
	case workflow.PullRequest:
		return []fact{{Label: "Work item", Values: []value{b.link(x.Work)}}, {Label: "Base", Values: []value{code(x.Base)}}, {Label: "Head", Values: []value{code(x.Head)}}, {Label: "Verdict", Values: []value{b.link(x.Verdict)}}, {Label: "Matches the verdict", Values: []value{yesNo(x.VerdictMatches)}}}, nil
	case workflow.InlineComment:
		return commentFacts(b, x), nil
	case workflow.CloseOut:
		return closeOutFacts(b, x)
	}
	return nil, nil
}

func (s site) planFacts(b *bundle, p workflow.Plan) ([]fact, []block) {
	var repositories []value
	for _, r := range p.Repositories {
		repositories = append(repositories, external(r.Name, r.Resource))
	}
	facts := []fact{{Label: "Owners", Values: texts(p.Owners)}, {Label: "Repositories", Values: repositories}, {Label: "Skills to consult", Values: codes(p.SkillsToConsult)}}
	criteria := table{Caption: "The success criteria and their close-out status", Head: []string{"Criterion", "Text", "Close-out status"}}
	for _, c := range b.View.Trace.Criteria {
		var status []value
		for _, closed := range c.CloseOut {
			status = append(status, criterionStatus(closed.Status))
		}
		if status == nil {
			status = []value{text("not closed out")}
		}
		criteria.Rows = append(criteria.Rows, row{ID: anchor("criterion", c.Criterion.ID), Cells: [][]value{{code(c.Criterion.ID)}, {text(c.Criterion.Text)}, status}})
	}
	return facts, []block{tableBlock("success-criteria", "Success criteria", "The plan has no success criterion.", criteria)}
}

// external links a name to a resource of another site, or shows the name
// alone when the resource is not a link of a kept scheme.
func external(name, resource string) value {
	if scheme, found := schemeOf(resource); found && schemes[scheme] {
		return value{Text: name, URL: resource, External: true}
	}
	return text(name)
}

func codes(list []string) []value {
	var out []value
	for _, s := range list {
		out = append(out, code(s))
	}
	return out
}

func decisionFacts(b *bundle, d workflow.Decision, page *documentPage) ([]fact, []block) {
	if d.SupersededBy != "" {
		page.Notices = append(page.Notices, []value{text("A later decision supersedes this decision: "), b.link(d.SupersededBy)})
	}
	facts := []fact{{Label: "State", Values: []value{decisionState(d.State)}}, {Label: "Owner", Values: []value{text(d.Owner)}}}
	answers := table{Caption: "The questions of research that this decision answers", Head: []string{"Research", "Question"}}
	for _, a := range d.Answers {
		answers.Rows = append(answers.Rows, row{Cells: [][]value{{b.link(a.Research)}, {code(a.Question)}}})
	}
	var blocks []block
	if len(answers.Rows) > 0 {
		blocks = append(blocks, block{ID: "answers", Heading: "Answers", Tables: []table{answers}})
	}
	accepts := table{Caption: "The criteria this decision accepts and the outcome of the latest verdict", Head: []string{"Work item", "Criterion", "Outcome", "Acceptance"}}
	for _, a := range d.Accepts {
		c := b.criterion(a.Work, a.Criterion)
		status := []value{accepted()}
		switch {
		case !c.Accepted():
			status = []value{word("not accepted", neutral)}
		case c.AcceptedBy != d.ID:
			status = b.acceptance(c)
		}
		accepts.Rows = append(accepts.Rows, row{Cells: [][]value{{b.link(a.Work)}, {link(a.Criterion, b.documentURL(a.Work)+"#"+anchor("criterion", a.Criterion))}, {outcome(c.Outcome)}, status}})
	}
	if len(accepts.Rows) > 0 {
		blocks = append(blocks, block{ID: "accepts", Heading: "Accepted criteria", Tables: []table{accepts}})
	}
	return facts, blocks
}

// criterion returns the progress of one criterion of a work item, or the zero
// Criterion when the bundle has no such item or criterion.
func (b *bundle) criterion(work workflow.ConceptID, id string) progress.Criterion {
	w, found := b.View.Model.WorkItem(work)
	if !found {
		return progress.Criterion{}
	}
	for _, c := range progress.Of(b.View.Model, w).Criteria {
		if c.Criterion.ID == id {
			return c
		}
	}
	return progress.Criterion{}
}

// acceptance shows that a decision accepts the criterion, with a link to it,
// and nothing for a criterion that no decision accepts.
func (b *bundle) acceptance(c progress.Criterion) []value {
	if !c.Accepted() {
		return nil
	}
	return []value{accepted(), b.link(c.AcceptedBy)}
}

func (s site) workFacts(b *bundle, w workflow.WorkItem) ([]fact, []block) {
	facts := []fact{
		{Label: "Kind", Values: []value{text(spoken(w.Kind))}},
		{Label: "Team", Values: []value{text(w.Team)}},
		{Label: "Repository", Values: []value{text(w.Repository)}},
		{Label: "Readiness", Values: []value{readiness(w.Readiness)}},
		{Label: "Skills to consult", Values: codes(w.SkillsToConsult)},
	}
	if w.Kind == workflow.WorkPackage {
		for _, p := range b.View.Packages {
			if p.ID == w.ID {
				facts = append(facts, fact{Label: "Next step", Values: []value{text(spoken(p.Next.Step)), text(spoken(p.Next.Reason))}})
			}
		}
		return facts, nil
	}
	results := map[string]progress.Criterion{}
	for _, c := range progress.Of(b.View.Model, w).Criteria {
		results[c.Criterion.ID] = c
	}
	criteria := table{Caption: "The acceptance criteria and the outcome of the latest verdict", Head: []string{"Criterion", "Text", "Verification", "Outcome", "Evidence"}}
	for _, c := range w.Criteria {
		r := results[c.ID]
		criteria.Rows = append(criteria.Rows, row{ID: anchor("criterion", c.ID), Cells: [][]value{{code(c.ID)}, {text(c.Text)}, {text(c.Verification)}, append([]value{outcome(r.Outcome)}, b.acceptance(r)...), {text(r.Evidence)}}})
	}
	blocks := []block{tableBlock("criteria", "Acceptance criteria", "The work item has no criterion.", criteria)}
	item, current := b.item(w.ID)
	if !current {
		return facts, blocks
	}
	facts = append(facts,
		fact{Label: "Stage", Values: []value{stage(item.Stage)}},
		fact{Label: "Proof", Values: []value{proofClass(item.Class)}},
		fact{Label: "Verdict", Values: proofOf(item.Proof)},
		fact{Label: "Next step", Values: []value{text(spoken(item.Next.Step)), text(spoken(item.Next.Reason))}},
	)
	check := s.check(b, item, b.documentURL(w.ID))
	return facts, append(blocks, block{ID: "tree-check", Heading: "Tree check", Check: &check})
}

func logFacts(b *bundle, l workflow.LogEntry) ([]fact, []block) {
	facts := []fact{{Label: "Skill", Values: []value{code(l.Skill)}}, {Label: "Action", Values: []value{text(string(l.Action))}}, {Label: "Authorization", Values: []value{text(l.Authorization)}}, {Label: "Account", Values: []value{text(l.Account)}}}
	list := table{Caption: "The dispositions this run recorded", Head: []string{"Source", "Item", "Disposition", "Rationale", "Touched"}}
	for _, d := range l.Dispositions {
		list.Rows = append(list.Rows, row{Cells: [][]value{{text(d.Source)}, {text(d.Item)}, {word(spoken(d.Disposition), neutral)}, {text(d.Rationale)}, b.links(d.Touched)}})
	}
	return facts, []block{tableBlock("dispositions", "Dispositions", "The run recorded no disposition.", list)}
}

func (s site) researchFacts(b *bundle, r workflow.Research, page *documentPage) ([]fact, []block) {
	for _, other := range b.View.Model.Research {
		if slices.Contains(other.Corrects, r.ID) {
			page.Notices = append(page.Notices, []value{text("Later research corrects this research: "), b.link(other.ID)})
		}
	}
	facts := []fact{{Label: "Subject", Values: []value{text(r.Subject)}}, {Label: "Kind", Values: []value{text(r.Kind)}}, {Label: "Roles", Values: texts(r.Roles)}, {Label: "Skills to consult", Values: codes(r.SkillsToConsult)}}
	questions := table{Caption: "The questions of this research", Head: []string{"Question", "Text", "Answered by"}}
	for _, q := range b.View.Trace.Questions {
		if q.Research == r.ID {
			questions.Rows = append(questions.Rows, row{ID: anchor("question", q.Question.ID), Cells: [][]value{{code(q.Question.ID)}, {text(q.Question.Text)}, answers(b, q)}})
		}
	}
	pages := table{Caption: "The corrections this research asks of pages", Head: []string{"Correction", "Page", "Text", "Disposition"}}
	for _, c := range b.View.Trace.PageCorrections {
		if c.Research == r.ID {
			pages.Rows = append(pages.Rows, row{ID: anchor("correction", c.Correction.ID), Cells: [][]value{{code(c.Correction.ID)}, {text(c.Correction.Page)}, {text(c.Correction.Text)}, dispositions(b, c.Records)}})
		}
	}
	return facts, []block{
		tableBlock("questions", "Questions", "The research asks no question.", questions),
		tableBlock("page-corrections", "Page corrections", "The research asks no correction of a page.", pages),
	}
}

func (s site) critiqueFacts(b *bundle, c workflow.Critique) ([]fact, []block) {
	facts := []fact{{Label: "Reviews", Values: []value{b.link(c.Plan)}}, {Label: "Lenses", Values: texts(c.Lenses)}, {Label: "Blind first pass", Values: []value{yesNo(c.Blind)}}}
	found := table{Caption: "The findings of this critique", Head: findingHead(false)}
	for _, f := range b.View.Trace.Findings {
		if f.Critique == c.ID {
			found.Rows = append(found.Rows, row{ID: anchor("finding", f.Finding.ID), Cells: findingCells(b, f)})
		}
	}
	return facts, []block{tableBlock("findings-of-critique", "Findings", "The critique has no finding.", found)}
}

func notesFacts(b *bundle, n workflow.ImplementationNotes) ([]fact, []block) {
	facts := []fact{{Label: "Work item", Values: []value{b.link(n.Work)}}, {Label: "Worktree", Values: []value{code(n.Worktree)}}, {Label: "Branch", Values: []value{code(n.Branch)}}}
	tasks := table{Caption: "The tasks of the implementation", Head: []string{"Task", "Concern", "Summary"}}
	for _, t := range n.Tasks {
		tasks.Rows = append(tasks.Rows, row{Cells: [][]value{{code(t.ID)}, {text(t.Concern)}, {text(t.Summary)}}})
	}
	notes := table{Caption: "Where a decision shaped the code", Head: []string{"Decision", "Location", "Note"}}
	for _, d := range n.DecisionNotes {
		notes.Rows = append(notes.Rows, row{Cells: [][]value{{b.link(d.Decision)}, {code(d.Location)}, {text(d.Note)}}})
	}
	checks := table{Caption: "The checks the implementer ran", Head: []string{"Command", "Result"}}
	for _, c := range n.Checks {
		checks.Rows = append(checks.Rows, row{Cells: [][]value{{code(c.Command)}, {text(c.Result)}}})
	}
	self := table{Caption: "The criteria as the implementer checked them", Head: []string{"Criterion", "Result"}}
	for _, c := range n.SelfChecks {
		self.Rows = append(self.Rows, row{Cells: [][]value{{code(c.Criterion)}, {text(spoken(c.Result))}}})
	}
	return facts, []block{
		tableBlock("tasks", "Tasks", "The notes list no task.", tasks),
		tableBlock("decision-notes", "Decision notes", "The notes cite no decision.", notes),
		tableBlock("checks", "Checks", "The notes list no check.", checks),
		tableBlock("self-checks", "Self-checks", "The notes list no self-check.", self),
	}
}

func verdictFacts(b *bundle, v workflow.Verdict) ([]fact, []block) {
	facts := []fact{
		{Label: "Work item", Values: []value{b.link(v.Work)}},
		{Label: "Source", Values: []value{text(spoken(v.Source))}},
		{Label: "Worktree hash", Values: hash(v.WorktreeHashMethod, v.WorktreeHash)},
		{Label: "Change hash", Values: hash(v.ChangeHashMethod, v.ChangeHash)},
	}
	results := table{Caption: "The outcome of each criterion with its evidence", Head: []string{"Criterion", "Outcome", "Evidence"}}
	latest := b.latest(v)
	for _, r := range v.Results {
		var accepts []value
		if latest {
			accepts = b.acceptance(b.criterion(v.Work, r.Criterion))
		}
		results.Rows = append(results.Rows, row{ID: anchor("criterion", r.Criterion), Cells: [][]value{{code(r.Criterion)}, append([]value{outcome(r.Outcome)}, accepts...), {text(r.Evidence)}}})
	}
	return facts, []block{tableBlock("results", "Results", "The verdict has no result.", results)}
}

// latest reports the verdict that is the latest of its work item, the only
// one whose failed results a decision accepts.
func (b *bundle) latest(v workflow.Verdict) bool {
	w, found := b.View.Model.WorkItem(v.Work)
	if !found {
		return false
	}
	item := progress.Of(b.View.Model, w)
	return item.Verdict != nil && item.Verdict.ID == v.ID
}

// proofOf shows the outcome of the latest verdict of an item and who made
// it.
func proofOf(p progress.Proof) []value {
	if p.Source == "" {
		return []value{text("no verdict")}
	}
	return []value{text(spoken(p.Outcome)), text("by " + spoken(p.Source))}
}

// hash shows a hash with its method; the method none records no hash.
func hash(method workflow.HashMethod, h string) []value {
	if h == "" {
		return []value{text("method " + string(method) + ", no hash")}
	}
	return []value{text("method " + string(method)), code(h)}
}

func commentFacts(b *bundle, c workflow.InlineComment) []fact {
	facts := []fact{
		{Label: "Work item", Values: []value{b.link(c.Work)}},
		{Label: "File", Values: []value{code(c.FilePath)}},
		{Label: "Line", Values: []value{text(strconv.Itoa(c.Line) + ", " + string(c.Side) + " side")}},
		{Label: "Marker", Values: []value{code(c.Marker)}},
		{Label: "Label", Values: []value{text(string(c.Label))}},
	}
	if c.Decision != "" {
		facts = append(facts, fact{Label: "Decision", Values: []value{b.link(c.Decision)}})
	}
	return facts
}

func closeOutFacts(b *bundle, c workflow.CloseOut) ([]fact, []block) {
	facts := []fact{{Label: "Plan", Values: []value{b.link(c.Plan)}}, {Label: "Package", Values: []value{b.link(c.Package)}}, {Label: "Result", Values: []value{closeOutResult(c.Result)}}, {Label: "Source", Values: []value{text(spoken(c.Source))}}}
	criteria := table{Caption: "Each criterion of the close-out", Head: []string{"Criterion", "Success criterion", "Status", "Gate", "Owner", "Evidence"}}
	for _, x := range c.Criteria {
		criteria.Rows = append(criteria.Rows, row{ID: anchor("criterion", x.Criterion), Cells: [][]value{{code(x.Criterion)}, {code(x.SuccessCriterion)}, {criterionStatus(x.Status)}, {text(x.Gate)}, {text(x.Owner)}, {text(x.Evidence)}}})
	}
	blockers := table{Caption: "What blocks the remaining criteria", Head: []string{"Blocker", "Kind", "Owner", "Gates"}}
	for _, x := range c.Blockers {
		blockers.Rows = append(blockers.Rows, row{Cells: [][]value{{text(x.Name)}, {text(spoken(x.Kind))}, {text(x.Owner)}, codes(x.Gates)}})
	}
	register := table{Caption: "The decisions that are not settled", Head: []string{"Question", "Owner", "Recommendation", "Recorded"}}
	for _, x := range c.Register {
		register.Rows = append(register.Rows, row{Cells: [][]value{{text(x.Question)}, {text(x.Owner)}, {text(x.Recommendation)}, {yesNo(x.Recorded)}}})
	}
	var seeds [][]value
	for _, x := range c.Seeds {
		seeds = append(seeds, []value{text(x.Title)})
	}
	seedBlock := block{ID: "seeds", Heading: "Follow-up seeds", List: seeds}
	if seeds == nil {
		seedBlock.Intro = []value{text("The close-out names no follow-up.")}
	}
	return facts, []block{
		tableBlock("close-out-criteria", "Criteria", "The close-out has no criterion.", criteria),
		tableBlock("blockers", "Blockers", "Nothing blocks a criterion.", blockers),
		tableBlock("register", "Register", "Every decision is settled.", register),
		seedBlock,
	}
}
