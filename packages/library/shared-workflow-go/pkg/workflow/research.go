package workflow

// Question is one open question of a research file.
type Question struct {
	ID   string
	Text string
}

// PageCorrection is a correction that an existing page needs.
type PageCorrection struct {
	ID   string
	Page string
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
	PageCorrections []PageCorrection
	SkillsToConsult []string
}

func addResearch(m *Model, meta Meta, f fields) {
	var questions []Question
	for _, q := range f.objects("questions") {
		questions = append(questions, Question{ID: q.text("id"), Text: q.text("text")})
	}
	var corrections []PageCorrection
	for _, c := range f.objects("page_corrections") {
		corrections = append(corrections, PageCorrection{ID: c.text("id"), Page: c.text("page"), Text: c.text("text")})
	}
	m.Research = append(m.Research, Research{
		Meta:            meta,
		Subject:         f.text("subject"),
		Kind:            f.text("kind"),
		Roles:           f.texts("roles"),
		Questions:       questions,
		Corrects:        f.ids("corrects"),
		PageCorrections: corrections,
		SkillsToConsult: f.texts("skills_to_consult"),
	})
}
