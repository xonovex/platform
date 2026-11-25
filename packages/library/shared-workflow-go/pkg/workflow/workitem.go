package workflow

// Kind tells a work package from a work item.
type Kind string

const (
	// WorkPackage groups work items through their parent key.
	WorkPackage Kind = "work-package"
	// Item is one deliverable unit of work with acceptance criteria.
	Item Kind = "work-item"
)

// Readiness tells whether work can start.
type Readiness string

const (
	// Ready is work that can start now.
	Ready Readiness = "ready"
	// Waiting is work that waits on the decisions in WaitsOn.
	Waiting Readiness = "waiting"
)

// Criterion is one acceptance criterion of a work item and how to verify it.
type Criterion struct {
	ID           string
	Text         string
	Verification string
}

// WorkItem is a Workflow Work Item: a work package or a work item. Parent is
// empty for a work item outside a package file.
type WorkItem struct {
	Meta
	Kind            Kind
	Parent          ConceptID
	Team            string
	Repository      string
	Readiness       Readiness
	WaitsOn         []ConceptID
	DependsOn       []ConceptID
	Decisions       []ConceptID
	Criteria        []Criterion
	SkillsToConsult []string
}

func addWorkItem(m *Model, meta Meta, f fields) {
	var criteria []Criterion
	for _, c := range f.objects("criteria") {
		criteria = append(criteria, Criterion{ID: c.text("id"), Text: c.text("text"), Verification: c.text("verification")})
	}
	m.WorkItems = append(m.WorkItems, WorkItem{
		Meta:            meta,
		Kind:            Kind(f.text("kind")),
		Parent:          f.id("parent"),
		Team:            f.text("team"),
		Repository:      f.text("repository"),
		Readiness:       Readiness(f.text("readiness")),
		WaitsOn:         f.ids("waits_on"),
		DependsOn:       f.ids("depends_on"),
		Decisions:       f.ids("decisions"),
		Criteria:        criteria,
		SkillsToConsult: f.texts("skills_to_consult"),
	})
}
