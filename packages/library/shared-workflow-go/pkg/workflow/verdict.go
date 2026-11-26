package workflow

// CheckSource tells who checked a work item or a plan.
type CheckSource string

const (
	// Independent is a check by a reader that did not build the work.
	Independent CheckSource = "independent"
	// SelfCheck is a check by the implementer.
	SelfCheck CheckSource = "self-check"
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

// HashMethod names how a verdict hashed the worktree or the change: with the
// version-control skill of the work repository, or not at all.
type HashMethod string

const (
	// HashGit is a hash that git computed.
	HashGit HashMethod = "git"
	// HashNone is a check that has no hash, because the work has no version control.
	HashNone HashMethod = "none"
)

// Result is the outcome of one criterion with its evidence.
type Result struct {
	Criterion string
	Outcome   Outcome
	Evidence  string
}

// Verdict is a Workflow Verdict on a work item, tied to the tree hash of the
// worktree it checked and to the hash of its change against the base.
// WorktreeHash and ChangeHash are empty when their method is HashNone.
type Verdict struct {
	Meta
	Work               ConceptID
	WorktreeHashMethod HashMethod
	WorktreeHash       string
	ChangeHashMethod   HashMethod
	ChangeHash         string
	Source             CheckSource
	Results            []Result
}

func addVerdict(m *Model, meta Meta, f fields) {
	verdict := Verdict{
		Meta:               meta,
		Work:               f.id("work"),
		WorktreeHashMethod: HashMethod(f.text("worktree_hash_method")),
		WorktreeHash:       f.text("worktree_hash"),
		ChangeHashMethod:   HashMethod(f.text("change_hash_method")),
		ChangeHash:         f.text("change_hash"),
		Source:             CheckSource(f.text("source")),
	}
	for _, r := range f.objects("results") {
		verdict.Results = append(verdict.Results, Result{Criterion: r.text("criterion"), Outcome: Outcome(r.text("result")), Evidence: r.text("evidence")})
	}
	m.Verdicts = append(m.Verdicts, verdict)
}
