package report_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

func TestErrorAndWarning(t *testing.T) {
	e := report.Error(report.OKF, "a.md", 3, "bad")
	want := findings.Finding{Check: "workflow-bundle", Level: findings.Fail, Code: "okf", Path: "a.md", Line: 3, Message: "bad"}
	if e != want {
		t.Errorf("Error = %+v, want %+v", e, want)
	}
	w := report.Warning(report.Placement, "b.md", 0, "odd")
	want = findings.Finding{Check: report.Check, Level: findings.Warn, Code: "placement", Path: "b.md", Line: 0, Message: "odd"}
	if w != want {
		t.Errorf("Warning = %+v, want %+v", w, want)
	}
}

func TestSort(t *testing.T) {
	f := func(path string, line int, level findings.Level, message string) findings.Finding {
		return findings.Finding{Check: report.Check, Level: level, Code: report.Schema, Path: path, Line: line, Message: message}
	}
	tests := []struct {
		name     string
		in, want []findings.Finding
	}{
		{"empty", nil, []findings.Finding{}},
		{
			"by path in UTF-16 order",
			[]findings.Finding{f("\uffff", 1, findings.Fail, "m"), f("\U00010000", 1, findings.Fail, "m"), f("a", 1, findings.Fail, "m")},
			[]findings.Finding{f("a", 1, findings.Fail, "m"), f("\U00010000", 1, findings.Fail, "m"), f("\uffff", 1, findings.Fail, "m")},
		},
		{
			"by line",
			[]findings.Finding{f("a", 10, findings.Fail, "m"), f("a", 2, findings.Fail, "m")},
			[]findings.Finding{f("a", 2, findings.Fail, "m"), f("a", 10, findings.Fail, "m")},
		},
		{
			"by level text",
			[]findings.Finding{f("a", 1, findings.Warn, "m"), f("a", 1, findings.Fail, "m")},
			[]findings.Finding{f("a", 1, findings.Fail, "m"), f("a", 1, findings.Warn, "m")},
		},
		{
			"by message",
			[]findings.Finding{f("a", 1, findings.Fail, "b"), f("a", 1, findings.Fail, "a")},
			[]findings.Finding{f("a", 1, findings.Fail, "a"), f("a", 1, findings.Fail, "b")},
		},
		{
			"repeats removed",
			[]findings.Finding{f("a", 1, findings.Fail, "m"), f("a", 1, findings.Fail, "m")},
			[]findings.Finding{f("a", 1, findings.Fail, "m")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := report.Sort(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Sort = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSortReturnsANewSlice(t *testing.T) {
	in := []findings.Finding{report.Error("x", "b", 1, "m"), report.Error("x", "a", 1, "m")}
	report.Sort(in)
	if in[0].Path != "b" {
		t.Error("Sort changed its input")
	}
}

func TestFails(t *testing.T) {
	if report.Fails(nil) {
		t.Error("Fails(nil) = true")
	}
	if report.Fails([]findings.Finding{report.Warning("x", "a", 1, "m")}) {
		t.Error("a warning must not fail")
	}
	if !report.Fails([]findings.Finding{report.Warning("x", "a", 1, "m"), report.Error("x", "a", 1, "m")}) {
		t.Error("an error must fail")
	}
}
