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

// SuccessCriterion is one success criterion of a plan at close-out.
type SuccessCriterion struct {
	Criterion string
	Status    CriterionStatus
	Evidence  string
}

// CloseOut is the Workflow Close-out Record of a bundle, at close-out.md.
// Package is empty when the work package is implicit.
type CloseOut struct {
	Meta
	Plan     ConceptID
	Package  ConceptID
	Result   CloseOutResult
	Criteria []SuccessCriterion
}

func addCloseOut(m *Model, meta Meta, f fields) {
	closeOut := &CloseOut{Meta: meta, Plan: f.id("plan"), Package: f.id("package"), Result: CloseOutResult(f.text("result"))}
	for _, c := range f.objects("criteria") {
		closeOut.Criteria = append(closeOut.Criteria, SuccessCriterion{Criterion: c.text("criterion"), Status: CriterionStatus(c.text("status")), Evidence: c.text("evidence")})
	}
	m.CloseOut = closeOut
}
