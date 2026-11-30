package workflow

import (
	"errors"
	"path"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/contract"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/workflowtest"
)

func TestOutdatedSchemasNameEachSchemaOnceWithItsKeys(t *testing.T) {
	err := OutdatedSchemasError{Plugin: DefaultPlugin, Gaps: []contract.Gap{
		{Type: "Workflow Plan", Schema: "workflow/plan/1", Key: "title", Problem: contract.KeyUndefined},
		{Type: "Workflow Decision", Schema: "workflow/decision/1", Problem: contract.SchemaUnusable},
		{Type: "Workflow Plan", Schema: "workflow/plan/1", Key: "success_criteria[].id", Problem: contract.KeyUndefined},
		{Type: "Workflow Roadmap", Schema: "workflow/roadmap/1", Problem: contract.SchemaMissing},
	}}
	want := "the Workflow schemas of the installed xonovex-workflow plugin are older than this agent-track, which reads keys they do not define: " +
		"Workflow Plan (workflow/plan/1) lacks title, success_criteria[].id; " +
		contract.Gap{Type: "Workflow Decision", Schema: "workflow/decision/1", Problem: contract.SchemaUnusable}.String() + "; " +
		"Workflow Roadmap (workflow/roadmap/1): no loaded schema file declares workflow/roadmap/1; " +
		"update the xonovex-workflow plugin or name a skills directory that defines them"
	if got := err.Error(); got != want {
		t.Errorf("message =\n%s\nwant\n%s", got, want)
	}
}

func TestOutdatedSchemasOfASkillsDirectoryNameItAndTheAddedDirectories(t *testing.T) {
	files := schemas("/work/checkout/")
	keys := map[string]bool{}
	for _, document := range workflow.ReadKeys() {
		if document.Schema == "workflow/plan/1" {
			for _, key := range document.Keys {
				keys[key] = true
			}
		}
	}
	files["/work/checkout/"+path.Join(workflowtest.SchemaDirectory, "plan.schema.json")] = `{"$id": "workflow/plan/1", "type": "object"}`
	host := addFiles(newHost("/work/plans/feed", sample), files)
	host.AddDir("/work/extra")
	_, err := reader(host, &plugins{err: errors.New("not asked")}).Status(Request{Bundle: "plans/nope", Skills: "checkout/skills", Schemas: []string{"extra"}})
	var outdated OutdatedSchemasError
	if !errors.As(err, &outdated) || outdated.Skills != "/work/checkout/skills" || len(outdated.Added) != 1 || outdated.Added[0] != "/work/extra" {
		t.Fatalf("error %v (%+v), want the outdated schemas of the skills directory", err, outdated)
	}
	if len(outdated.Gaps) != len(keys) {
		t.Errorf("gaps %+v, want one for each of the %d plan keys", outdated.Gaps, len(keys))
	}
	if !strings.HasPrefix(err.Error(), "the Workflow schemas of the skills directory /work/checkout/skills with the added directories /work/extra are older than this agent-track") {
		t.Errorf("message %q does not name the skills directory and the added directories", err)
	}
}
