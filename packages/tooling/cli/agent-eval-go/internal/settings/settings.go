// Package settings resolves what one invocation runs with. A value comes from
// the first of: a command-line flag, an environment variable, the project file,
// and a built-in default. The package holds no model id: a run that names no
// model leaves the choice to the harness. It checks the hard caps that keep an
// eval run small and cheap, so no protocol has to.
package settings

import (
	"fmt"

	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/budget"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// Hard caps. A flag or a project file can lower them but never raise them.
const (
	MaxRuns        = 3
	MaxConcurrency = 2
	MaxTurns       = 24
	// MaxBatchModelRuns is the most model runs one batch of units may need.
	MaxBatchModelRuns = 24
)

// Per-run spend caps in US dollars, by what the run is for.
const (
	TriggerRunBudgetUSD  = 0.05
	GenerateRunBudgetUSD = 0.10
	JudgeRunBudgetUSD    = 0.10
	AgentRunBudgetUSD    = 0.25
	// MaxRunBudgetUSD bounds the per-run budget a command line may choose for
	// the trigger, generation and agent roles.
	MaxRunBudgetUSD = 1.0
)

// Per-run timeouts in seconds.
const (
	TriggerTimeoutSeconds  = 60
	GenerateTimeoutSeconds = 180
	AgentTimeoutSeconds    = 300
)

// Defaults of the protocols.
const (
	DefaultHarness          = "claude"
	DefaultRuns             = 1
	DefaultTriggerRuns      = 3
	DefaultThreshold        = 0.5
	DefaultMinimumLift      = 0.5
	DefaultProfileName      = "default"
	DefaultTriggerBatchSize = MaxBatchModelRuns / DefaultTriggerRuns
)

// HarnessDefault is how a report and a record name the model of a run that
// chose none, so the harness used its own default.
const HarnessDefault = "harness default"

// variables names, for each harness the eval supports, the environment
// variables that select its generation model and its judge model.
var variables = map[string][2]string{
	"claude": {"CLAUDE_MODEL", "JUDGE_MODEL"},
	"codex":  {"CODEX_MODEL", "CODEX_JUDGE_MODEL"},
}

// HarnessVariable selects the harness from the environment.
const HarnessVariable = "SKILL_EVAL_HARNESS"

// Flags are the values a command line sets. A zero value means unset.
type Flags struct {
	Profile     string
	Harness     string
	Model       string
	JudgeModel  string
	Runs        int
	Threshold   *float64
	BatchSize   int
	Concurrency int
	Split       string
	// RunBudgetUSD replaces the per-run budget of the trigger, generation and
	// agent roles.
	RunBudgetUSD float64
	// WithSkillOnly is nil when the command line leaves the choice of arms to
	// the project.
	WithSkillOnly *bool
}

// Settings are the resolved values of one invocation of one protocol.
type Settings struct {
	ProfileName string
	Harness     string
	// Model and JudgeModel are empty when no flag, variable or profile chose one,
	// and the harness then runs with its own default.
	Model      string
	JudgeModel string
	Effort     model.Effort
	// TimeoutSeconds is the profile timeout, or zero for the protocol default.
	TimeoutSeconds int
	Runs           int
	Threshold      float64
	BatchSize      int
	Concurrency    int
	MinimumLift    float64
	MinimumWinRate float64
	// WithSkillOnly runs only the arm of the output eval that has the skill.
	WithSkillOnly bool
	Split         model.Split
	// RunBudgetUSD is the per-run budget the command line chose, or zero for the
	// budget of each role.
	RunBudgetUSD float64
	Limits       budget.Limits
}

// ModelLabel is the generation model for a report: the chosen id, or
// HarnessDefault.
func (s Settings) ModelLabel() string { return first(s.Model, HarnessDefault) }

// JudgeModelLabel is the judge model for a report: the chosen id, or
// HarnessDefault.
func (s Settings) JudgeModelLabel() string { return first(s.JudgeModel, HarnessDefault) }

// RunTimeoutSeconds is the timeout for the primary harness of a protocol.
func (s Settings) RunTimeoutSeconds(protocol model.Protocol) int {
	if s.TimeoutSeconds > 0 {
		return s.TimeoutSeconds
	}
	switch protocol {
	case model.Trigger, model.Routing:
		return TriggerTimeoutSeconds
	case model.Output:
		return GenerateTimeoutSeconds
	default:
		return AgentTimeoutSeconds
	}
}

// Resolve merges flags, environment and project for a protocol.
func Resolve(project model.Project, flags Flags, env map[string]string, protocol model.Protocol) (Settings, error) {
	name := first(flags.Profile, project.DefaultProfile, DefaultProfileName)
	profile, known := project.Profiles[name]
	if !known && (flags.Profile != "" || project.DefaultProfile != "") {
		return Settings{}, fmt.Errorf("profile %q is not defined in the project", name)
	}
	harness := first(flags.Harness, env[HarnessVariable], profile.Harness, DefaultHarness)
	vars, ok := variables[harness]
	if !ok {
		return Settings{}, fmt.Errorf("no eval support for harness %q", harness)
	}
	s := Settings{
		ProfileName:    name,
		Harness:        harness,
		Model:          first(flags.Model, env[vars[0]], profile.Model),
		JudgeModel:     first(flags.JudgeModel, env[vars[1]]),
		Effort:         profile.Effort,
		TimeoutSeconds: profile.TimeoutSeconds,
		Concurrency:    MaxConcurrency,
		Threshold:      DefaultThreshold,
		MinimumLift:    DefaultMinimumLift,
		Split:          model.Split(flags.Split),
		RunBudgetUSD:   flags.RunBudgetUSD,
	}
	s.protocol(project.Protocols, protocol, flags)
	if flags.Concurrency > 0 {
		s.Concurrency = flags.Concurrency
	}
	if flags.BatchSize > 0 {
		s.BatchSize = flags.BatchSize
	}
	// The merge of agentic.json has already applied the budget flags and caps.
	s.Limits = budget.Limits{MaxModelRuns: project.Budgets.MaxModelRuns, MaxCostUSD: project.Budgets.MaxCostUSD}
	if s.Runs < 1 || s.Runs > MaxRuns {
		return Settings{}, fmt.Errorf("runs must be between 1 and %d, got %d", MaxRuns, s.Runs)
	}
	if s.Concurrency < 1 || s.Concurrency > MaxConcurrency {
		return Settings{}, fmt.Errorf("concurrency must be between 1 and %d, got %d", MaxConcurrency, s.Concurrency)
	}
	if s.Threshold < 0 || s.Threshold > 1 {
		return Settings{}, fmt.Errorf("threshold must be between 0 and 1, got %v", s.Threshold)
	}
	if s.RunBudgetUSD < 0 || s.RunBudgetUSD > MaxRunBudgetUSD {
		return Settings{}, fmt.Errorf("run budget must be between 0 and %.2f US dollars, got %v", MaxRunBudgetUSD, s.RunBudgetUSD)
	}
	switch s.Split {
	case "", model.Train, model.Validation, model.Test:
	default:
		return Settings{}, fmt.Errorf("split must be train, validation or test, got %q", s.Split)
	}
	return s, nil
}

// protocol applies the settings of one protocol, then the runs and threshold
// flags that apply to every protocol.
func (s *Settings) protocol(p model.ProtocolSettings, protocol model.Protocol, flags Flags) {
	s.Runs = DefaultRuns
	switch protocol {
	case model.Trigger:
		s.Runs, s.BatchSize = DefaultTriggerRuns, DefaultTriggerBatchSize
		if t := p.Trigger; t != nil {
			s.Runs, s.BatchSize, s.Threshold = pick(t.Runs, s.Runs), pick(t.BatchSize, s.BatchSize), ptr(t.Threshold, s.Threshold)
		}
	case model.Routing:
		s.Runs = DefaultTriggerRuns
		if r := p.Routing; r != nil {
			s.Runs, s.Threshold = pick(r.Runs, s.Runs), ptr(r.Threshold, s.Threshold)
		}
	case model.Output:
		s.MinimumWinRate = 0
		if o := p.Output; o != nil {
			s.Runs, s.MinimumWinRate, s.WithSkillOnly = pick(o.Runs, s.Runs), ptr(o.MinimumWinRate, 0), o.WithSkillOnly
		}
		if flags.WithSkillOnly != nil {
			s.WithSkillOnly = *flags.WithSkillOnly
		}
	case model.Instruction:
		if i := p.Instruction; i != nil {
			s.Runs, s.MinimumLift = pick(i.Runs, s.Runs), ptr(i.MinimumLift, s.MinimumLift)
		}
	case model.Orchestration:
		if o := p.Orchestration; o != nil {
			s.Runs = pick(o.Runs, s.Runs)
		}
	}
	if flags.Runs > 0 {
		s.Runs = flags.Runs
	}
	if flags.Threshold != nil {
		s.Threshold = *flags.Threshold
	}
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func pick(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func ptr(value *float64, fallback float64) float64 {
	if value != nil {
		return *value
	}
	return fallback
}
