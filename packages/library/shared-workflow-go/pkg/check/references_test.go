package check_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// typed returns a file of the given type whose frontmatter holds the given
// lines from line 3 on.
func typed(kind string, lines string) string { return "---\ntype: " + kind + "\n" + lines + "---\n" }

func TestRelationsOfAnswers(t *testing.T) {
	research := typed("Workflow Research", "questions:\n  - id: q1\n  - id: 5\n  - text\n")
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"answers of a current research file", map[string]string{
			"decisions/d-dddd.md": decision("answers:\n  - {research: research/r-rrrr, question: q1}\n"),
			"research/r-rrrr.md":  research,
		}, nil},
		{"research that is not a research file", map[string]string{
			"decisions/d-dddd.md": decision("answers:\n  - research: work/w-wwww\n    question: q1\n"),
			"work/w-wwww.md":      work(""),
		}, []findings.Finding{relation("decisions/d-dddd.md", 4, "answers research does not resolve to a Workflow Research: work/w-wwww")}},
		{"research that is deprecated", map[string]string{
			"decisions/d-dddd.md": decision("answers:\n  - research: research/r-rrrr\n    question: q1\n"),
			"research/r-rrrr.md":  typed("Workflow Research", "status: deprecated\nquestions:\n  - id: q1\n"),
		}, []findings.Finding{relation("decisions/d-dddd.md", 4, "answers research is deprecated: research/r-rrrr")}},
		{"research that another research file corrects", map[string]string{
			"decisions/d-dddd.md": decision("answers:\n  - research: research/r-rrrr\n    question: q1\n"),
			"research/r-rrrr.md":  research,
			"research/c-cccc.md":  typed("Workflow Research", "corrects:\n  - research/r-rrrr\n"),
			"research/n-nnnn.md":  "no frontmatter\n",
			"work/w-wwww.md":      work("corrects: [research/r-rrrr]\n"),
		}, []findings.Finding{relation("decisions/d-dddd.md", 4, "answers research is corrected by research/c-cccc: research/r-rrrr")}},
		{"question that the research file lacks", map[string]string{
			"decisions/d-dddd.md": decision("answers:\n  - research: research/r-rrrr\n    question: q9\n  - research: research/r-rrrr\n    question: 5\n  - research: research/r-rrrr\n  - text\n"),
			"research/r-rrrr.md":  research,
		}, []findings.Finding{relation("decisions/d-dddd.md", 5, "answers question is not a question of research/r-rrrr: q9")}},
		{"research that the schema reports", map[string]string{
			"decisions/d-dddd.md": decision("answers:\n  - research: research/z-zzzz\n    question: q1\n  - research: research/n-nnnn\n    question: q1\n  - research: 5\n    question: q1\n  - question: q1\n"),
			"research/n-nnnn.md":  "no frontmatter\n",
		}, nil},
		{"answers that are no list", map[string]string{
			"decisions/d-dddd.md": decision("answers: research/r-rrrr\n"),
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}

func TestRelationsOfAcceptances(t *testing.T) {
	item := work("criteria:\n  - id: c1\n  - id: c2\n")
	const person = "verified: {by: human:dana, at: 2026-10-20T10:00:00Z}\n"
	accepting := func(lines string) string { return decision("state: settled\n" + person + lines) }
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"a criterion of a work item on a settled decision a person verified", map[string]string{
			"decisions/d-dddd.md": accepting("accepts:\n  - {work: work/w-wwww, criterion: c2}\n"),
			"work/w-wwww.md":      item,
		}, nil},
		{"a person among several verifications", map[string]string{
			"decisions/d-dddd.md": decision("state: settled\nverified:\n  - {by: tester/1.0.0, at: 2026-10-20T10:00:00Z}\n  - by: 5\n  - text\n  - {by: human:dana, at: 2026-10-20T10:00:00Z}\naccepts:\n  - {work: work/w-wwww, criterion: c1}\n"),
			"work/w-wwww.md":      item,
		}, nil},
		{"an empty list on an open decision", map[string]string{
			"decisions/d-dddd.md": decision("state: open\naccepts: []\n"),
		}, nil},
		{"work that is not a work item", map[string]string{
			"decisions/d-dddd.md": accepting("accepts:\n  - work: work/n-nnnn\n    criterion: c1\n"),
			"work/n-nnnn.md":      decision("state: settled\n"),
		}, []findings.Finding{
			relation("decisions/d-dddd.md", 6, "accepts work does not resolve to a Workflow Work Item: work/n-nnnn"),
			report.Error(report.Placement, "work/n-nnnn.md", 2, "a Workflow Decision belongs at decisions/"),
		}},
		{"a criterion that the work item lacks", map[string]string{
			"decisions/d-dddd.md": accepting("accepts:\n  - work: work/w-wwww\n    criterion: c3\n"),
			"work/w-wwww.md":      item,
		}, []findings.Finding{relation("decisions/d-dddd.md", 7, "accepts criterion is not a criteria id of work/w-wwww: c3")}},
		{"a decision that is not settled", map[string]string{
			"decisions/d-dddd.md": decision("state: partly-settled\n" + person + "accepts:\n  - {work: work/w-wwww, criterion: c1}\n"),
			"work/w-wwww.md":      item,
		}, []findings.Finding{relation("decisions/d-dddd.md", 5, "accepts names criteria but state is not settled")}},
		{"a decision that only an agent verified", map[string]string{
			"decisions/d-dddd.md": decision("state: settled\nverified: {by: tester/1.0.0, at: 2026-10-20T10:00:00Z}\naccepts:\n  - {work: work/w-wwww, criterion: c1}\n"),
			"work/w-wwww.md":      item,
		}, []findings.Finding{relation("decisions/d-dddd.md", 5, "accepts names criteria but no human: actor verified the decision")}},
		{"a decision that no one verified", map[string]string{
			"decisions/d-dddd.md": decision("state: settled\naccepts:\n  - {work: work/w-wwww, criterion: c1}\n"),
			"work/w-wwww.md":      item,
		}, []findings.Finding{relation("decisions/d-dddd.md", 4, "accepts names criteria but no human: actor verified the decision")}},
		{"entries that the schema reports", map[string]string{
			"decisions/d-dddd.md": accepting("accepts:\n  - {criterion: c1}\n  - {work: 7, criterion: c1}\n  - {work: work/w-wwww}\n  - {work: work/w-wwww, criterion: 7}\n  - {work: work/z-zzzz, criterion: c1}\n  - {work: work/n-nnnn, criterion: c1}\n  - text\n"),
			"work/w-wwww.md":      item,
			"work/n-nnnn.md":      "no frontmatter\n",
		}, nil},
		{"accepts that is no list", map[string]string{
			"decisions/d-dddd.md": decision("state: open\naccepts: work/w-wwww\n"),
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}

func TestRelationsOfDispositions(t *testing.T) {
	log := func(lines string) string { return typed("Workflow Log Entry", lines) }
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"items of a critique and a research file", map[string]string{
			"log/2026-01-01-revising-plan-aaaa.md": log("dispositions:\n  - {source: critiques/c-cccc, item: f1}\n  - {source: research/r-rrrr, item: p1}\n"),
			"critiques/c-cccc.md":                  typed("Workflow Critique", "findings:\n  - id: f1\n  - id: 5\n"),
			"research/r-rrrr.md":                   typed("Workflow Research", "page_corrections:\n  - id: p1\n"),
		}, nil},
		{"item that the source lacks", map[string]string{
			"log/2026-01-01-revising-plan-aaaa.md": log("dispositions:\n  - source: critiques/c-cccc\n    item: f9\n  - source: research/r-rrrr\n    item: p9\n  - source: research/r-rrrr\n    item: p10x\n  - source: work/w-wwww\n    item: f9\n"),
			"critiques/c-cccc.md":                  typed("Workflow Critique", "findings:\n  - id: f1\n"),
			"research/r-rrrr.md":                   typed("Workflow Research", ""),
			"work/w-wwww.md":                       work(""),
		}, []findings.Finding{
			relation("log/2026-01-01-revising-plan-aaaa.md", 5, "dispositions item is not a finding of critiques/c-cccc: f9"),
			relation("log/2026-01-01-revising-plan-aaaa.md", 7, "dispositions item is not a page correction of research/r-rrrr: p9"),
		}},
		{"source and item that the schema reports", map[string]string{
			"log/2026-01-01-revising-plan-aaaa.md": log("dispositions:\n  - {source: a person, item: f9}\n  - {source: critiques/z-zzzz, item: f9}\n  - {source: critiques/n-nnnn, item: f9}\n  - {source: critiques/c-cccc, item: 5}\n  - {source: 5, item: f9}\n  - text\n"),
			"critiques/c-cccc.md":                  typed("Workflow Critique", ""),
			"critiques/n-nnnn.md":                  "no frontmatter\n",
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}

func TestRelationsOfCloseOutAndNotes(t *testing.T) {
	closeOut := func(lines string) string { return typed("Workflow Close-out Record", lines) }
	notes := func(lines string) string { return typed("Workflow Implementation Notes", lines) }
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"close-out of the success criteria of its plan", map[string]string{
			"close-out.md": closeOut("plan: plan\ncriteria:\n  - {success_criterion: s1}\n"),
			"plan.md":      typed("Workflow Plan", "success_criteria:\n  - id: s1\n"),
		}, nil},
		{"close-out criterion that the plan lacks", map[string]string{
			"close-out.md": closeOut("plan: plan\ncriteria:\n  - id: c1\n    success_criterion: s9\n  - success_criterion: 5\n  - id: c2\n  - text\n"),
			"plan.md":      typed("Workflow Plan", "success_criteria:\n  - id: s1\n"),
		}, []findings.Finding{relation("close-out.md", 6, "criteria success_criterion is not a success_criteria id of plan: s9")}},
		{"close-out of a plan that does not exist", map[string]string{
			"close-out.md": closeOut("plan: plan\ncriteria:\n  - success_criterion: s9\n"),
		}, nil},
		{"close-out of a plan without frontmatter", map[string]string{
			"close-out.md": closeOut("plan: plan\ncriteria:\n  - success_criterion: s9\n"),
			"plan.md":      "no frontmatter\n",
		}, nil},
		{"close-out that names no plan", map[string]string{
			"close-out.md": closeOut("plan: 5\ncriteria:\n  - success_criterion: s9\n"),
		}, nil},
		{"self-check of the criteria of its work item", map[string]string{
			"implementation/w-wwww/notes.md": notes("work: work/w-wwww\nself_check:\n  - {criterion: c1, result: met}\n"),
			"work/w-wwww.md":                 work("criteria:\n  - id: c1\n"),
		}, nil},
		{"self-check criterion that the work item lacks", map[string]string{
			"implementation/w-wwww/notes.md": notes("work: work/w-wwww\nself_check:\n  - criterion: c9\n    result: met\n"),
			"work/w-wwww.md":                 work("criteria:\n  - id: c1\n"),
		}, []findings.Finding{relation("implementation/w-wwww/notes.md", 5, "self_check criterion is not a criteria id of work/w-wwww: c9")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}
