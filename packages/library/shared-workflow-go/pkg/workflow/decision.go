package workflow

// DecisionState is how far a decision is settled. It is separate from the
// lifecycle Status of the file.
type DecisionState string

const (
	// Settled is a decision with an answer.
	Settled DecisionState = "settled"
	// Open is a question without an answer.
	Open DecisionState = "open"
	// Paused is a question that waits on a fact.
	Paused DecisionState = "paused"
	// PartlySettled is a decision with an answer for part of the question.
	PartlySettled DecisionState = "partly-settled"
)

// Decision is a Workflow Decision. SupersededBy is empty unless the decision
// is deprecated.
type Decision struct {
	Meta
	State        DecisionState
	Owner        string
	DependsOn    []ConceptID
	Blocks       []ConceptID
	Supersedes   []ConceptID
	SupersededBy ConceptID
}

func addDecision(m *Model, meta Meta, f fields) {
	m.Decisions = append(m.Decisions, Decision{
		Meta:         meta,
		State:        DecisionState(f.text("state")),
		Owner:        f.text("owner"),
		DependsOn:    f.ids("depends_on"),
		Blocks:       f.ids("blocks"),
		Supersedes:   f.ids("supersedes"),
		SupersededBy: f.id("superseded_by"),
	})
}
