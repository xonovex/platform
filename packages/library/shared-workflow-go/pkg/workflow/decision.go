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

// Answer names the research question a decision answers.
type Answer struct {
	Research ConceptID
	Question string
}

// Acceptance names a criterion of a work item that a decision accepts as
// failed or blocked.
type Acceptance struct {
	Work      ConceptID
	Criterion string
}

// Decision is a Workflow Decision. SupersededBy is empty unless the decision
// is deprecated. Answers is empty for a decision that answers no question, and
// Accepts for one that accepts no criterion.
type Decision struct {
	Meta
	State        DecisionState
	Owner        string
	DependsOn    []ConceptID
	Blocks       []ConceptID
	Supersedes   []ConceptID
	SupersededBy ConceptID
	Answers      []Answer
	Accepts      []Acceptance
}

func addDecision(m *Model, meta Meta, f fields) {
	var answers []Answer
	for _, a := range f.objects("answers") {
		answers = append(answers, Answer{Research: a.id("research"), Question: a.text("question")})
	}
	var accepts []Acceptance
	for _, a := range f.objects("accepts") {
		accepts = append(accepts, Acceptance{Work: a.id("work"), Criterion: a.text("criterion")})
	}
	m.Decisions = append(m.Decisions, Decision{
		Meta:         meta,
		State:        DecisionState(f.text("state")),
		Owner:        f.text("owner"),
		DependsOn:    f.ids("depends_on"),
		Blocks:       f.ids("blocks"),
		Supersedes:   f.ids("supersedes"),
		SupersededBy: f.id("superseded_by"),
		Answers:      answers,
		Accepts:      accepts,
	})
}
