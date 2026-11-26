package workflow

import "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"

// Repository is one repository a plan touches.
type Repository struct {
	Name     string
	Resource string
}

// SuccessCriterion is one success criterion of a plan. A close-out criterion
// and a work item cite it by ID.
type SuccessCriterion struct {
	ID   string
	Text string
}

// Plan is the Workflow Plan of a bundle, at plan.md.
type Plan struct {
	Meta
	Owners          []string
	Repositories    []Repository
	SuccessCriteria []SuccessCriterion
	SkillsToConsult []string
}

func addPlan(m *Model, meta Meta, f fields) {
	var repositories []Repository
	for _, r := range f.objects("repositories") {
		repositories = append(repositories, Repository{Name: r.text("name"), Resource: r.text("resource")})
	}
	var criteria []SuccessCriterion
	for _, c := range f.objects("success_criteria") {
		criteria = append(criteria, SuccessCriterion{ID: c.text("id"), Text: c.text("text")})
	}
	m.Plan = &Plan{Meta: meta, Owners: f.texts("owners"), Repositories: repositories, SuccessCriteria: criteria, SkillsToConsult: f.texts("skills_to_consult")}
}

func less(a, b ConceptID) bool { return ecma.Less(string(a), string(b)) }
