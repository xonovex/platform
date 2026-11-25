package bundle_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

const header = "generated: {by: skill/1, at: 2026-10-20T10:00:00Z}\n"

func plan(version string) okf.File {
	return okf.File{Path: "plan.md", Text: "---\ntype: Workflow Plan\nschema: workflow/plan/" + version + "\ntitle: Plan\n" + header + "---\n# Objective\n"}
}

func work(extra string) okf.File {
	return okf.File{Path: "work/w-aaaa.md", Text: "---\ntype: Workflow Work Item\nschema: workflow/work-item/1\ntitle: Item\n" + header + "kind: work-item\n" + extra + "---\n"}
}

func codes(list []findings.Finding) []string {
	var out []string
	for _, f := range list {
		out = append(out, string(f.Level)+" "+f.Code+" "+f.Path)
	}
	return out
}

func TestRead(t *testing.T) {
	tests := []struct {
		name     string
		files    []okf.File
		sources  []schema.Source
		model    bool
		findings []string
	}{
		{
			name:     "a model with warnings for the schemas it cannot find",
			files:    []okf.File{plan("1"), work("readiness: ready\n")},
			model:    true,
			findings: []string{"warn schema plan.md", "warn schema work/w-aaaa.md"},
		},
		{
			name:  "a clean bundle has no finding",
			files: []okf.File{{Path: "notes/free.md", Text: "---\ntype: Note\n---\n"}},
			model: true,
		},
		{
			name:     "a failing check leaves no model",
			files:    []okf.File{plan("1"), work("readiness: waiting\n")},
			findings: []string{"warn schema plan.md", "warn schema work/w-aaaa.md", "fail relation work/w-aaaa.md"},
		},
		{
			name:     "a file that breaks the format leaves no model",
			files:    []okf.File{{Path: "plan.md", Text: "no frontmatter\n"}},
			findings: []string{"fail okf plan.md"},
		},
		{
			name:     "a broken schema file leaves no model",
			files:    []okf.File{plan("1")},
			sources:  []schema.Source{{File: "s/plan.schema.json", Text: "{"}},
			findings: []string{"warn schema plan.md", "fail schema-file s/plan.schema.json"},
		},
		{
			name:     "a schema version the model does not read leaves no model",
			files:    []okf.File{plan("2")},
			findings: []string{"fail model plan.md", "warn schema plan.md"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := bundle.Read(okf.Source{Files: tt.files}, schema.Build(tt.sources), goyaml.New())
			if (result.Model != nil) != tt.model {
				t.Errorf("model %v, want present %v", result.Model, tt.model)
			}
			got := codes(result.Findings)
			if len(got) != len(tt.findings) {
				t.Fatalf("findings %v, want %v", got, tt.findings)
			}
			for i := range got {
				if got[i] != tt.findings[i] {
					t.Errorf("findings %v, want %v", got, tt.findings)
					break
				}
			}
		})
	}
}

func TestReadDecodesTheModel(t *testing.T) {
	result := bundle.Read(okf.Source{Files: []okf.File{plan("1"), work("readiness: ready\n")}}, schema.Build(nil), goyaml.New())
	if result.Model == nil || result.Model.Plan == nil || len(result.Model.WorkItems) != 1 {
		t.Fatalf("model %+v", result.Model)
	}
	if result.Model.WorkItems[0].Readiness != "ready" || result.Model.Plan.Header.Title != "Plan" {
		t.Errorf("model %+v", result.Model)
	}
}

func TestReadSortsFindingsAndKeepsLevels(t *testing.T) {
	result := bundle.Read(okf.Source{Files: []okf.File{plan("1"), work("readiness: ready\n")}}, schema.Build(nil), goyaml.New())
	for _, f := range result.Findings {
		if f.Check != report.Check || f.Level != findings.Warn {
			t.Errorf("finding %+v", f)
		}
	}
}
