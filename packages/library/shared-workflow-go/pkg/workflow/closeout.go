package workflow

// CloseOutResult is what a plan achieved as a whole.
type CloseOutResult string

const (
	// Met is a plan whose success criteria all hold.
	Met CloseOutResult = "met"
	// PartlyMet is a plan with some success criteria still gated or open.
	PartlyMet CloseOutResult = "partly-met"
	// NotMet is a plan whose success criteria do not hold.
	NotMet CloseOutResult = "not-met"
)

// CriterionStatus is the state of one success criterion at close-out.
type CriterionStatus string

const (
	// CriterionMet holds now, with evidence.
	CriterionMet CriterionStatus = "met"
	// CriterionGated waits on a gate outside the work.
	CriterionGated CriterionStatus = "gated"
	// CriterionOpen does not hold yet.
	CriterionOpen CriterionStatus = "open"
)

// CloseOutCriterion is the state of one criterion at close-out, tied to the
// success criterion of the plan it checks. Gate and Owner are empty unless the
// status is gated or open.
type CloseOutCriterion struct {
	Criterion        string
	SuccessCriterion string
	Status           CriterionStatus
	Gate             string
	Owner            string
	Evidence         string
}

// BlockerKind tells what holds a criterion back.
type BlockerKind string

const (
	// BlockerHumanGate waits on a person.
	BlockerHumanGate BlockerKind = "human-gate"
	// BlockerDesignGate waits on a design decision.
	BlockerDesignGate BlockerKind = "design-gate"
	// BlockerResidue is work that remains after the plan.
	BlockerResidue BlockerKind = "residue"
)

// Blocker is one thing that holds back the gates it names.
type Blocker struct {
	Name  string
	Kind  BlockerKind
	Owner string
	Gates []string
}

// Registration is one decision that is not settled, with the recommendation
// for it and whether a decision file records it.
type Registration struct {
	Question       string
	Owner          string
	Recommendation string
	Recorded       bool
}

// Seed is the title of a follow-up for work that remains.
type Seed struct {
	Title string
}

// CloseOut is the Workflow Close-out Record of a bundle, at close-out.md.
// Package is empty when the work package is implicit.
type CloseOut struct {
	Meta
	Plan     ConceptID
	Package  ConceptID
	Result   CloseOutResult
	Source   CheckSource
	Criteria []CloseOutCriterion
	Blockers []Blocker
	Register []Registration
	Seeds    []Seed
}

func addCloseOut(m *Model, meta Meta, f fields) {
	closeOut := &CloseOut{Meta: meta, Plan: f.id("plan"), Package: f.id("package"), Result: CloseOutResult(f.text("result")), Source: CheckSource(f.text("source"))}
	for _, c := range f.objects("criteria") {
		closeOut.Criteria = append(closeOut.Criteria, CloseOutCriterion{
			Criterion:        c.text("criterion"),
			SuccessCriterion: c.text("success_criterion"),
			Status:           CriterionStatus(c.text("status")),
			Gate:             c.text("gate"),
			Owner:            c.text("owner"),
			Evidence:         c.text("evidence"),
		})
	}
	for _, b := range f.objects("blockers") {
		closeOut.Blockers = append(closeOut.Blockers, Blocker{Name: b.text("name"), Kind: BlockerKind(b.text("kind")), Owner: b.text("owner"), Gates: b.texts("gates")})
	}
	for _, r := range f.objects("register") {
		closeOut.Register = append(closeOut.Register, Registration{Question: r.text("question"), Owner: r.text("owner"), Recommendation: r.text("recommendation"), Recorded: r.flag("recorded")})
	}
	for _, s := range f.objects("seeds") {
		closeOut.Seeds = append(closeOut.Seeds, Seed{Title: s.text("title")})
	}
	m.CloseOut = closeOut
}
