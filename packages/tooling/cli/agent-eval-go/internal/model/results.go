package model

// Status says how far a run got. Complete holds a verdict, incomplete awaits a
// resume and invalid means an infrastructure fault voids the run.
type Status string

// The statuses.
const (
	Complete   Status = "complete"
	Incomplete Status = "incomplete"
	Invalid    Status = "invalid"
)

// Stop says why a run ended early.
type Stop string

// The stop reasons.
const (
	StopBudget         Stop = "budget"
	StopInterrupted    Stop = "interrupted"
	StopInfrastructure Stop = "infrastructure"
)

// Outcome is the verdict on one case.
type Outcome string

// The outcomes.
const (
	Passed  Outcome = "passed"
	Failed  Outcome = "failed"
	Errored Outcome = "errored"
)

// PredicateResult is the verdict on one predicate of a case.
type PredicateResult struct {
	Kind   string `json:"kind"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

// Trials counts the checks of a case: each query run of a trigger or routing
// case, or each predicate of each run of a case that has predicates.
type Trials struct {
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

// Add returns the sum of two counts.
func (t Trials) Add(o Trials) Trials {
	return Trials{Passed: t.Passed + o.Passed, Total: t.Total + o.Total}
}

// SumTrials adds the counts.
func SumTrials(trials []Trials) Trials {
	var sum Trials
	for _, t := range trials {
		sum = sum.Add(t)
	}
	return sum
}

// CaseResult is the record of one finished case.
type CaseResult struct {
	ID           string    `json:"id"`
	Condition    Condition `json:"condition,omitempty"`
	Outcome      Outcome   `json:"outcome"`
	Score        *float64  `json:"score,omitempty"`
	ControlScore *float64  `json:"controlScore,omitempty"`
	Runs         int       `json:"runs,omitempty"`
	// Trials is set on every case that is not errored.
	Trials *Trials `json:"trials,omitempty"`
	// LoadedRuns counts the runs that loaded the target skill, on a case whose
	// runs offer it.
	LoadedRuns     *int              `json:"loadedRuns,omitempty"`
	Selected       []string          `json:"selected,omitempty"`
	SkillTriggered *bool             `json:"skillTriggered,omitempty"`
	DurationMs     int64             `json:"durationMs,omitempty"`
	Usage          *Usage            `json:"usage,omitempty"`
	Predicates     []PredicateResult `json:"predicates,omitempty"`
	Error          string            `json:"error,omitempty"`
}

// Key identifies a case result inside one run: the case id and its condition.
func (c CaseResult) Key() string { return CaseKey(c.ID, c.Condition) }

// CaseKey joins a case id and a condition.
func CaseKey(id string, condition Condition) string {
	if condition == "" {
		return id
	}
	return id + "@" + string(condition)
}

// Results is the record of one eval run. An incomplete run lists the cases it
// finished, so a resumer restarts at the first case it lacks.
type Results struct {
	Schema       string   `json:"$schema,omitempty"`
	Version      int      `json:"version"`
	RunID        string   `json:"runId"`
	Protocol     Protocol `json:"protocol"`
	Profile      string   `json:"profile"`
	InputsDigest string   `json:"inputsDigest"`
	StartedAt    string   `json:"startedAt"`
	FinishedAt   string   `json:"finishedAt,omitempty"`
	Status       Status   `json:"status"`
	// Model and JudgeModel are the models the run used, or "harness default" for a
	// harness that chose its own.
	Model      string       `json:"model,omitempty"`
	JudgeModel string       `json:"judgeModel,omitempty"`
	Stop       Stop         `json:"stop,omitempty"`
	Cases      []CaseResult `json:"cases"`
	ModelRuns  int          `json:"modelRuns,omitempty"`
	Usage      *Usage       `json:"usage,omitempty"`
}

// TotalUsage includes case usage because older checkpoints recorded only the last batch in the aggregate.
func (r Results) TotalUsage() Usage {
	var total Usage
	for _, c := range r.Cases {
		if c.Usage != nil {
			total = total.Add(*c.Usage)
		}
	}
	if r.Usage != nil {
		total = total.Maximum(*r.Usage)
	}
	return total
}

// Done returns the case results that are finished, keyed by CaseResult.Key.
func (r Results) Done() map[string]CaseResult {
	done := make(map[string]CaseResult, len(r.Cases))
	for _, c := range r.Cases {
		done[c.Key()] = c
	}
	return done
}

// BaselineCase is the trial count recorded for one case.
type BaselineCase struct {
	ID         string    `json:"id"`
	Condition  Condition `json:"condition,omitempty"`
	Runs       int       `json:"runs"`
	Trials     Trials    `json:"trials"`
	LoadedRuns *int      `json:"loadedRuns,omitempty"`
}

// Baseline holds the trial counts that a later run is compared with.
type Baseline struct {
	Schema       string         `json:"$schema,omitempty"`
	Version      int            `json:"version"`
	Protocol     Protocol       `json:"protocol"`
	Profile      string         `json:"profile"`
	InputsDigest string         `json:"inputsDigest"`
	RecordedAt   string         `json:"recordedAt"`
	Tolerance    float64        `json:"tolerance"`
	Cases        []BaselineCase `json:"cases"`
}

// CostEntry is the model cost of one run.
type CostEntry struct {
	RunID      string   `json:"runId"`
	RecordedAt string   `json:"recordedAt"`
	Protocol   Protocol `json:"protocol"`
	Profile    string   `json:"profile"`
	Model      string   `json:"model"`
	ModelRuns  int      `json:"modelRuns"`
	Usage      Usage    `json:"usage"`
}

// CostHistory lists the cost of each run, appended once per run.
type CostHistory struct {
	Schema  string      `json:"$schema,omitempty"`
	Version int         `json:"version"`
	Entries []CostEntry `json:"entries"`
}
