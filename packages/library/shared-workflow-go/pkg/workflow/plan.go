package workflow

import "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"

// Repository is one repository a plan touches.
type Repository struct {
	Name     string
	Resource string
}

// Plan is the Workflow Plan of a bundle, at plan.md.
type Plan struct {
	Meta
	Owners          []string
	Repositories    []Repository
	SkillsToConsult []string
}

func addPlan(m *Model, meta Meta, f fields) {
	var repositories []Repository
	for _, r := range f.objects("repositories") {
		repositories = append(repositories, Repository{Name: r.text("name"), Resource: r.text("resource")})
	}
	m.Plan = &Plan{Meta: meta, Owners: f.texts("owners"), Repositories: repositories, SkillsToConsult: f.texts("skills_to_consult")}
}

func less(a, b ConceptID) bool { return ecma.Less(string(a), string(b)) }
