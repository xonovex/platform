package check_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

func footnote(line int, message string) findings.Finding {
	return report.Error(report.Footnote, "research/r-abcd.md", line, message)
}

const sources = "---\ntype: Workflow Research\nsources:\n  - id: s1\n  - id: s2\n  - text\n  - id: 5\n---\n"

func TestFootnotes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []findings.Finding
	}{
		{"every source cited and defined", "A.[^s1] B.[^s2] C.[^s1]\n\n[^s1]: one\n[^s2]: two\n", nil},
		{"source never cited", "A.[^s1]\n[^s1]: one\n", []findings.Finding{
			report.Warning(report.Footnote, "research/r-abcd.md", 5, "source s2 is never cited in the body"),
		}},
		{"label without a source or a definition", "A.[^s1][^s2] B.[^x]\nC.[^x]\n[^s1]: one\n[^s2]: two\n", []findings.Finding{
			footnote(9, "footnote [^x] matches no sources id"),
			footnote(9, "footnote [^x] has no definition"),
		}},
		{"definition without a source", "A.[^s1][^s2]\n[^s1]: one\n[^s2]: two\n   [^y]: defined but not cited\n", []findings.Finding{
			footnote(12, "footnote [^y] matches no sources id"),
		}},
		{"references after the colon of a definition", "A.[^s1]\n[^s1]: see [^s2] and [^z]\n[^s2]: two\n", []findings.Finding{
			footnote(10, "footnote [^z] matches no sources id"),
			footnote(10, "footnote [^z] has no definition"),
		}},
		{"four spaces make no definition", "A.[^s1][^s2]\n    [^w]: not a definition\n[^s1]: one\n[^s2]: two\n", []findings.Finding{
			footnote(10, "footnote [^w] matches no sources id"),
			footnote(10, "footnote [^w] has no definition"),
		}},
		{"code is not prose", "A.[^s1][^s2] `[^c1]` ``a [^c2]`` \u00e4`[^c3]`\n```\n[^f1]\n~~~\n[^f2]\n````\n[^s1]: one\n[^s2]: two\n~~~~\n[^f3]\n~~~\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"research/r-abcd.md": sources + tt.body}
			compare(t, check.Relations(load(files)), tt.want)
		})
	}
}

func TestFootnotesWithoutSources(t *testing.T) {
	files := map[string]string{"plan.md": "---\ntype: Workflow Plan\nsources: none\n---\nA.[^a]\n"}
	want := []findings.Finding{
		report.Error(report.Footnote, "plan.md", 5, "footnote [^a] matches no sources id"),
		report.Error(report.Footnote, "plan.md", 5, "footnote [^a] has no definition"),
	}
	compare(t, check.Relations(load(files)), want)
}
