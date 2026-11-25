package workflow

// Task is one task an implementation split a work item into.
type Task struct {
	ID      string
	Concern string
	Summary string
}

// DecisionNote ties a decision to the place in the code it shaped.
type DecisionNote struct {
	Decision ConceptID
	Location string
	Note     string
}

// CheckRun is one check an implementation ran and its result.
type CheckRun struct {
	Command string
	Result  string
}

// ImplementationNotes are the Workflow Implementation Notes of a work item.
type ImplementationNotes struct {
	Meta
	Work          ConceptID
	Worktree      string
	Branch        string
	Tasks         []Task
	DecisionNotes []DecisionNote
	Checks        []CheckRun
}

func addImplementationNotes(m *Model, meta Meta, f fields) {
	notes := ImplementationNotes{Meta: meta, Work: f.id("work"), Worktree: f.text("worktree"), Branch: f.text("branch")}
	for _, t := range f.objects("tasks") {
		notes.Tasks = append(notes.Tasks, Task{ID: t.text("id"), Concern: t.text("concern"), Summary: t.text("summary")})
	}
	for _, d := range f.objects("decision_notes") {
		notes.DecisionNotes = append(notes.DecisionNotes, DecisionNote{Decision: d.id("decision"), Location: d.text("location"), Note: d.text("note")})
	}
	for _, c := range f.objects("checks") {
		notes.Checks = append(notes.Checks, CheckRun{Command: c.text("command"), Result: c.text("result")})
	}
	m.ImplementationNotes = append(m.ImplementationNotes, notes)
}
