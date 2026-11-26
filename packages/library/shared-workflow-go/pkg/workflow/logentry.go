package workflow

// Action is what one skill run did to a bundle.
type Action string

const (
	// Creation added documents.
	Creation Action = "Creation"
	// Update changed documents.
	Update Action = "Update"
	// Deprecation deprecated documents.
	Deprecation Action = "Deprecation"
	// Initialization started the change.
	Initialization Action = "Initialization"
)

// DispositionKind is what a revision did with one waiting item.
type DispositionKind string

const (
	// DispositionApplied is an item the revision folded in whole.
	DispositionApplied DispositionKind = "applied"
	// DispositionPartlyApplied is an item the revision folded in for a part.
	DispositionPartlyApplied DispositionKind = "partly-applied"
	// DispositionNotApplied is an item the revision left out.
	DispositionNotApplied DispositionKind = "not-applied"
	// DispositionSentToSettlingQuestions is an item that became a question to settle.
	DispositionSentToSettlingQuestions DispositionKind = "sent-to-settling-questions"
)

// Disposition is what a revision did with one waiting item. Source is a
// concept ID or free text.
type Disposition struct {
	Source      string
	Item        string
	Disposition DispositionKind
	Rationale   string
	Touched     []ConceptID
}

// LogEntry is a Workflow Log Entry: one skill run. Dispositions is empty
// unless the skill is revising-plan.
type LogEntry struct {
	Meta
	Skill         string
	Action        Action
	Authorization string
	Account       string
	Touched       []ConceptID
	Dispositions  []Disposition
}

func addLogEntry(m *Model, meta Meta, f fields) {
	var dispositions []Disposition
	for _, d := range f.objects("dispositions") {
		dispositions = append(dispositions, Disposition{
			Source:      d.text("source"),
			Item:        d.text("item"),
			Disposition: DispositionKind(d.text("disposition")),
			Rationale:   d.text("rationale"),
			Touched:     d.ids("touched"),
		})
	}
	m.LogEntries = append(m.LogEntries, LogEntry{
		Meta:          meta,
		Skill:         f.text("skill"),
		Action:        Action(f.text("action")),
		Authorization: f.text("authorization"),
		Account:       f.text("account"),
		Touched:       f.ids("touched"),
		Dispositions:  dispositions,
	})
}
