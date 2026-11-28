package trace_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

const (
	plan      = workflow.ConceptID("plan")
	research  = workflow.ConceptID("research/sources-aaaa")
	earlier   = workflow.ConceptID("research/early-aaaa")
	first     = workflow.ConceptID("decisions/first-aaaa")
	second    = workflow.ConceptID("decisions/second-aaaa")
	review    = workflow.ConceptID("critiques/round-bbbb")
	pack      = workflow.ConceptID("work/rollout-aaaa")
	api       = workflow.ConceptID("work/api-aaaa")
	mail      = workflow.ConceptID("work/mail-aaaa")
	notes     = workflow.ConceptID("implementation/api-aaaa/notes")
	verdict   = workflow.ConceptID("verdicts/api-aaaa")
	commit    = workflow.ConceptID("deliveries/api-aaaa/commit-messages/ship-aaaa")
	request   = workflow.ConceptID("deliveries/api-aaaa/pull-request")
	comment   = workflow.ConceptID("deliveries/api-aaaa/comments/wnd4")
	closeOut  = workflow.ConceptID("close-out")
	revisions = workflow.ConceptID("log/2026-11-26-revising-plan-aaaa")
)

func sourced(id workflow.ConceptID, sources ...workflow.Source) workflow.Meta {
	m := meta(string(id))
	m.Header.Sources = sources
	return m
}

// base holds one document of every type and no relation, so each case adds
// the relation it proves.
func base() workflow.Model {
	return workflow.Model{
		Plan:                &workflow.Plan{Meta: meta(string(plan))},
		Research:            []workflow.Research{{Meta: meta(string(earlier))}, {Meta: meta(string(research))}},
		Decisions:           []workflow.Decision{{Meta: meta(string(first))}, {Meta: meta(string(second))}},
		Critiques:           []workflow.Critique{{Meta: meta(string(review))}},
		WorkItems:           []workflow.WorkItem{{Meta: meta(string(api))}, {Meta: meta(string(mail))}, {Meta: meta(string(pack)), Kind: workflow.WorkPackage}},
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: meta(string(notes))}},
		Verdicts:            []workflow.Verdict{{Meta: meta(string(verdict))}},
		CommitMessages:      []workflow.CommitMessage{{Meta: meta(string(commit))}},
		PullRequests:        []workflow.PullRequest{{Meta: meta(string(request))}},
		InlineComments:      []workflow.InlineComment{{Meta: meta(string(comment))}},
		CloseOut:            &workflow.CloseOut{Meta: meta(string(closeOut))},
		LogEntries:          []workflow.LogEntry{{Meta: meta(string(revisions)), Skill: "revising-plan"}},
	}
}

func link(from, to workflow.ConceptID, kind trace.LinkKind, record workflow.ConceptID, detail ...string) trace.Link {
	return trace.Link{From: from, To: to, Kind: kind, Record: record, Detail: detail}
}

func TestEveryRecordedRelationIsOneLinkFromUpstreamToDownstream(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*workflow.Model)
		want   []trace.Link
	}{
		"a source path from the root cites": {
			func(m *workflow.Model) {
				m.Decisions[0].Meta = sourced(first, workflow.Source{Resource: "/research/sources-aaaa.md#questions", ID: "s1"})
			},
			[]trace.Link{link(research, first, trace.Cites, first, "s1")},
		},
		"a relative source path cites": {
			func(m *workflow.Model) {
				m.Decisions[0].Meta = sourced(first, workflow.Source{Resource: "../plan.md"}, workflow.Source{Resource: "second-aaaa.md", ID: "s2"})
			},
			[]trace.Link{link(second, first, trace.Cites, first, "s2"), link(plan, first, trace.Cites, first)},
		},
		"corrects": {
			func(m *workflow.Model) { m.Research[1].Corrects = []workflow.ConceptID{earlier} },
			[]trace.Link{link(earlier, research, trace.Corrects, research)},
		},
		"answers with the questions": {
			func(m *workflow.Model) {
				m.Decisions[0].Answers = []workflow.Answer{{Research: research, Question: "q1"}, {Research: research, Question: "q2"}}
			},
			[]trace.Link{link(research, first, trace.Answers, first, "q1", "q2")},
		},
		"reviews": {
			func(m *workflow.Model) { m.Critiques[0].Plan = plan },
			[]trace.Link{link(plan, review, trace.Reviews, review)},
		},
		"closes out the plan with its success criteria and the package": {
			func(m *workflow.Model) {
				m.CloseOut.Plan, m.CloseOut.Package = plan, pack
				m.CloseOut.Criteria = []workflow.CloseOutCriterion{{Criterion: "a", SuccessCriterion: "s1"}, {Criterion: "b"}}
			},
			[]trace.Link{link(plan, closeOut, trace.ClosesOut, closeOut, "s1"), link(pack, closeOut, trace.ClosesOut, closeOut)},
		},
		"seeds": {
			func(m *workflow.Model) { m.CloseOut.Seeds = []workflow.Seed{{Title: "One"}, {Title: "Two"}} },
			[]trace.Link{{From: closeOut, Kind: trace.Seeds, Record: closeOut}, {From: closeOut, Kind: trace.Seeds, Record: closeOut, Seed: 1}},
		},
		"applies and waits on": {
			func(m *workflow.Model) {
				m.WorkItems[0].Decisions = []workflow.ConceptID{first}
				m.WorkItems[0].WaitsOn = []workflow.ConceptID{second}
			},
			[]trace.Link{link(first, api, trace.Applies, api), link(second, api, trace.WaitsOn, api)},
		},
		"accepts with the criteria": {
			func(m *workflow.Model) {
				m.Decisions[0].Accepts = []workflow.Acceptance{{Work: api, Criterion: "c2"}, {Work: api, Criterion: "c3"}}
			},
			[]trace.Link{link(first, api, trace.Accepts, first, "c2", "c3")},
		},
		"used in code with the locations, and implements": {
			func(m *workflow.Model) {
				m.ImplementationNotes[0].Work = api
				m.ImplementationNotes[0].DecisionNotes = []workflow.DecisionNote{{Decision: first, Location: "a.go:3"}, {Decision: first, Location: "b.go:9"}}
			},
			[]trace.Link{link(first, notes, trace.UsedInCode, notes, "a.go:3", "b.go:9"), link(api, notes, trace.Implements, notes)},
		},
		"explains and delivers": {
			func(m *workflow.Model) { m.InlineComments[0].Work, m.InlineComments[0].Decision = api, first },
			[]trace.Link{link(first, comment, trace.Explains, comment), link(api, comment, trace.Delivers, comment)},
		},
		"validates": {
			func(m *workflow.Model) { m.Verdicts[0].Work = api },
			[]trace.Link{link(api, verdict, trace.Validates, verdict)},
		},
		"a commit message and a pull request deliver and the pull request cites the verdict": {
			func(m *workflow.Model) {
				m.CommitMessages[0].Work = api
				m.PullRequests[0].Work, m.PullRequests[0].Verdict = api, verdict
			},
			[]trace.Link{link(verdict, request, trace.CitesVerdict, request), link(api, commit, trace.Delivers, commit), link(api, request, trace.Delivers, request)},
		},
		"depends on between work items": {
			func(m *workflow.Model) { m.WorkItems[1].DependsOn = []workflow.ConceptID{api} },
			[]trace.Link{link(api, mail, trace.DependsOn, mail)},
		},
		"depends on and blocks of decisions are one link": {
			func(m *workflow.Model) {
				m.Decisions[0].Blocks = []workflow.ConceptID{second}
				m.Decisions[1].DependsOn = []workflow.ConceptID{first}
			},
			[]trace.Link{link(first, second, trace.DependsOn, first)},
		},
		"supersedes and superseded by are one link": {
			func(m *workflow.Model) {
				m.Decisions[0].SupersededBy = second
				m.Decisions[1].Supersedes = []workflow.ConceptID{first}
			},
			[]trace.Link{link(first, second, trace.Supersedes, first)},
		},
		"revises from the source of a disposition to each touched document": {
			func(m *workflow.Model) {
				m.LogEntries[0].Dispositions = []workflow.Disposition{
					{Source: string(review), Item: "F1", Disposition: workflow.DispositionApplied, Touched: []workflow.ConceptID{plan, first}},
					{Source: string(review), Item: "F2", Disposition: workflow.DispositionApplied, Touched: []workflow.ConceptID{plan}},
				}
			},
			[]trace.Link{link(review, first, trace.Revises, revisions, "F1"), link(review, plan, trace.Revises, revisions, "F1", "F2")},
		},
		"part of": {
			func(m *workflow.Model) { m.WorkItems[0].Parent = pack },
			[]trace.Link{link(pack, api, trace.PartOf, api)},
		},
		"a repeated pair merges its details without repeats": {
			func(m *workflow.Model) {
				m.Decisions[0].Answers = []workflow.Answer{{Research: research, Question: "q1"}}
				m.Decisions[0].Meta = sourced(first, workflow.Source{Resource: "/research/sources-aaaa.md", ID: "s1"}, workflow.Source{Resource: "/research/sources-aaaa.md", ID: "s1"}, workflow.Source{Resource: "/research/sources-aaaa.md", ID: "s2"})
			},
			[]trace.Link{link(research, first, trace.Answers, first, "q1"), link(research, first, trace.Cites, first, "s1", "s2")},
		},
		"a target that names no document stays a link": {
			func(m *workflow.Model) { m.WorkItems[0].Decisions = []workflow.ConceptID{"decisions/gone-zzzz"} },
			[]trace.Link{link("decisions/gone-zzzz", api, trace.Applies, api)},
		},
		"a URL, a scope, a path outside the bundle, a file that is no document and an empty source are no links": {
			func(m *workflow.Model) {
				m.Decisions[0].Meta = sourced(first,
					workflow.Source{Resource: "https://example.com/plan.md"},
					workflow.Source{Resource: "//example.com/plan.md"},
					workflow.Source{Resource: "xonovex-platform@d9fe8af9:plans/x/plan.md"},
					workflow.Source{Resource: "/../other/plan.md"},
					workflow.Source{Resource: "/diagrams/flow.svg"},
					workflow.Source{Resource: "/decisions/missing-zzzz.md"},
					workflow.Source{},
				)
			},
			nil,
		},
		"the touched list of a run and every disposition of another skill are no links": {
			func(m *workflow.Model) {
				m.LogEntries[0].Touched = []workflow.ConceptID{plan}
				m.LogEntries = append(m.LogEntries, workflow.LogEntry{Meta: meta("log/2026-11-27-critiquing-plan-aaaa"), Skill: "critiquing-plan", Touched: []workflow.ConceptID{review},
					Dispositions: []workflow.Disposition{{Source: string(review), Item: "F1", Touched: []workflow.ConceptID{plan}}}})
			},
			nil,
		},
		"a disposition whose source is free text is no link": {
			func(m *workflow.Model) {
				m.LogEntries[0].Dispositions = []workflow.Disposition{{Source: "plan.md:4", Item: "FIXME: one", Touched: []workflow.ConceptID{plan}}}
			},
			nil,
		},
		"a relation to the document itself or to nothing is no link": {
			func(m *workflow.Model) {
				m.Decisions[0].DependsOn = []workflow.ConceptID{first}
				m.Decisions[0].Meta = sourced(first, workflow.Source{Resource: "/decisions/first-aaaa.md"})
				m.PullRequests[0].Verdict = ""
			},
			nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := base()
			c.change(&m)
			if got := trace.Links(m); !reflect.DeepEqual(got, c.want) {
				t.Errorf("links\n got %+v\nwant %+v", got, c.want)
			}
		})
	}
}

func TestLinksAreInTheOrderOfTheirEnds(t *testing.T) {
	m := base()
	m.WorkItems[0].Decisions = []workflow.ConceptID{second, first}
	m.WorkItems[1].Decisions = []workflow.ConceptID{first}
	m.WorkItems[1].WaitsOn = []workflow.ConceptID{first}
	got := trace.Links(m)
	want := []trace.Link{link(first, api, trace.Applies, api), link(first, mail, trace.Applies, mail), link(first, mail, trace.WaitsOn, mail), link(second, api, trace.Applies, api)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("links\n got %+v\nwant %+v", got, want)
	}
	if got := trace.Links(workflow.Model{}); got != nil {
		t.Errorf("links of an empty model %+v", got)
	}
}
