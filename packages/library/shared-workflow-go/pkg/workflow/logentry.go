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

// LogEntry is a Workflow Log Entry: one skill run.
type LogEntry struct {
	Meta
	Skill         string
	Action        Action
	Authorization string
	Account       string
	Touched       []ConceptID
}

func addLogEntry(m *Model, meta Meta, f fields) {
	m.LogEntries = append(m.LogEntries, LogEntry{
		Meta:          meta,
		Skill:         f.text("skill"),
		Action:        Action(f.text("action")),
		Authorization: f.text("authorization"),
		Account:       f.text("account"),
		Touched:       f.ids("touched"),
	})
}
