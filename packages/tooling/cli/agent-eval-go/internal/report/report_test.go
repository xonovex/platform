package report_test

import (
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	contractreport "github.com/xonovex/platform/packages/library/shared-contract-go/pkg/report"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/protocol"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/report"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/run"
)

func rep(status model.Status, pass bool) run.Report {
	s := 0.5
	return run.Report{
		Results: model.Results{
			Protocol: model.Trigger, RunID: "trigger-x-1", Profile: "p", Status: status, Stop: model.StopBudget,
			Cases: []model.CaseResult{{ID: "q", Outcome: model.Passed, Score: &s, Trials: &model.Trials{Passed: 1, Total: 2}}, {ID: "c", Condition: model.Absent, Outcome: model.Failed}},
			Usage: &model.Usage{InputTokens: 1, OutputTokens: 2, CostUSD: 0.5},
		},
		Verdict: protocol.Verdict{Pass: pass, Lines: []string{"line one"}}, Planned: 4, Pending: 2, ModelRuns: 6,
	}
}

// undecided is a complete run that measures without a verdict.
func undecided() run.Report {
	r := rep(model.Complete, false)
	r.Verdict.Undecided = true
	return r
}

func TestExitCodes(t *testing.T) {
	for name, tc := range map[string]struct {
		r    run.Report
		want int
	}{
		"pass":       {rep(model.Complete, true), findings.ExitClean},
		"fail":       {rep(model.Complete, false), findings.ExitFindings},
		"invalid":    {rep(model.Invalid, false), findings.ExitUsage},
		"incomplete": {rep(model.Incomplete, false), findings.ExitIncomplete},
		"dry":        {run.Report{Dry: true}, findings.ExitClean},
		"undecided":  {undecided(), findings.ExitClean},
	} {
		if got := report.ExitCode(tc.r); got != tc.want {
			t.Errorf("%s: %d", name, got)
		}
	}
}

func text(t *testing.T, r run.Report) string {
	out, err := report.Render(r, contractreport.Text)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestTextForEachStatus(t *testing.T) {
	pass := text(t, rep(model.Complete, true))
	for _, want := range []string{"trigger trigger-x-1 (p): PASS", "passed   q score 0.50, 1/2 trials passed", "failed   c@absent", "line one", "usage: 1 input tokens, 2 output tokens, $0.5000"} {
		if !strings.Contains(pass, want) {
			t.Errorf("missing %q in\n%s", want, pass)
		}
	}
	if !strings.Contains(text(t, rep(model.Complete, false)), "FAIL") {
		t.Fatal("fail")
	}
	if got := text(t, undecided()); !strings.Contains(got, ": MEASURED") || strings.Contains(got, "PASS") || strings.Contains(got, "FAIL") {
		t.Fatal(got)
	}
	if !strings.Contains(text(t, rep(model.Incomplete, false)), "budget limit reached with 2 units left; run again with --resume") {
		t.Fatal("incomplete")
	}
	interrupted := rep(model.Incomplete, false)
	interrupted.Results.Stop = model.StopInterrupted
	if got := text(t, interrupted); !strings.Contains(got, "interrupted with 2 units left; run again with --resume") {
		t.Fatal(got)
	}
	if !strings.Contains(text(t, rep(model.Invalid, false)), "no pass and no fail") {
		t.Fatal("invalid")
	}
	if dry := text(t, run.Report{Dry: true, Planned: 3, Pending: 3, ModelRuns: 9}); !strings.Contains(dry, "dry run: 3 units planned, 3 pending, up to 9 model runs") {
		t.Fatal(dry)
	}
}

func TestJSON(t *testing.T) {
	out, err := report.Render(rep(model.Complete, true), contractreport.JSON)
	if err != nil || !strings.Contains(string(out), `"pass": true`) || !strings.Contains(string(out), `"modelRuns": 6`) {
		t.Fatalf("%v %s", err, out)
	}
	if measured, _ := report.Render(undecided(), contractreport.JSON); strings.Contains(string(measured), `"pass"`) {
		t.Fatalf("an undecided run has no pass member: %s", measured)
	}
	partial, _ := report.Render(rep(model.Incomplete, false), contractreport.JSON)
	if strings.Contains(string(partial), `"pass"`) {
		t.Fatal("an incomplete run has no pass member")
	}
	dry, _ := report.Render(run.Report{Dry: true}, contractreport.JSON)
	if strings.Contains(string(dry), `"pass"`) || !strings.Contains(string(dry), `"dry": true`) {
		t.Fatalf("%s", dry)
	}
}

func TestFormatsAreTextAndJSON(t *testing.T) {
	if got := contractreport.Names(report.Formats()...); got != "text or json" {
		t.Fatalf("Formats = %q", got)
	}
}
