package workflowtest

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/contract"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func TestTheSchemasDefineEveryKeyTheLibraryReads(t *testing.T) {
	schemas := Schemas()
	if len(schemas) != len(workflow.ReadKeys()) {
		t.Errorf("%d schemas for %d document types", len(schemas), len(workflow.ReadKeys()))
	}
	registry, err := open.Registry(open.Directories{}, open.Directories{Files: memfs.New(schemas), Paths: []string{SchemaDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	if gaps := contract.Check(registry, workflow.ReadKeys()); len(gaps) != 0 {
		t.Errorf("gaps = %+v", gaps)
	}
}

func TestSchemaRequiresTheKeysItNames(t *testing.T) {
	var plan map[string]any
	if err := json.Unmarshal([]byte(Schema("plan", "owners")), &plan); err != nil {
		t.Fatal(err)
	}
	if plan["$id"] != "workflow/plan/1" || !reflect.DeepEqual(plan["required"], []any{"owners"}) {
		t.Errorf("plan schema = %v", plan)
	}
	if Schema("nothing") != "" {
		t.Error("a schema for a name the library does not read")
	}
}

func TestFilesOfTheFixtures(t *testing.T) {
	files, err := Files("shop")
	if err != nil || files["roadmap.md"] == "" || files["payments-api/plan.md"] == "" {
		t.Errorf("files %v, error %v", len(files), err)
	}
	if _, err := Files("nothing"); err == nil {
		t.Error("files of a fixture that does not exist")
	}
}
