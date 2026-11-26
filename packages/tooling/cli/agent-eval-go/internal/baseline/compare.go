package baseline

import (
	"fmt"
	"sort"

	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// Side is the pooled trials of the shared cases on one side of a comparison.
type Side struct {
	Trials model.Trials
	// LoadedRuns of LoadedOf runs loaded the target skill, over the cases that
	// record it.
	LoadedRuns, LoadedOf int
}

func (s Side) add(trials model.Trials, runs int, loaded *int) Side {
	s.Trials = s.Trials.Add(trials)
	if loaded != nil {
		s.LoadedRuns += *loaded
		s.LoadedOf += runs
	}
	return s
}

// Delta is the trials of one shared case on both sides. It informs and does
// not decide.
type Delta struct {
	Key               string
	Baseline, Current model.Trials
}

// Comparison is the pooled difference between a baseline and a run.
type Comparison struct {
	Baseline, Current Side
	// Difference is the current minus the baseline pooled pass rate, and Lower
	// its one-sided 95 percent lower bound.
	Difference, Lower float64
	Tolerance         float64
	// Deltas lists the shared cases in the order of the baseline.
	Deltas []Delta
	// Missing are the baseline cases the run lacks, and Added the cases of the
	// run the baseline lacks. An added case is not pooled.
	Missing, Added []string
}

// Comparable reports whether both sides hold a trial, so the bound exists.
func (c Comparison) Comparable() bool {
	return c.Baseline.Trials.Total > 0 && c.Current.Trials.Total > 0
}

// Regressed reports whether the run is worse than the baseline: a baseline case
// is missing, no trial is shared, or the lower bound is at or below minus the
// tolerance.
func (c Comparison) Regressed() bool {
	return len(c.Missing) > 0 || !c.Comparable() || c.Lower <= -c.Tolerance
}

// Compare pools the arm under test of the cases in both the baseline and the
// run and bounds the change of the pass rate.
func Compare(base model.Baseline, run Run) (Comparison, error) {
	if base.Protocol != run.Protocol {
		return Comparison{}, fmt.Errorf("the baseline is a %s baseline and the run is a %s run", base.Protocol, run.Protocol)
	}
	current := make(map[string]Sample, len(run.Samples))
	for _, s := range run.Samples {
		current[s.Key()] = s
	}
	out := Comparison{Tolerance: base.Tolerance}
	known := map[string]bool{}
	for _, b := range base.Cases {
		if !UnderTest(b.Condition) {
			continue
		}
		key := model.CaseKey(b.ID, b.Condition)
		known[key] = true
		s, ok := current[key]
		if !ok {
			out.Missing = append(out.Missing, key)
			continue
		}
		out.Baseline = out.Baseline.add(b.Trials, b.Runs, b.LoadedRuns)
		out.Current = out.Current.add(s.Trials, s.Runs, s.LoadedRuns)
		out.Deltas = append(out.Deltas, Delta{Key: key, Baseline: b.Trials, Current: s.Trials})
	}
	for _, s := range run.Samples {
		if !known[s.Key()] {
			out.Added = append(out.Added, s.Key())
		}
	}
	sort.Strings(out.Missing)
	sort.Strings(out.Added)
	if out.Comparable() {
		out.Difference = Rate(out.Current.Trials) - Rate(out.Baseline.Trials)
		out.Lower = LowerBound(out.Current.Trials, out.Baseline.Trials, Z)
	}
	return out, nil
}

// Lines explains the comparison: the pooled counts of both sides, the
// difference and its bound, the loaded fraction, the cases whose pass rate
// changed, the missing and added cases, and the outcome.
func (c Comparison) Lines() []string {
	lines := []string{
		fmt.Sprintf("pooled trials of %d shared cases:", len(c.Deltas)),
		"  baseline: " + side(c.Baseline),
		"  current:  " + side(c.Current),
	}
	if c.Comparable() {
		lines = append(lines, fmt.Sprintf("difference: %+.4f, one-sided 95%% lower bound: %+.4f, tolerance: %.4f", c.Difference, c.Lower, c.Tolerance))
	}
	for _, d := range c.Deltas {
		if Rate(d.Current) != Rate(d.Baseline) {
			lines = append(lines, fmt.Sprintf("changed   %s: %d/%d -> %d/%d", d.Key, d.Baseline.Passed, d.Baseline.Total, d.Current.Passed, d.Current.Total))
		}
	}
	for _, key := range c.Missing {
		lines = append(lines, "missing   "+key)
	}
	for _, key := range c.Added {
		lines = append(lines, "new       "+key+" (not pooled)")
	}
	switch {
	case len(c.Missing) > 0:
		lines = append(lines, fmt.Sprintf("regression: the run lacks %d of the baseline cases", len(c.Missing)))
	case !c.Comparable():
		lines = append(lines, "regression: the baseline and the run share no trial")
	case c.Regressed():
		lines = append(lines, fmt.Sprintf("regression: the lower bound %+.4f is at or below %+.4f", c.Lower, -c.Tolerance))
		if c.Difference > -c.Tolerance {
			lines = append(lines, "the difference is inside the tolerance and the bound is not: more runs of each case narrow the bound")
		}
	default:
		lines = append(lines, fmt.Sprintf("no regression against the baseline: the lower bound %+.4f is above %+.4f", c.Lower, -c.Tolerance))
	}
	return lines
}

func side(s Side) string {
	text := fmt.Sprintf("%d/%d passed (%.4f)", s.Trials.Passed, s.Trials.Total, Rate(s.Trials))
	if s.LoadedOf == 0 {
		return text + ", skill loading not recorded"
	}
	return text + fmt.Sprintf(", skill loaded in %d/%d runs", s.LoadedRuns, s.LoadedOf)
}
