// Package run is the engine that carries out a protocol plan. It resumes an
// interrupted run, keeps the work inside the budget, checkpoints after every
// step, and turns an infrastructure fault into an invalid run, so a partial
// result is never mistaken for a pass.
package run

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/budget"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/protocol"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/store"
)

// Options configure one invocation of the engine.
type Options struct {
	Protocol model.Protocol
	Profile  string
	// Model and JudgeModel name the models of the run for its record.
	Model      string
	JudgeModel string
	// Resume continues the incomplete run that has the same inputs, and returns
	// the saved verdict of a complete one.
	Resume bool
	// DryRun plans the work and runs nothing.
	DryRun bool
	// Concurrency is how many units run at once.
	Concurrency int
	// BatchSize is the most units one invocation runs. Zero means no limit.
	BatchSize int
	Guard     *budget.Guard
	Store     store.Store
	// Now is the clock. The composition root passes time.Now.
	Now func() time.Time
	// NewID supplies a unique suffix for each fresh run.
	NewID func() string
}

// Report is the outcome of an invocation.
type Report struct {
	Results model.Results
	// Verdict is set when the run is complete.
	Verdict protocol.Verdict
	// Planned is the number of units of the plan.
	Planned int
	// Pending is the number of units still to run.
	Pending int
	// ModelRuns counts planned requests for the pending units before retries.
	ModelRuns int
	// Resumed is the number of cases carried over from the saved run.
	Resumed int
	// Dry reports a dry run.
	Dry bool
}

func InputsDigest(plan protocol.Plan, opts Options) string {
	return store.Digest(append([]string{string(opts.Protocol), opts.Profile, plan.Subject}, plan.Inputs...)...)
}

// Execute runs the plan.
func Execute(ctx context.Context, plan protocol.Plan, opts Options) (Report, error) {
	digest := InputsDigest(plan, opts)
	prefix := store.RunID(opts.Protocol, plan.Subject, digest)
	results := model.Results{
		Version: model.Version, Protocol: opts.Protocol, Profile: opts.Profile,
		InputsDigest: digest, StartedAt: opts.Now().UTC().Format(time.RFC3339Nano), Status: model.Incomplete,
		Cases: []model.CaseResult{},
	}
	if opts.Resume {
		saved, found, err := opts.Store.Latest(prefix, digest)
		if err != nil {
			return Report{}, err
		}
		if found && saved.Status != model.Invalid {
			results = saved
			results.Stop = ""
		}
	}
	if results.RunID == "" {
		results.RunID = prefix
		if !opts.DryRun {
			results.RunID += "-" + opts.NewID()
		}
	}
	results.Model, results.JudgeModel = opts.Model, opts.JudgeModel
	done := results.Done()
	var pending []protocol.Unit
	modelRuns := 0
	// Older checkpoints only record the cases that used the reservations.
	restoreModelRuns := results.ModelRuns == 0
	for _, unit := range plan.Units {
		if _, ok := done[unit.Key()]; !ok {
			pending = append(pending, unit)
			modelRuns += unit.ModelRuns
		} else if restoreModelRuns {
			results.ModelRuns += unit.ModelRuns
		}
	}
	report := Report{
		Results: results, Planned: len(plan.Units), Pending: len(pending), ModelRuns: modelRuns,
		Resumed: len(done), Dry: opts.DryRun,
	}
	if opts.DryRun {
		return report, nil
	}
	if results.Status == model.Complete && len(pending) == 0 {
		report.Verdict = plan.Decide(results.Cases)
		return report, nil
	}
	return drive(ctx, plan, opts, report, pending)
}

// drive runs the pending units in chunks of the concurrency, saving a
// checkpoint after each chunk.
func drive(ctx context.Context, plan protocol.Plan, opts Options, report Report, pending []protocol.Unit) (Report, error) {
	results := report.Results
	priorRuns := results.ModelRuns
	priorUsage := checkpointUsage(results)
	ran := 0
	blocked := 0
	interrupted := 0
	for len(pending) > 0 {
		if ctx.Err() != nil {
			results.Stop = model.StopInterrupted
			break
		}
		room := len(pending)
		if opts.BatchSize > 0 {
			room = opts.BatchSize - ran
		}
		if room <= 0 {
			results.Stop = model.StopBudget
			break
		}
		chunk := pending[:min(max(opts.Concurrency, 1), len(pending), room)]
		reservations := reserve(opts.Guard, chunk)
		if len(reservations) == 0 {
			results.Stop = model.StopBudget
			break
		}
		chunk = chunk[:len(reservations)]
		failed := false
		for i, o := range runChunk(ctx, chunk, reservations) {
			if o.err == nil {
				results.Cases = append(results.Cases, o.result)
				continue
			}
			if errors.Is(o.err, budget.ErrExceeded) {
				blocked++
				continue
			}
			if errors.Is(o.err, ctx.Err()) {
				interrupted++
				continue
			}
			failed = true
			results.Cases = append(results.Cases, model.CaseResult{
				ID: chunk[i].ID, Condition: chunk[i].Condition, Outcome: model.Errored, Error: o.err.Error(),
			})
		}
		runs, usage := opts.Guard.Spent()
		results.ModelRuns = priorRuns + runs
		total := priorUsage.Add(usage)
		if total != (model.Usage{}) {
			results.Usage = &total
		}
		if failed {
			results.Status, results.Stop = model.Invalid, model.StopInfrastructure
			results.FinishedAt = opts.Now().UTC().Format(time.RFC3339Nano)
			return save(opts, report, results)
		}
		ran += len(chunk)
		pending = pending[len(chunk):]
		if interrupted > 0 || (ctx.Err() != nil && len(pending)+blocked > 0) {
			results.Stop = model.StopInterrupted
			break
		}
		if blocked > 0 {
			results.Stop = model.StopBudget
			break
		}
		if err := opts.Store.Save(results); err != nil {
			return Report{}, err
		}
	}
	report.Pending = len(pending) + blocked + interrupted
	if report.Pending == 0 {
		results.Status, results.Stop = model.Complete, ""
		results.FinishedAt = opts.Now().UTC().Format(time.RFC3339Nano)
		report.Verdict = plan.Decide(results.Cases)
	}
	return save(opts, report, results)
}

func save(opts Options, report Report, results model.Results) (Report, error) {
	report.Results = results
	return report, opts.Store.Save(results)
}

// Older intermediate checkpoints counted only the usage of the last saved batch.
func checkpointUsage(results model.Results) model.Usage {
	var total model.Usage
	for _, c := range results.Cases {
		if c.Usage != nil {
			total = total.Add(*c.Usage)
		}
	}
	if usage := results.Usage; usage != nil {
		total.InputTokens = max(total.InputTokens, usage.InputTokens)
		total.OutputTokens = max(total.OutputTokens, usage.OutputTokens)
		total.CostUSD = max(total.CostUSD, usage.CostUSD)
	}
	return total
}

func reserve(guard *budget.Guard, chunk []protocol.Unit) []*budget.Reservation {
	reservations := make([]*budget.Reservation, 0, len(chunk))
	for _, unit := range chunk {
		reservation, err := guard.Reserve(unit.ModelRuns)
		if err != nil {
			break
		}
		reservations = append(reservations, reservation)
	}
	return reservations
}

type outcome struct {
	result model.CaseResult
	err    error
}

func runChunk(ctx context.Context, chunk []protocol.Unit, reservations []*budget.Reservation) []outcome {
	outcomes := make([]outcome, len(chunk))
	var wg sync.WaitGroup
	for i, unit := range chunk {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reservation := reservations[i]
			defer reservation.Release()
			result, err := unit.Run(reservation.Context(ctx))
			if err != nil {
				outcomes[i] = outcome{err: fmt.Errorf("%s: %w", unit.Key(), err)}
				return
			}
			outcomes[i] = outcome{result: result}
		}()
	}
	wg.Wait()
	return outcomes
}
