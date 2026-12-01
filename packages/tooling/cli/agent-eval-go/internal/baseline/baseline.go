// Package baseline records the trials of the arm under test of a run and
// compares a later run with that record. The comparison pools the trials of
// every case in both and fails the run only when the one-sided 95 percent lower
// bound of the change of the pooled pass rate is at or below minus the
// tolerance, so the noise of a few runs of one case does not read as a
// regression.
package baseline

import (
	"errors"
	"fmt"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/document"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// DefaultTolerance is how far the pooled pass rate may fall, at the confidence
// of the bound, before the run counts as a regression.
const DefaultTolerance = 0.1

// UnderTest reports whether a case of the condition belongs to the arm under
// test: the arm with the skill or the rule, or the only arm of a protocol
// without conditions. The arm without the skill never reads the skill text, so
// its drift is noise and neither a baseline nor a comparison counts it.
func UnderTest(c model.Condition) bool { return c == "" || c == model.Present }

// Sample is the trials of one case of the arm under test, pooled over the runs
// of one side.
type Sample struct {
	ID        string
	Condition model.Condition
	Runs      int
	Trials    model.Trials
	// LoadedRuns is nil when a run of the case does not record it.
	LoadedRuns *int
}

// Key is the case key of the sample.
func (s Sample) Key() string { return model.CaseKey(s.ID, s.Condition) }

// Run is the arm under test of one or more complete runs of the same inputs.
type Run struct {
	Protocol     model.Protocol
	Profile      string
	InputsDigest string
	Samples      []Sample
}

// Collect pools distinct complete runs of the same protocol, profile and inputs, so that
// several invocations within the runs cap make one sample of each case.
func Collect(results ...model.Results) (Run, error) {
	if len(results) == 0 {
		return Run{}, errors.New("no results to collect")
	}
	first := results[0]
	out := Run{Protocol: first.Protocol, Profile: first.Profile, InputsDigest: first.InputsDigest}
	index := map[string]int{}
	seenRuns := make(map[string]struct{}, len(results))
	for _, r := range results {
		if r.Status != model.Complete {
			return Run{}, fmt.Errorf("run %s is %s: only a complete run is recorded or compared", r.RunID, r.Status)
		}
		if r.Protocol != first.Protocol || r.Profile != first.Profile || r.InputsDigest != first.InputsDigest {
			return Run{}, fmt.Errorf("run %s and run %s differ in protocol, profile or inputs: only runs of the same inputs pool", first.RunID, r.RunID)
		}
		if _, seen := seenRuns[r.RunID]; seen {
			return Run{}, fmt.Errorf("duplicate run ID %q: each run can be counted only once", r.RunID)
		}
		seenRuns[r.RunID] = struct{}{}
		for _, c := range r.Cases {
			if !UnderTest(c.Condition) {
				continue
			}
			if c.Trials == nil {
				return Run{}, fmt.Errorf("case %s of run %s has no trial counts: run it again with this agent-eval", c.Key(), r.RunID)
			}
			i, seen := index[c.Key()]
			if !seen {
				index[c.Key()] = len(out.Samples)
				out.Samples = append(out.Samples, Sample{ID: c.ID, Condition: c.Condition, Runs: c.Runs, Trials: *c.Trials, LoadedRuns: copyInt(c.LoadedRuns)})
				continue
			}
			s := &out.Samples[i]
			s.Runs += c.Runs
			s.Trials = s.Trials.Add(*c.Trials)
			s.LoadedRuns = addInt(s.LoadedRuns, c.LoadedRuns)
		}
	}
	return out, nil
}

func copyInt(v *int) *int {
	if v == nil {
		return nil
	}
	n := *v
	return &n
}

func addInt(a, b *int) *int {
	if a == nil || b == nil {
		return nil
	}
	n := *a + *b
	return &n
}

// Record builds a baseline from the arm under test of a run.
func Record(run Run, tolerance float64, recordedAt string) (model.Baseline, error) {
	if tolerance < 0 || tolerance > 1 {
		return model.Baseline{}, fmt.Errorf("tolerance must be between 0 and 1, got %v", tolerance)
	}
	if len(run.Samples) == 0 {
		return model.Baseline{}, fmt.Errorf("the %s run has no case of the arm under test to record", run.Protocol)
	}
	cases := make([]model.BaselineCase, len(run.Samples))
	for i, s := range run.Samples {
		cases[i] = model.BaselineCase{ID: s.ID, Condition: s.Condition, Runs: s.Runs, Trials: s.Trials, LoadedRuns: copyInt(s.LoadedRuns)}
	}
	return model.Baseline{
		Version: model.Version, Protocol: run.Protocol, Profile: run.Profile,
		InputsDigest: run.InputsDigest, RecordedAt: recordedAt, Tolerance: tolerance, Cases: cases,
	}, nil
}

// Store reads and writes a baseline file.
type Store struct {
	FS     fs.FileSystem
	Reader document.Reader
}

// Load returns the baseline in the file. The bool is false when there is none.
func (s Store) Load(file string) (model.Baseline, bool, error) {
	if ok, err := fs.Exists(s.FS, file); err != nil || !ok {
		return model.Baseline{}, false, err
	}
	b, err := s.Reader.Baseline(file)
	var invalid *document.InvalidError
	if errors.As(err, &invalid) {
		return model.Baseline{}, false, fmt.Errorf("%w\nrecord the baseline again with agent-eval baseline record: a baseline holds the trial counts of each case", err)
	}
	return b, err == nil, err
}

// Save writes the baseline to the file.
func (s Store) Save(file string, b model.Baseline) error {
	data, err := model.Encode(b)
	if err != nil {
		return err
	}
	return s.FS.WriteFile(file, data)
}
