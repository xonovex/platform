package workflow_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func at(text string) time.Time {
	instant, err := time.Parse(time.RFC3339, text)
	if err != nil {
		panic(err)
	}
	return instant
}

func decode(files map[string]string) (workflow.Model, []string) {
	var source okf.Source
	for path, text := range files {
		source.Files = append(source.Files, okf.File{Path: path, Text: text})
	}
	model, found := workflow.Decode(okf.Load(source, goyaml.New()))
	var messages []string
	for _, f := range found {
		messages = append(messages, f.Code+" "+f.Path+": "+f.Message)
	}
	return model, messages
}

const gen = "generated: {by: skill/1, at: 2026-10-20T10:00:00Z}\n"

func doc(kind, schema, extra string) string {
	return "---\ntype: " + kind + "\nschema: " + schema + "\ntitle: T\n" + gen + extra + "---\nbody text\n"
}

func TestDecodeHeader(t *testing.T) {
	text := "---\ntype: Workflow Plan\nschema: workflow/plan/1\ntitle: Fare capping\ndescription: Cap fares.\n" + gen +
		"verified: {by: human:owner, at: 2026-10-21T10:00:00Z}\nstatus: draft\nstale_after: 2027-01-01T00:00:00Z\n" +
		"tags: [a, b]\nresource: https://example.org/x\nunknown_key: kept\n" +
		"sources:\n  - resource: https://example.org/s\n    id: s1\n    title: Source\n    author: Ann\n    last_modified: 2026-09-01T00:00:00Z\n    usage_count: 3\n  - resource: https://example.org/t\n    id: s2\n" +
		"owners: [Pricing]\nrepositories:\n  - name: pricing\n    resource: https://git.example.org/pricing\nsuccess_criteria:\n  - id: s1\n    text: Fares are capped.\n  - id: s2\n    text: Caps are reported.\nskills_to_consult: [writing-go]\n---\nBody here.\n"
	model, problems := decode(map[string]string{"plan.md": text})
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	plan := model.Plan
	if plan == nil {
		t.Fatal("no plan")
	}
	want := workflow.Header{
		Type: "Workflow Plan", Schema: "workflow/plan/1", Title: "Fare capping", Description: "Cap fares.",
		Generated:  workflow.Event{By: "skill/1", At: at("2026-10-20T10:00:00Z")},
		Verified:   []workflow.Event{{By: "human:owner", At: at("2026-10-21T10:00:00Z")}},
		Status:     workflow.Draft,
		StaleAfter: at("2027-01-01T00:00:00Z"),
		Sources: []workflow.Source{
			{Resource: "https://example.org/s", ID: "s1", Title: "Source", Author: "Ann", LastModified: at("2026-09-01T00:00:00Z"), UsageCount: 3},
			{Resource: "https://example.org/t", ID: "s2"},
		},
		Tags:     []string{"a", "b"},
		Resource: "https://example.org/x",
	}
	if !reflect.DeepEqual(plan.Header, want) {
		t.Errorf("header\n got %+v\nwant %+v", plan.Header, want)
	}
	if plan.ID != "plan" || plan.Path != "plan.md" || plan.Body != "Body here.\n" || plan.Frontmatter["unknown_key"] != "kept" {
		t.Errorf("meta: %+v", plan.Meta)
	}
	if !reflect.DeepEqual(plan.Owners, []string{"Pricing"}) || !reflect.DeepEqual(plan.Repositories, []workflow.Repository{{Name: "pricing", Resource: "https://git.example.org/pricing"}}) || !reflect.DeepEqual(plan.SuccessCriteria, []workflow.SuccessCriterion{{ID: "s1", Text: "Fares are capped."}, {ID: "s2", Text: "Caps are reported."}}) || !reflect.DeepEqual(plan.SkillsToConsult, []string{"writing-go"}) {
		t.Errorf("plan fields: %+v", plan)
	}
	if plan.Metadata().ID != "plan" {
		t.Error("Metadata")
	}
}

func TestVerifiedAndStatus(t *testing.T) {
	tests := []struct {
		name     string
		extra    string
		verified []workflow.Event
		status   workflow.Status
	}{
		{"absent", "", nil, workflow.Stable},
		{"one event", "verified: {by: a, at: 2026-10-21T10:00:00Z}\n", []workflow.Event{{By: "a", At: at("2026-10-21T10:00:00Z")}}, workflow.Stable},
		{"list", "verified:\n  - {by: a, at: 2026-10-21T10:00:00Z}\n  - {by: b, at: 2026-10-22T10:00:00Z}\n", []workflow.Event{{By: "a", At: at("2026-10-21T10:00:00Z")}, {By: "b", At: at("2026-10-22T10:00:00Z")}}, workflow.Stable},
		{"deprecated", "status: deprecated\n", nil, workflow.Deprecated},
		{"explicit stable", "status: stable\n", nil, workflow.Stable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model, problems := decode(map[string]string{"log/2026-10-20-x-aaaa.md": doc("Workflow Log Entry", "workflow/log-entry/1", tt.extra)})
			if len(problems) != 0 || len(model.LogEntries) != 1 {
				t.Fatalf("model %+v problems %v", model, problems)
			}
			header := model.LogEntries[0].Header
			if !reflect.DeepEqual(header.Verified, tt.verified) || header.Status != tt.status {
				t.Errorf("verified %v status %q", header.Verified, header.Status)
			}
		})
	}
}

func TestDecodeTypes(t *testing.T) {
	files := map[string]string{
		"decisions/b-aaaa.md": doc("Workflow Decision", "workflow/decision/1", "state: partly-settled\nowner: Ann\ndepends_on: [decisions/a-aaaa]\nblocks: [work/w-aaaa]\nsupersedes: [decisions/old-aaaa]\nsuperseded_by: decisions/c-aaaa\nanswers:\n  - research: research/r-aaaa\n    question: q1\naccepts:\n  - work: work/w-aaaa\n    criterion: c1\n"),
		"decisions/a-aaaa.md": doc("Workflow Decision", "workflow/decision/1", "state: settled\n"),
		"work/pkg-aaaa.md":    doc("Workflow Work Item", "workflow/work-item/1", "kind: work-package\n"),
		"work/w-aaaa.md": doc("Workflow Work Item", "workflow/work-item/1",
			"kind: work-item\nparent: work/pkg-aaaa\nteam: Core\nrepository: repo\nreadiness: waiting\nwaits_on: [decisions/a-aaaa]\ndepends_on: [work/x-aaaa]\ndecisions: [decisions/b-aaaa]\nskills_to_consult: [s1]\ncriteria:\n  - id: c1\n    text: Does it.\n    verification: Run it.\n"),
		"log/2026-10-20-x-aaaa.md":             doc("Workflow Log Entry", "workflow/log-entry/1", "skill: writing-plan\naction: Creation\nauthorization: operator\naccount: acct\ntouched: [plan, work/w-aaaa]\n"),
		"log/2026-10-21-revising-plan-aaaa.md": doc("Workflow Log Entry", "workflow/log-entry/1", "skill: revising-plan\naction: Update\ndispositions:\n  - source: critiques/c-aaaa\n    item: f1\n    disposition: partly-applied\n    rationale: Half fits.\n    touched: [plan]\n  - source: FIXME in plan.md\n    item: Note\n    disposition: sent-to-settling-questions\n    rationale: A choice.\n    touched: []\n"),
		"research/r-aaaa.md":                   doc("Workflow Research", "workflow/research/1", "subject: S\nkind: migration\nroles: [producer, target]\nquestions:\n  - id: q1\n    text: Why?\ncorrects: [plan]\npage_corrections:\n  - id: p1\n    page: docs/a.md\n    text: Fix the claim.\nskills_to_consult: [s2]\n"),
		"critiques/c-aaaa.md":                  doc("Workflow Critique", "workflow/critique/1", "plan: plan\nlenses: [risk, scope]\nblind: true\nfindings:\n  - {id: f1, title: Gap, severity: high, confidence: likely, pass: first, review: changed, section: Scope, failure_mode: Breaks., evidence: Seen., direction: Fix.}\n  - {id: f2, title: Late, severity: low, confidence: possible, pass: second, section: Order, failure_mode: Slips., evidence: Guess., direction: Reorder.}\n"),
		"implementation/w-aaaa/notes.md": doc("Workflow Implementation Notes", "workflow/implementation-notes/1",
			"work: work/w-aaaa\nworktree: /tmp/wt\nbranch: feat\ntasks:\n  - id: t1\n    concern: api\n    summary: Did.\ndecision_notes:\n  - decision: decisions/a-aaaa\n    location: a.go:3\n    note: Why.\nchecks:\n  - command: go test\n    result: pass\nself_check:\n  - {criterion: c1, result: met}\n  - {criterion: c2, result: not-checked}\n"),
		"verdicts/v-aaaa.md":                             doc("Workflow Verdict", "workflow/verdict/1", "work: work/w-aaaa\nworktree_hash_method: git\nworktree_hash: abc123\nchange_hash_method: git\nchange_hash: def456\nsource: independent\nresults:\n  - criterion: c1\n    result: pass\n    evidence: Ran.\n"),
		"deliveries/w-aaaa/commit-messages/ship-aaaa.md": doc("Workflow Commit Message", "workflow/commit-message/1", "work: work/w-aaaa\nbranch: feat\nfollows: deliveries/w-aaaa/commit-messages/rename-aaaa\npaths: [a.go]\n"),
		"deliveries/w-aaaa/pull-request.md":              doc("Workflow Pull Request Description", "workflow/pull-request/1", "work: work/w-aaaa\nbase: main\nhead: feat\nverdict: verdicts/v-aaaa\nverdict_matches: true\n"),
		"deliveries/w-aaaa/comments/abcd.md":             doc("Workflow Inline Comment", "workflow/inline-comment/1", "work: work/w-aaaa\npath: a.go\nline: 12\nside: right\nmarker: M1\nlabel: decision\ndecision: decisions/a-aaaa\n"),
		"close-out.md":                                   doc("Workflow Close-out Record", "workflow/close-out/1", "plan: plan\npackage: work/pkg-aaaa\nresult: partly-met\nsource: independent\ncriteria:\n  - criterion: Capped.\n    success_criterion: s1\n    status: gated\n    gate: Review.\n    owner: Ann\n    evidence: Waits.\n  - {criterion: Reported., success_criterion: s2, status: met, evidence: Seen.}\nblockers:\n  - {name: Review, kind: human-gate, owner: Ann, gates: [Capped.]}\nregister:\n  - {question: Which cap, owner: Ann, recommendation: Daily., recorded: true}\nseeds:\n  - title: Report caps\n"),
		"extension.md":                                   doc("Acme Thing", "acme/thing/1", ""),
	}
	model, problems := decode(files)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if len(model.Decisions) != 2 || model.Decisions[0].ID != "decisions/a-aaaa" {
		t.Fatalf("decisions not in ID order: %+v", model.Decisions)
	}
	wantDecision := workflow.Decision{
		State: workflow.PartlySettled, Owner: "Ann", DependsOn: []workflow.ConceptID{"decisions/a-aaaa"},
		Blocks: []workflow.ConceptID{"work/w-aaaa"}, Supersedes: []workflow.ConceptID{"decisions/old-aaaa"}, SupersededBy: "decisions/c-aaaa",
		Answers: []workflow.Answer{{Research: "research/r-aaaa", Question: "q1"}},
		Accepts: []workflow.Acceptance{{Work: "work/w-aaaa", Criterion: "c1"}},
	}
	got := model.Decisions[1]
	got.Meta = workflow.Meta{}
	if !reflect.DeepEqual(got, wantDecision) {
		t.Errorf("decision %+v", got)
	}
	if d, ok := model.Decision("decisions/b-aaaa"); !ok || d.Owner != "Ann" {
		t.Error("Decision lookup")
	}
	if _, ok := model.Decision("decisions/zzz"); ok {
		t.Error("Decision found a missing ID")
	}
	if _, ok := model.Decision("a"); ok {
		t.Error("Decision found an ID before the first")
	}

	if len(model.WorkItems) != 2 {
		t.Fatalf("work items: %d", len(model.WorkItems))
	}
	if pkg, ok := model.WorkItem("work/pkg-aaaa"); !ok || pkg.Kind != workflow.WorkPackage {
		t.Errorf("package %+v", pkg)
	}
	item, _ := model.WorkItem("work/w-aaaa")
	item.Meta = workflow.Meta{}
	wantItem := workflow.WorkItem{
		Kind: workflow.Item, Parent: "work/pkg-aaaa", Team: "Core", Repository: "repo", Readiness: workflow.Waiting,
		WaitsOn: []workflow.ConceptID{"decisions/a-aaaa"}, DependsOn: []workflow.ConceptID{"work/x-aaaa"}, Decisions: []workflow.ConceptID{"decisions/b-aaaa"},
		Criteria: []workflow.Criterion{{ID: "c1", Text: "Does it.", Verification: "Run it."}}, SkillsToConsult: []string{"s1"},
	}
	if !reflect.DeepEqual(item, wantItem) {
		t.Errorf("work item %+v", item)
	}

	entry := model.LogEntries[0]
	if entry.Skill != "writing-plan" || entry.Action != workflow.Creation || entry.Authorization != "operator" || entry.Account != "acct" || !reflect.DeepEqual(entry.Touched, []workflow.ConceptID{"plan", "work/w-aaaa"}) {
		t.Errorf("log entry %+v", entry)
	}
	if len(model.LogEntries) != 2 {
		t.Fatalf("log entries: %d", len(model.LogEntries))
	}
	wantDispositions := []workflow.Disposition{
		{Source: "critiques/c-aaaa", Item: "f1", Disposition: workflow.DispositionPartlyApplied, Rationale: "Half fits.", Touched: []workflow.ConceptID{"plan"}},
		{Source: "FIXME in plan.md", Item: "Note", Disposition: workflow.DispositionSentToSettlingQuestions, Rationale: "A choice."},
	}
	if got := model.LogEntries[1].Dispositions; !reflect.DeepEqual(got, wantDispositions) || entry.Dispositions != nil {
		t.Errorf("dispositions %+v, plain entry %+v", got, entry.Dispositions)
	}
	r := model.Research[0]
	if r.Subject != "S" || r.Kind != "migration" || !reflect.DeepEqual(r.Roles, []string{"producer", "target"}) || !reflect.DeepEqual(r.Questions, []workflow.Question{{ID: "q1", Text: "Why?"}}) || !reflect.DeepEqual(r.Corrects, []workflow.ConceptID{"plan"}) || !reflect.DeepEqual(r.PageCorrections, []workflow.PageCorrection{{ID: "p1", Page: "docs/a.md", Text: "Fix the claim."}}) || !reflect.DeepEqual(r.SkillsToConsult, []string{"s2"}) {
		t.Errorf("research %+v", r)
	}
	c := model.Critiques[0]
	if c.Plan != "plan" || !reflect.DeepEqual(c.Lenses, []string{"risk", "scope"}) || !c.Blind {
		t.Errorf("critique %+v", c)
	}
	wantFindings := []workflow.Finding{
		{ID: "f1", Title: "Gap", Severity: workflow.SeverityHigh, Confidence: workflow.ConfidenceLikely, Pass: workflow.PassFirst, Review: workflow.ReviewChanged, Section: "Scope", FailureMode: "Breaks.", Evidence: "Seen.", Direction: "Fix."},
		{ID: "f2", Title: "Late", Severity: workflow.SeverityLow, Confidence: workflow.ConfidencePossible, Pass: workflow.PassSecond, Section: "Order", FailureMode: "Slips.", Evidence: "Guess.", Direction: "Reorder."},
	}
	if !reflect.DeepEqual(c.Findings, wantFindings) {
		t.Errorf("findings %+v", c.Findings)
	}
	n := model.ImplementationNotes[0]
	if n.Work != "work/w-aaaa" || n.Worktree != "/tmp/wt" || n.Branch != "feat" ||
		!reflect.DeepEqual(n.Tasks, []workflow.Task{{ID: "t1", Concern: "api", Summary: "Did."}}) ||
		!reflect.DeepEqual(n.DecisionNotes, []workflow.DecisionNote{{Decision: "decisions/a-aaaa", Location: "a.go:3", Note: "Why."}}) ||
		!reflect.DeepEqual(n.Checks, []workflow.CheckRun{{Command: "go test", Result: "pass"}}) ||
		!reflect.DeepEqual(n.SelfChecks, []workflow.SelfCheckResult{{Criterion: "c1", Result: workflow.SelfCheckMet}, {Criterion: "c2", Result: workflow.SelfCheckNotChecked}}) {
		t.Errorf("notes %+v", n)
	}
	v := model.Verdicts[0]
	if v.Work != "work/w-aaaa" || v.WorktreeHashMethod != workflow.HashGit || v.WorktreeHash != "abc123" || v.ChangeHashMethod != workflow.HashGit || v.ChangeHash != "def456" || v.Source != workflow.Independent ||
		!reflect.DeepEqual(v.Results, []workflow.Result{{Criterion: "c1", Outcome: workflow.Pass, Evidence: "Ran."}}) {
		t.Errorf("verdict %+v", v)
	}
	if m := model.CommitMessages[0]; m.Work != "work/w-aaaa" || m.Branch != "feat" || m.Follows != "deliveries/w-aaaa/commit-messages/rename-aaaa" || !reflect.DeepEqual(m.Paths, []string{"a.go"}) {
		t.Errorf("commit message %+v", m)
	}
	p := model.PullRequests[0]
	if p.Work != "work/w-aaaa" || p.Base != "main" || p.Head != "feat" || p.Verdict != "verdicts/v-aaaa" || !p.VerdictMatches {
		t.Errorf("pull request %+v", p)
	}
	k := model.InlineComments[0]
	if k.Work != "work/w-aaaa" || k.FilePath != "a.go" || k.Line != 12 || k.Side != workflow.Right || k.Marker != "M1" || k.Label != workflow.DecisionLabel || k.Decision != "decisions/a-aaaa" {
		t.Errorf("inline comment %+v", k)
	}
	co := model.CloseOut
	if co == nil || co.Plan != "plan" || co.Package != "work/pkg-aaaa" || co.Result != workflow.PartlyMet || co.Source != workflow.Independent ||
		!reflect.DeepEqual(co.Criteria, []workflow.CloseOutCriterion{
			{Criterion: "Capped.", SuccessCriterion: "s1", Status: workflow.CriterionGated, Gate: "Review.", Owner: "Ann", Evidence: "Waits."},
			{Criterion: "Reported.", SuccessCriterion: "s2", Status: workflow.CriterionMet, Evidence: "Seen."},
		}) ||
		!reflect.DeepEqual(co.Blockers, []workflow.Blocker{{Name: "Review", Kind: workflow.BlockerHumanGate, Owner: "Ann", Gates: []string{"Capped."}}}) ||
		!reflect.DeepEqual(co.Register, []workflow.Registration{{Question: "Which cap", Owner: "Ann", Recommendation: "Daily.", Recorded: true}}) ||
		!reflect.DeepEqual(co.Seeds, []workflow.Seed{{Title: "Report caps"}}) {
		t.Errorf("close-out %+v", co)
	}
}

func TestPullRequestWithoutVerdict(t *testing.T) {
	model, _ := decode(map[string]string{"deliveries/w-aaaa/pull-request.md": doc("Workflow Pull Request Description", "workflow/pull-request/1", "work: work/w-aaaa\nverdict: none\n")})
	if got := model.PullRequests[0]; got.Verdict != "" || got.VerdictMatches {
		t.Errorf("pull request %+v", got)
	}
}

func TestDecodeSkipsWhatItCannotRead(t *testing.T) {
	model, problems := decode(map[string]string{
		"a.md":     "no frontmatter\n",
		"b.md":     "---\ntitle: no type\n---\n",
		"c.md":     "---\n- a list\n---\n",
		"index.md": "---\ntype: Workflow Plan\nschema: workflow/plan/1\n---\n",
	})
	if len(problems) != 0 || !reflect.DeepEqual(model, workflow.Model{}) {
		t.Errorf("model %+v problems %v", model, problems)
	}
}

func TestDecodeSchemaVersion(t *testing.T) {
	tests := []struct {
		name    string
		schema  string
		message string
	}{
		{"newer version", "workflow/plan/2", "this library reads workflow/plan/1, not workflow/plan/2"},
		{"absent", "", "this library reads workflow/plan/1, not "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := "---\ntype: Workflow Plan\n" + gen + "---\n"
			if tt.schema != "" {
				text = "---\ntype: Workflow Plan\nschema: " + tt.schema + "\n" + gen + "---\n"
			}
			model, problems := decode(map[string]string{"plan.md": text})
			if model.Plan != nil {
				t.Error("model holds the plan")
			}
			if want := []string{report.Model + " plan.md: " + tt.message}; !reflect.DeepEqual(problems, want) {
				t.Errorf("problems %v, want %v", problems, want)
			}
		})
	}
}

func TestDecodeLineOfSchemaFinding(t *testing.T) {
	var source okf.Source
	source.Files = []okf.File{{Path: "plan.md", Text: "---\ntype: Workflow Plan\nschema: workflow/plan/9\n---\n"}}
	_, found := workflow.Decode(okf.Load(source, goyaml.New()))
	if len(found) != 1 || found[0].Line != 3 {
		t.Errorf("findings %+v", found)
	}
}

func TestDocumentsListsEveryDocumentInConceptIDOrder(t *testing.T) {
	m := func(id string) workflow.Meta { return workflow.Meta{ID: workflow.ConceptID(id)} }
	model := workflow.Model{
		Plan:                &workflow.Plan{Meta: m("plan")},
		Decisions:           []workflow.Decision{{Meta: m("decisions/b")}, {Meta: m("decisions/a")}},
		WorkItems:           []workflow.WorkItem{{Meta: m("work/w")}},
		LogEntries:          []workflow.LogEntry{{Meta: m("log/l")}},
		Research:            []workflow.Research{{Meta: m("research/r")}},
		Critiques:           []workflow.Critique{{Meta: m("critiques/c")}},
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: m("implementation/w/notes")}},
		Verdicts:            []workflow.Verdict{{Meta: m("verdicts/w")}},
		CommitMessages:      []workflow.CommitMessage{{Meta: m("deliveries/w/commit-messages/ship-aaaa")}},
		PullRequests:        []workflow.PullRequest{{Meta: m("deliveries/w/pull-request")}},
		InlineComments:      []workflow.InlineComment{{Meta: m("deliveries/w/comments/k")}},
		CloseOut:            &workflow.CloseOut{Meta: m("close-out")},
	}
	var ids []workflow.ConceptID
	for _, d := range model.Documents() {
		ids = append(ids, d.ID)
	}
	want := []workflow.ConceptID{
		"close-out", "critiques/c", "decisions/a", "decisions/b", "deliveries/w/comments/k", "deliveries/w/commit-messages/ship-aaaa",
		"deliveries/w/pull-request", "implementation/w/notes", "log/l", "plan", "research/r", "verdicts/w", "work/w",
	}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("documents %v, want %v", ids, want)
	}
	if got := (workflow.Model{}).Documents(); got != nil {
		t.Errorf("documents of an empty model %v", got)
	}
}
