package baseline_test

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/baseline"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/document"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

const digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"

func count(v int) *int { return &v }

func trials(passed, total int) *model.Trials { return &model.Trials{Passed: passed, Total: total} }

func results(cases ...model.CaseResult) model.Results {
	return model.Results{RunID: "run", Protocol: model.Output, Profile: "p", InputsDigest: digest, Status: model.Complete, Cases: cases}
}

func collect(t *testing.T, rs ...model.Results) baseline.Run {
	t.Helper()
	run, err := baseline.Collect(rs...)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestCollectPoolsTheArmUnderTestOfSeveralRuns(t *testing.T) {
	first := results(
		model.CaseResult{ID: "a", Condition: model.Present, Runs: 3, Trials: trials(5, 6), LoadedRuns: count(3)},
		model.CaseResult{ID: "a", Condition: model.Absent, Runs: 3, Trials: trials(1, 6)},
		model.CaseResult{ID: "b", Condition: model.Present, Runs: 3, Trials: trials(3, 3), LoadedRuns: count(2)},
	)
	second := results(
		model.CaseResult{ID: "a", Condition: model.Present, Runs: 3, Trials: trials(6, 6), LoadedRuns: count(2)},
		model.CaseResult{ID: "b", Condition: model.Present, Runs: 3, Trials: trials(2, 3)},
	)
	second.RunID = "second"
	run := collect(t, first, second)
	if run.Protocol != model.Output || run.Profile != "p" || run.InputsDigest != digest || len(run.Samples) != 2 {
		t.Fatalf("the arm without the skill is left out: %+v", run)
	}
	a, b := run.Samples[0], run.Samples[1]
	if a.Key() != "a@present" || a.Runs != 6 || a.Trials != (model.Trials{Passed: 11, Total: 12}) || *a.LoadedRuns != 5 {
		t.Fatalf("%+v", a)
	}
	if b.Runs != 6 || b.Trials != (model.Trials{Passed: 5, Total: 6}) || b.LoadedRuns != nil {
		t.Fatalf("a run that does not record loading leaves it unknown: %+v", b)
	}
}

func TestCollectRejectsWhatCannotPool(t *testing.T) {
	incomplete := results()
	incomplete.Status = model.Incomplete
	other := results()
	other.InputsDigest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	for name, tc := range map[string]struct {
		rs   []model.Results
		want string
	}{
		"none":         {nil, "no results"},
		"incomplete":   {[]model.Results{incomplete}, "only a complete run"},
		"other inputs": {[]model.Results{results(), other}, "only runs of the same inputs pool"},
		"no trials":    {[]model.Results{results(model.CaseResult{ID: "a", Outcome: model.Passed})}, "has no trial counts"},
	} {
		if _, err := baseline.Collect(tc.rs...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRecordKeepsTheTrialsOfEachCase(t *testing.T) {
	run := collect(t, results(
		model.CaseResult{ID: "a", Condition: model.Present, Runs: 6, Trials: trials(10, 12), LoadedRuns: count(6)},
		model.CaseResult{ID: "a", Condition: model.Absent, Runs: 6, Trials: trials(2, 12)},
	))
	b, err := baseline.Record(run, 0.1, "2026-11-20T10:00:00Z")
	if err != nil || b.Version != model.Version || b.Tolerance != 0.1 || b.Protocol != model.Output || len(b.Cases) != 1 {
		t.Fatalf("%v %+v", err, b)
	}
	c := b.Cases[0]
	if c.ID != "a" || c.Condition != model.Present || c.Runs != 6 || c.Trials != (model.Trials{Passed: 10, Total: 12}) || *c.LoadedRuns != 6 {
		t.Fatalf("%+v", c)
	}
	if _, err := baseline.Record(run, 1.5, "t"); err == nil {
		t.Fatal("a tolerance above one is an error")
	}
	if _, err := baseline.Record(collect(t, results(model.CaseResult{ID: "a", Condition: model.Absent, Trials: trials(1, 1)})), 0.1, "t"); err == nil {
		t.Fatal("a run without the arm under test records nothing")
	}
}

func TestWilsonAndTheNewcombeBoundFollowTheFormula(t *testing.T) {
	// At z = 1.6448536, Wilson(k of n) is (p + z²/2n ± z·sqrt(p(1-p)/n + z²/4n²)) / (1 + z²/n):
	// 180 of 200 gives (0.8595933745, 0.9297288973) and 171 of 200 gives (0.8093085516, 0.8912149646).
	lo, hi := baseline.Wilson(model.Trials{Passed: 180, Total: 200}, baseline.Z)
	if !near(lo, 0.8595933745072024) || !near(hi, 0.929728897314223) {
		t.Fatalf("%v %v", lo, hi)
	}
	// Newcombe: (0.855 - 0.9) - sqrt((0.855 - 0.8093085516)² + (0.9297288973 - 0.9)²) = -0.0995116115.
	if got := baseline.LowerBound(model.Trials{Passed: 171, Total: 200}, model.Trials{Passed: 180, Total: 200}, baseline.Z); !near(got, -0.09951161154203009) {
		t.Fatalf("%v", got)
	}
	// All passed: the upper bound is one and the lower bound n / (n + z²) = 6 / 8.7055 = 0.6892160257.
	if lo, hi := baseline.Wilson(model.Trials{Passed: 6, Total: 6}, baseline.Z); !near(lo, 0.6892160257134732) || hi != 1 {
		t.Fatalf("%v %v", lo, hi)
	}
	if baseline.Rate(model.Trials{}) != 0 {
		t.Fatal("no trial has rate zero")
	}
}

// base is a baseline of 180 of 200 trials over two cases of the arm with the
// skill, and a case of the arm without it that the comparison ignores.
func base() model.Baseline {
	return model.Baseline{Protocol: model.Output, Tolerance: 0.1, Cases: []model.BaselineCase{
		{ID: "a", Condition: model.Present, Runs: 6, Trials: model.Trials{Passed: 90, Total: 100}, LoadedRuns: count(6)},
		{ID: "a", Condition: model.Absent, Runs: 6, Trials: model.Trials{Passed: 50, Total: 100}},
		{ID: "b", Condition: model.Present, Runs: 6, Trials: model.Trials{Passed: 90, Total: 100}, LoadedRuns: count(6)},
	}}
}

// current is a run whose two cases with the skill passed a and b of 100 trials
// each, and whose case without the skill passed control of 100.
func current(a, b, control int) model.Results {
	return results(
		model.CaseResult{ID: "a", Condition: model.Present, Runs: 6, Trials: trials(a, 100), LoadedRuns: count(6)},
		model.CaseResult{ID: "a", Condition: model.Absent, Runs: 6, Trials: trials(control, 100)},
		model.CaseResult{ID: "b", Condition: model.Present, Runs: 6, Trials: trials(b, 100), LoadedRuns: count(5)},
	)
}

func compare(t *testing.T, b model.Baseline, r model.Results) baseline.Comparison {
	t.Helper()
	cmp, err := baseline.Compare(b, collect(t, r))
	if err != nil {
		t.Fatal(err)
	}
	return cmp
}

func TestADropJustInsideTheTolerancePasses(t *testing.T) {
	// 171 of 200 against 180 of 200: the lower bound is -0.0995116115 > -0.1.
	cmp := compare(t, base(), current(86, 85, 50))
	if cmp.Regressed() || cmp.Current.Trials != (model.Trials{Passed: 171, Total: 200}) || cmp.Baseline.Trials != (model.Trials{Passed: 180, Total: 200}) ||
		!near(cmp.Difference, -0.045) || !near(cmp.Lower, -0.09951161154203009) {
		t.Fatalf("%+v", cmp)
	}
	if cmp.Baseline.LoadedRuns != 12 || cmp.Baseline.LoadedOf != 12 || cmp.Current.LoadedRuns != 11 || cmp.Current.LoadedOf != 12 {
		t.Fatalf("the loaded fraction covers the shared cases: %+v", cmp)
	}
}

func TestADropJustBeyondTheToleranceFails(t *testing.T) {
	// 170 of 200 against 180 of 200: Wilson(170 of 200) has the lower end
	// 0.8038124019, so the bound is (0.85 - 0.9) - sqrt((0.85 - 0.8038124019)² +
	// (0.9297288973 - 0.9)²) = -0.1049281490 <= -0.1.
	cmp := compare(t, base(), current(85, 85, 50))
	if !cmp.Regressed() || !near(cmp.Lower, -0.10492814901831728) || len(cmp.Missing) != 0 {
		t.Fatalf("%+v", cmp)
	}
}

func TestIdenticalCountsPass(t *testing.T) {
	// 180 of 200 on both sides: the bound is
	// 0 - sqrt((0.9 - 0.8595933745)² + (0.9297288973 - 0.9)²) = -0.0501647557.
	cmp := compare(t, base(), current(90, 90, 50))
	if cmp.Regressed() || cmp.Difference != 0 || !near(cmp.Lower, -0.0501647557477839) {
		t.Fatalf("%+v", cmp)
	}
}

func TestTheArmWithoutTheSkillChangesNothing(t *testing.T) {
	with := compare(t, base(), current(86, 85, 50))
	if without := compare(t, base(), current(86, 85, 0)); !reflect.DeepEqual(with, without) {
		t.Fatalf("a drop without the skill moved the comparison:\n%+v\n%+v", with, without)
	}
	full := current(86, 85, 50)
	r := results(full.Cases[0], full.Cases[2])
	if dropped := compare(t, base(), r); !reflect.DeepEqual(with, dropped) {
		t.Fatalf("a run of the arm with the skill only compares the same:\n%+v\n%+v", with, dropped)
	}
}

func TestAMissingCaseFails(t *testing.T) {
	b := base()
	b.Cases = append(b.Cases, model.BaselineCase{ID: "c", Condition: model.Present, Runs: 6, Trials: model.Trials{Passed: 1, Total: 100}})
	cmp := compare(t, b, current(90, 90, 50))
	if !cmp.Regressed() || !reflect.DeepEqual(cmp.Missing, []string{"c@present"}) || cmp.Baseline.Trials != (model.Trials{Passed: 180, Total: 200}) {
		t.Fatalf("a missing case fails and is not pooled: %+v", cmp)
	}
}

func TestAnAddedCaseIsReportedAndNotPooled(t *testing.T) {
	r := current(90, 90, 50)
	r.Cases = append(r.Cases, model.CaseResult{ID: "d", Condition: model.Present, Runs: 6, Trials: trials(0, 100)})
	cmp := compare(t, base(), r)
	if cmp.Regressed() || !reflect.DeepEqual(cmp.Added, []string{"d@present"}) || cmp.Current.Trials != (model.Trials{Passed: 180, Total: 200}) {
		t.Fatalf("%+v", cmp)
	}
}

func TestNoSharedTrialFails(t *testing.T) {
	b := model.Baseline{Protocol: model.Output, Tolerance: 0.1, Cases: []model.BaselineCase{{ID: "a", Condition: model.Absent, Runs: 1, Trials: model.Trials{Passed: 1, Total: 1}}}}
	cmp := compare(t, b, current(90, 90, 50))
	if cmp.Comparable() || !cmp.Regressed() || len(cmp.Added) != 2 {
		t.Fatalf("%+v", cmp)
	}
	if lines := strings.Join(cmp.Lines(), "\n"); !strings.Contains(lines, "share no trial") || strings.Contains(lines, "lower bound") {
		t.Fatal(lines)
	}
}

func TestCompareNeedsTheSameProtocol(t *testing.T) {
	b := base()
	b.Protocol = model.Trigger
	if _, err := baseline.Compare(b, collect(t, current(90, 90, 50))); err == nil || !strings.Contains(err.Error(), "trigger baseline") {
		t.Fatalf("%v", err)
	}
}

func TestLinesExplainTheComparison(t *testing.T) {
	r := current(86, 85, 50)
	r.Cases = append(r.Cases, model.CaseResult{ID: "d", Condition: model.Present, Runs: 6, Trials: trials(1, 1)})
	pass := strings.Join(compare(t, base(), r).Lines(), "\n")
	for _, want := range []string{
		"pooled trials of 2 shared cases:",
		"  baseline: 180/200 passed (0.9000), skill loaded in 12/12 runs",
		"  current:  171/200 passed (0.8550), skill loaded in 11/12 runs",
		"difference: -0.0450, one-sided 95% lower bound: -0.0995, tolerance: 0.1000",
		"changed   a@present: 90/100 -> 86/100",
		"changed   b@present: 90/100 -> 85/100",
		"new       d@present (not pooled)",
		"no regression against the baseline: the lower bound -0.0995 is above -0.1000",
	} {
		if !strings.Contains(pass, want) {
			t.Errorf("missing %q in\n%s", want, pass)
		}
	}
	fail := strings.Join(compare(t, base(), current(85, 85, 50)).Lines(), "\n")
	if !strings.Contains(fail, "regression: the lower bound -0.1049 is at or below -0.1000") || !strings.Contains(fail, "more runs of each case narrow the bound") {
		t.Error(fail)
	}
	if far := strings.Join(compare(t, base(), current(50, 50, 50)).Lines(), "\n"); strings.Contains(far, "narrow the bound") {
		t.Errorf("a difference beyond the tolerance needs no more runs:\n%s", far)
	}
	b := base()
	b.Cases = append(b.Cases, model.BaselineCase{ID: "c", Runs: 1, Trials: model.Trials{Passed: 1, Total: 1}})
	b.Cases[0].LoadedRuns, b.Cases[2].LoadedRuns = nil, nil
	missing := strings.Join(compare(t, b, current(90, 90, 50)).Lines(), "\n")
	if !strings.Contains(missing, "missing   c") || !strings.Contains(missing, "regression: the run lacks 1 of the baseline cases") ||
		!strings.Contains(missing, "skill loading not recorded") || strings.Contains(missing, "changed") {
		t.Error(missing)
	}
}

func TestStoreRoundTripAndABaselineWithoutTrials(t *testing.T) {
	v, err := wiring.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	fsys := memfs.New(nil)
	s := baseline.Store{FS: fsys, Reader: document.Reader{FS: fsys, Validator: v}}
	if _, found, err := s.Load("/b.json"); found || err != nil {
		t.Fatalf("%v %v", found, err)
	}
	r := results(model.CaseResult{ID: "q", Outcome: model.Passed, Runs: 6, Trials: trials(5, 6), LoadedRuns: count(5)})
	r.Protocol = model.Trigger
	b, err := baseline.Record(collect(t, r), 0.1, "2026-11-20T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save("/b.json", b); err != nil {
		t.Fatal(err)
	}
	got, found, err := s.Load("/b.json")
	if err != nil || !found || !reflect.DeepEqual(got, b) {
		t.Fatalf("%v %v %+v", found, err, got)
	}
	old := `{"version":1,"protocol":"trigger","profile":"p","inputsDigest":"` + digest + `","recordedAt":"2026-11-20T10:00:00Z","tolerance":0.1,"cases":[{"id":"q","passRate":1,"runs":3}]}`
	_ = fsys.WriteFile("/old.json", []byte(old))
	if _, found, err := s.Load("/old.json"); found || err == nil || !strings.Contains(err.Error(), "record the baseline again") || !strings.Contains(err.Error(), "/cases/0") {
		t.Fatalf("a baseline without trial counts asks to record it again: %v", err)
	}
	_ = fsys.WriteFile("/broken.json", []byte("{"))
	if _, _, err := s.Load("/broken.json"); err == nil {
		t.Fatal("an unreadable baseline is an error")
	}
}
