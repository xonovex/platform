package check_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

func relation(path string, line int, message string) findings.Finding {
	return report.Error(report.Relation, path, line, message)
}

// decision returns a decision file whose frontmatter holds the given lines
// from line 3 on.
func decision(lines string) string { return "---\ntype: Workflow Decision\n" + lines + "---\n" }

// work returns a work item file whose frontmatter holds the given lines from
// line 3 on.
func work(lines string) string { return "---\ntype: Workflow Work Item\n" + lines + "---\n" }

func TestRelationsOfDecisions(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"deprecated without a replacement", map[string]string{
			"decisions/a-aaaa.md": decision("status: deprecated\n"),
		}, []findings.Finding{relation("decisions/a-aaaa.md", 3, "a deprecated decision names its replacement in superseded_by")}},
		{"replacement of a decision that is not deprecated", map[string]string{
			"decisions/a-aaaa.md": decision("status: accepted\nsuperseded_by: decisions/b-bbbb\n"),
			"decisions/b-bbbb.md": decision("supersedes: [decisions/a-aaaa]\n"),
		}, []findings.Finding{
			relation("decisions/a-aaaa.md", 4, "superseded_by is set but status is not deprecated"),
			relation("decisions/b-bbbb.md", 3, "supersedes decisions/a-aaaa, which is not deprecated"),
		}},
		{"replacement that is not a decision", map[string]string{
			"decisions/a-aaaa.md": decision("status: deprecated\nsuperseded_by: work/w-wwww\n"),
			"work/w-wwww.md":      work(""),
		}, []findings.Finding{relation("decisions/a-aaaa.md", 4, "superseded_by does not resolve to a decision: work/w-wwww")}},
		{"replacement that does not list the decision", map[string]string{
			"decisions/a-aaaa.md": decision("status: deprecated\nsuperseded_by: decisions/b-bbbb\n"),
			"decisions/b-bbbb.md": decision("supersedes: decisions/a-aaaa\n"),
		}, []findings.Finding{relation("decisions/a-aaaa.md", 4, "decisions/b-bbbb does not list this decision in supersedes")}},
		{"replacement that does not resolve", map[string]string{
			"decisions/a-aaaa.md": decision("status: deprecated\nsuperseded_by: decisions/z-zzzz\n"),
			"decisions/b-bbbb.md": decision("status: deprecated\nsuperseded_by: decisions/n-nnnn\n"),
			"decisions/n-nnnn.md": "# no frontmatter\n",
		}, nil},
		{"recorded on both sides", map[string]string{
			"decisions/a-aaaa.md": decision("status: deprecated\nsuperseded_by: decisions/b-bbbb\n"),
			"decisions/b-bbbb.md": decision("supersedes:\n  - 5\n  - decisions/a-aaaa\n"),
		}, nil},
		{"supersedes the wrong files", map[string]string{
			"decisions/a-aaaa.md": decision("status: deprecated\nsuperseded_by: decisions/c-cccc\n"),
			"decisions/b-bbbb.md": decision("supersedes:\n  - work/w-wwww\n  - decisions/a-aaaa\n  - decisions/z-zzzz\n  - decisions/b-bbbb\n"),
			"decisions/c-cccc.md": decision("supersedes: [decisions/a-aaaa]\n"),
			"work/w-wwww.md":      work(""),
		}, []findings.Finding{
			relation("decisions/b-bbbb.md", 7, "supersedes refers to this file itself"),
			relation("decisions/b-bbbb.md", 4, "supersedes does not resolve to a decision: work/w-wwww"),
			relation("decisions/b-bbbb.md", 5, "supersedes decisions/a-aaaa, whose superseded_by is not this decision"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}

func TestRelationsOfWorkItems(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"waiting without waits_on", map[string]string{
			"work/a-aaaa.md": work("readiness: waiting\n"),
			"work/b-bbbb.md": work("readiness: waiting\nwaits_on: []\n"),
			"work/c-cccc.md": work("readiness: waiting\nwaits_on: [decisions/d-dddd]\n"),
		}, []findings.Finding{
			relation("work/a-aaaa.md", 3, "readiness is waiting but waits_on names no decision"),
			relation("work/b-bbbb.md", 3, "readiness is waiting but waits_on names no decision"),
		}},
		{"ready with waits_on", map[string]string{
			"work/a-aaaa.md": work("readiness: ready\nwaits_on:\n  - decisions/d-dddd\n"),
			"work/b-bbbb.md": work("readiness: ready\n"),
		}, []findings.Finding{report.Warning(report.Relation, "work/a-aaaa.md", 4, "readiness is ready but waits_on still names decisions")}},
		{"parent", map[string]string{
			"work/a-aaaa.md": work("parent: work/p-pppp\n"),
			"work/b-bbbb.md": work("parent: work/s-ssss\n"),
			"work/c-cccc.md": work("parent: decisions/d-dddd\n"),
			"work/e-eeee.md": work("parent: [work/z-zzzz, work/p-pppp, work/n-nnnn]\n"),
			"work/n-nnnn.md": "no frontmatter\n",
			"work/p-pppp.md": work("kind: work-package\n"),
			"work/s-ssss.md": work("kind: story\n"),
			"decisions/d-dddd.md": "---\ntype: Workflow Decision\n" +
				"kind: work-package\n---\n",
		}, []findings.Finding{
			relation("work/b-bbbb.md", 3, "parent is not a work package: work/s-ssss"),
			relation("work/c-cccc.md", 3, "parent is not a work package: decisions/d-dddd"),
		}},
		{"self references", map[string]string{
			"work/a-aaaa.md": work("depends_on: [work/a-aaaa, 5]\nblocks: work/a-aaaa\nparent: work/a-aaaa\ndecision: work/a-aaaa\ntouched:\n  - work/b-bbbb\n  - work/a-aaaa\n"),
		}, []findings.Finding{
			relation("work/a-aaaa.md", 3, "depends_on refers to this file itself"),
			relation("work/a-aaaa.md", 4, "blocks refers to this file itself"),
			relation("work/a-aaaa.md", 5, "parent refers to this file itself"),
			relation("work/a-aaaa.md", 6, "decision refers to this file itself"),
			relation("work/a-aaaa.md", 9, "touched refers to this file itself"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}

func TestRelationsOfOtherFiles(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []findings.Finding
	}{
		{"decision of another type", map[string]string{
			"deliveries/w-wwww/comments/abcd.md": "---\ntype: Workflow Inline Comment\ndecision: work/w-wwww\n---\n",
			"deliveries/w-wwww/comments/efgh.md": "---\ntype: Workflow Inline Comment\ndecision: [decisions/d-dddd, decisions/z-zzzz]\n---\n",
			"decisions/d-dddd.md":                decision(""),
			"work/w-wwww.md":                     work(""),
		}, []findings.Finding{relation("deliveries/w-wwww/comments/abcd.md", 3, "decision does not resolve to a Workflow Decision: work/w-wwww")}},
		{"files outside the Workflow family", map[string]string{
			"notes/a.md": "---\ntype: Note\ndepends_on: notes/a\nstatus: deprecated\n---\n",
			"notes/b.md": "no frontmatter\n",
		}, nil},
		{"repeated entry ids", map[string]string{
			"work/a-aaaa.md": "---\ntype: Workflow Work Item\nsources:\n  - id: s1\n  - id: s1\n  - text\n  - id: 5\ncriteria:\n  - id: c1\n  - {id: c2}\n  - id: c1\n  - id: c1\n---\n[^s1]\n\n[^s1]: source\n",
		}, []findings.Finding{
			relation("work/a-aaaa.md", 5, "id s1 is already used by sources[0]"),
			relation("work/a-aaaa.md", 11, "id c1 is already used by criteria[0]"),
			relation("work/a-aaaa.md", 12, "id c1 is already used by criteria[0]"),
		}},
		{"repeated ids of success criteria, findings and page corrections", map[string]string{
			"plan.md":             "---\ntype: Workflow Plan\nsuccess_criteria:\n  - id: s1\n  - id: s1\n---\n",
			"critiques/a-aaaa.md": "---\ntype: Workflow Critique\nfindings:\n  - id: f1\n  - id: f2\n  - id: f1\n---\n",
			"research/r-rrrr.md":  "---\ntype: Workflow Research\npage_corrections:\n  - id: p1\n  - id: p1\n---\n",
		}, []findings.Finding{
			relation("critiques/a-aaaa.md", 6, "id f1 is already used by findings[0]"),
			relation("plan.md", 5, "id s1 is already used by success_criteria[0]"),
			relation("research/r-rrrr.md", 5, "id p1 is already used by page_corrections[0]"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Relations(load(tt.files)), tt.want)
		})
	}
}

func TestRelationsFindDependencyCycles(t *testing.T) {
	files := map[string]string{
		"work/a-aaaa.md":      work("depends_on: [work/b-bbbb]\n"),
		"work/b-bbbb.md":      work("depends_on: [work/c-cccc, work/a-aaaa]\n"),
		"work/c-cccc.md":      work("depends_on: [work/b-bbbb]\n"),
		"work/d-dddd.md":      work("depends_on:\n  - work/d-dddd\n  - work/a-aaaa\n  - decisions/x-xxxx\n  - work/n-nnnn\n  - 5\n"),
		"work/e-eeee.md":      work("title: e\ndepends_on: work/f-ffff\n"),
		"work/f-ffff.md":      work("depends_on: [work/e-eeee]\n"),
		"work/n-nnnn.md":      "no frontmatter\n",
		"decisions/x-xxxx.md": decision("depends_on: [work/a-aaaa]\n"),
	}
	want := []findings.Finding{
		relation("work/d-dddd.md", 4, "depends_on refers to this file itself"),
		relation("work/a-aaaa.md", 3, "depends_on forms a cycle: work/a-aaaa, work/b-bbbb, work/c-cccc"),
		relation("work/e-eeee.md", 4, "depends_on forms a cycle: work/e-eeee, work/f-ffff"),
	}
	compare(t, check.Relations(load(files)), want)
}
