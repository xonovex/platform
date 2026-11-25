package workflow

// VerdictSource tells who checked a work item.
type VerdictSource string

const (
	// Independent is a check by a reader that did not build the work.
	Independent VerdictSource = "independent"
	// SelfCheck is a check by the implementer.
	SelfCheck VerdictSource = "self-check"
)

// Outcome is the result of checking one criterion.
type Outcome string

const (
	// Pass is a criterion that holds.
	Pass Outcome = "pass"
	// Fail is a criterion that does not hold.
	Fail Outcome = "fail"
	// Blocked is a criterion that could not be checked.
	Blocked Outcome = "blocked"
)

// Result is the outcome of one criterion with its evidence.
type Result struct {
	Criterion string
	Outcome   Outcome
	Evidence  string
}

// Verdict is a Workflow Verdict on a work item, tied to the tree hash of the
// worktree it checked.
type Verdict struct {
	Meta
	Work         ConceptID
	WorktreeHash string
	Source       VerdictSource
	Results      []Result
}

func addVerdict(m *Model, meta Meta, f fields) {
	verdict := Verdict{Meta: meta, Work: f.id("work"), WorktreeHash: f.text("worktree_hash"), Source: VerdictSource(f.text("source"))}
	for _, r := range f.objects("results") {
		verdict.Results = append(verdict.Results, Result{Criterion: r.text("criterion"), Outcome: Outcome(r.text("result")), Evidence: r.text("evidence")})
	}
	m.Verdicts = append(m.Verdicts, verdict)
}
