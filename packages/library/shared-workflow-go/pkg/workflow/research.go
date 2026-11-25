package workflow

// Question is one open question of a research file.
type Question struct {
	ID   string
	Text string
}

// Research is a Workflow Research file.
type Research struct {
	Meta
	Subject         string
	Kind            string
	Roles           []string
	Questions       []Question
	Corrects        []ConceptID
	SkillsToConsult []string
}

func addResearch(m *Model, meta Meta, f fields) {
	var questions []Question
	for _, q := range f.objects("questions") {
		questions = append(questions, Question{ID: q.text("id"), Text: q.text("text")})
	}
	m.Research = append(m.Research, Research{
		Meta:            meta,
		Subject:         f.text("subject"),
		Kind:            f.text("kind"),
		Roles:           f.texts("roles"),
		Questions:       questions,
		Corrects:        f.ids("corrects"),
		SkillsToConsult: f.texts("skills_to_consult"),
	})
}

// Critique is a Workflow Critique of a plan.
type Critique struct {
	Meta
	Plan   ConceptID
	Lenses []string
	Blind  bool
}

func addCritique(m *Model, meta Meta, f fields) {
	m.Critiques = append(m.Critiques, Critique{Meta: meta, Plan: f.id("plan"), Lenses: f.texts("lenses"), Blind: f.flag("blind")})
}
