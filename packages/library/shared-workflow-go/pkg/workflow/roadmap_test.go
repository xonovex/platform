package workflow_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func roadmapOf(text string) okf.Document {
	return okf.Load(okf.Source{Files: []okf.File{{Path: "roadmap.md", Text: text}}}, goyaml.New()).Documents[0]
}

func TestDecodeRoadmap(t *testing.T) {
	d := roadmapOf(doc("Workflow Roadmap", "workflow/roadmap/1", "changes:\n  - bundle: b\n    depends_on: [a]\n  - bundle: a\n    depends_on: []\n"))
	roadmap, found := workflow.DecodeRoadmap(d)
	if len(found) != 0 || roadmap == nil {
		t.Fatalf("roadmap %+v findings %v", roadmap, found)
	}
	want := []workflow.RoadmapChange{{Bundle: "b", DependsOn: []string{"a"}}, {Bundle: "a"}}
	if !reflect.DeepEqual(roadmap.Changes, want) {
		t.Errorf("changes %+v, want %+v", roadmap.Changes, want)
	}
	if roadmap.ID != "roadmap" || roadmap.Path != "roadmap.md" || roadmap.Header.Type != "Workflow Roadmap" || roadmap.Metadata().ID != "roadmap" {
		t.Errorf("meta %+v", roadmap.Meta)
	}
}

func TestDecodeRoadmapRefusesWhatItCannotRead(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		message string
	}{
		{"another type", doc("Workflow Plan", "workflow/plan/1", ""), "the roadmap of a family must be a Workflow Roadmap, not Workflow Plan"},
		{"no type", "no frontmatter\n", "the roadmap of a family must be a Workflow Roadmap, not "},
		{"another version", doc("Workflow Roadmap", "workflow/roadmap/2", "changes: []\n"), "this library reads workflow/roadmap/1, not workflow/roadmap/2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			roadmap, found := workflow.DecodeRoadmap(roadmapOf(tt.text))
			if roadmap != nil || len(found) != 1 || found[0].Code != report.Model || found[0].Path != "roadmap.md" || found[0].Message != tt.message {
				t.Errorf("roadmap %+v findings %v", roadmap, found)
			}
		})
	}
}
