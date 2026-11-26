package workflow

// Severity is how much a finding of a critique threatens the plan.
type Severity string

const (
	// SeverityHigh is a finding that can make the plan fail.
	SeverityHigh Severity = "high"
	// SeverityMedium is a finding that weakens the plan.
	SeverityMedium Severity = "medium"
	// SeverityLow is a finding that blemishes the plan.
	SeverityLow Severity = "low"
)

// Confidence is how well the evidence supports a finding.
type Confidence string

const (
	// ConfidenceConfirmed is a finding that the evidence shows.
	ConfidenceConfirmed Confidence = "confirmed"
	// ConfidenceLikely is a finding that the evidence suggests.
	ConfidenceLikely Confidence = "likely"
	// ConfidencePossible is a finding that the evidence does not exclude.
	ConfidencePossible Confidence = "possible"
)

// CritiquePass is the pass of a critique that produced a finding.
type CritiquePass string

const (
	// PassFirst is the blind pass, before the decisions and references.
	PassFirst CritiquePass = "first"
	// PassSecond is the pass that read the decisions and references.
	PassSecond CritiquePass = "second"
)

// Review is what the second pass found about a finding of the first pass.
type Review string

const (
	// ReviewConfirmed is a finding that the second pass kept as it was.
	ReviewConfirmed Review = "confirmed"
	// ReviewChanged is a finding that the second pass altered.
	ReviewChanged Review = "changed"
	// ReviewRefuted is a finding that the second pass disproved.
	ReviewRefuted Review = "refuted"
)

// Finding is one finding of a critique. Review is empty on a finding of the
// second pass and on a critique without a second pass.
type Finding struct {
	ID          string
	Title       string
	Severity    Severity
	Confidence  Confidence
	Pass        CritiquePass
	Review      Review
	Section     string
	FailureMode string
	Evidence    string
	Direction   string
}

// Critique is a Workflow Critique of a plan.
type Critique struct {
	Meta
	Plan     ConceptID
	Lenses   []string
	Blind    bool
	Findings []Finding
}

func addCritique(m *Model, meta Meta, f fields) {
	critique := Critique{Meta: meta, Plan: f.id("plan"), Lenses: f.texts("lenses"), Blind: f.flag("blind")}
	for _, e := range f.objects("findings") {
		critique.Findings = append(critique.Findings, Finding{
			ID:          e.text("id"),
			Title:       e.text("title"),
			Severity:    Severity(e.text("severity")),
			Confidence:  Confidence(e.text("confidence")),
			Pass:        CritiquePass(e.text("pass")),
			Review:      Review(e.text("review")),
			Section:     e.text("section"),
			FailureMode: e.text("failure_mode"),
			Evidence:    e.text("evidence"),
			Direction:   e.text("direction"),
		})
	}
	m.Critiques = append(m.Critiques, critique)
}
