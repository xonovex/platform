//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact/source"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin/store"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
)

// workflowPlugin is the workflow plugin of this repository, whose skills carry
// the Workflow schemas and the eval bundles.
func workflowPlugin(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "runtime", "plugin", "plugin-workflow"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func evalBundle(t *testing.T) string {
	t.Helper()
	return filepath.Join(workflowPlugin(t), "skills", "defining-work-items", "evals", "files", "writes-an-approved-cut-under-an-existing-package", "plans", "invoice-feed")
}

// installWorkflowPlugin stores the workflow plugin in the plugin store at dir
// and locks its digest, as an install leaves it.
func installWorkflowPlugin(t *testing.T, dir string) {
	t.Helper()
	host := oshost.New(os.Stdin, os.Stdout, os.Stderr)
	tree, err := source.ReadTree(host, workflowPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	plugins, err := store.New(host, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := plugins.Update(func(edit store.Edit) error { return edit.Put(tree) }); err != nil {
		t.Fatal(err)
	}
	record := plugin.Locked{Name: workflow.DefaultPlugin, Version: "0.0.0", Source: workflowPlugin(t), Digest: tree.Digest()}
	if err := plugins.Update(func(edit store.Edit) error { return edit.SaveLock(plugin.EmptyLock().With(record)) }); err != nil {
		t.Fatal(err)
	}
}

func TestStatusReadsTheSchemasOfTheInstalledPlugin(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "store")
	output, err := run(t, home, "status", "--store", dir, evalBundle(t))
	if exitCode(err) != 1 || !strings.Contains(output, "install the plugin or name a skills directory") {
		t.Fatalf("status without the plugin: %v\n%s", err, output)
	}

	installWorkflowPlugin(t, dir)
	output, err = run(t, home, "status", "--store", dir, evalBundle(t))
	if err != nil {
		t.Fatalf("status: %v\n%s", err, output)
	}
	for _, want := range []string{
		": Invoice feed\n",
		"  Package work/invoice-feed-rollout-k3ne: Invoice feed rollout\n    No work items\n",
		"    work/retire-nightly-export-q7wd   waiting  defined  0/1  Retire the nightly export\n",
		"      waits on decisions/nightly-retention-7k2f (open): Nightly retention\n",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("status lacks %q:\n%s", want, output)
		}
	}
}

func TestStatusOfAFamilyFromACheckout(t *testing.T) {
	home := t.TempDir()
	family := filepath.Join(t.TempDir(), "fam")
	for _, member := range []string{"a", "b"} {
		if err := os.CopyFS(filepath.Join(family, member), os.DirFS(evalBundle(t))); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(family, "roadmap.md"), "# Roadmap\n", 0o644)
	writeFile(t, filepath.Join(family, "b", "plan.md"), "no frontmatter\n", 0o644)
	skills := filepath.Join(workflowPlugin(t), "skills")

	output, err := run(t, home, "status", "--skills", skills, family)
	if exitCode(err) != 1 || !strings.Contains(output, family+"/a: Invoice feed\n") || !strings.Contains(output, family+"/b: not valid\n  plan.md:1: fail okf: ") {
		t.Fatalf("status of the family: %v\n%s", err, output)
	}

	cmd := exec.Command(testBinary(t), "status", "--skills", skills, "--json", filepath.Join(family, "a"))
	cmd.Env = isolatedEnv(home)
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("status --json: %v\n%s", err, stdout)
	}
	var status struct {
		Bundles []struct {
			Valid    bool `json:"valid"`
			Packages []struct {
				ID string `json:"id"`
			} `json:"packages"`
		} `json:"bundles"`
	}
	if err := json.Unmarshal(stdout, &status); err != nil || len(status.Bundles) != 1 || !status.Bundles[0].Valid || len(status.Bundles[0].Packages) != 2 || status.Bundles[0].Packages[0].ID != "work/invoice-feed-rollout-k3ne" {
		t.Errorf("status --json = %+v, %v\n%s", status, err, stdout)
	}
}

// workflowFixtures is the directory that holds the fixture bundles of the unit
// tests under plans/, so a status run from it prints the paths the goldens
// hold.
func workflowFixtures(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "internal", "workflow", "workflowtest", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestStatusKeepsItsOutputUnderThePluginSchemas reads the fixtures
// under the schemas of the workflow plugin and compares the output with the
// goldens the unit tier records under the schemas of workflowtest.
func TestStatusKeepsItsOutputUnderThePluginSchemas(t *testing.T) {
	skills := filepath.Join(workflowPlugin(t), "skills")
	goldens := filepath.Join("..", "..", "internal", "cmd", "testdata", "status")
	for _, fixture := range []string{"order-refunds", "shop"} {
		for _, format := range []string{"txt", "json"} {
			t.Run(fixture+"."+format, func(t *testing.T) {
				args := []string{"status", "--skills", skills}
				if format == "json" {
					args = append(args, "--json")
				}
				cmd := exec.Command(testBinary(t), append(args, "plans/"+fixture)...)
				cmd.Dir = workflowFixtures(t)
				cmd.Env = isolatedEnv(t.TempDir())
				stdout, err := cmd.Output()
				if err != nil {
					t.Fatalf("status: %v\n%s", err, stdout)
				}
				want, err := os.ReadFile(filepath.Join(goldens, fixture+"."+format))
				if err != nil {
					t.Fatal(err)
				}
				if string(stdout) != string(want) {
					t.Errorf("status =\n%s\nwant\n%s", stdout, want)
				}
			})
		}
	}
}

func TestStatusStopsOnSchemasThatLackAKey(t *testing.T) {
	skills := filepath.Join(t.TempDir(), "skills")
	if err := os.CopyFS(skills, os.DirFS(filepath.Join(workflowPlugin(t), "skills"))); err != nil {
		t.Fatal(err)
	}
	verdict := filepath.Join(skills, "validating-work-item", "assets", "schemas", "verdict.schema.json")
	data, err := os.ReadFile(verdict)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	delete(schema["properties"].(map[string]any), "source")
	var required []any
	for _, key := range schema["required"].([]any) {
		if key != "source" {
			required = append(required, key)
		}
	}
	schema["required"] = required
	if data, err = json.Marshal(schema); err != nil {
		t.Fatal(err)
	}
	writeFile(t, verdict, string(data), 0o644)

	home := t.TempDir()
	for _, bundle := range []string{evalBundle(t), filepath.Join(t.TempDir(), "no-bundle")} {
		output, err := run(t, home, "status", "--skills", skills, bundle)
		if exitCode(err) != 1 {
			t.Fatalf("status of %s: %v\n%s", bundle, err, output)
		}
		for _, want := range []string{
			"the Workflow schemas of the skills directory " + skills + " are older than this agent-track",
			"Workflow Verdict (workflow/verdict/1) lacks source",
			"update the xonovex-workflow plugin",
		} {
			if !strings.Contains(output, want) {
				t.Errorf("status of %s lacks %q:\n%s", bundle, want, output)
			}
		}
		if strings.Contains(output, "Invoice feed") || strings.Contains(output, "no-bundle") {
			t.Errorf("status of %s read the bundle:\n%s", bundle, output)
		}
	}
	for _, command := range []string{"status", "serve"} {
		output, err := run(t, home, command, "--skills", skills, evalBundle(t))
		if exitCode(err) != 1 || strings.Count(output, "lacks source") != 1 || strings.Contains(output, "Usage:") {
			t.Errorf("%s: %v; want the error printed once and no usage text:\n%s", command, err, output)
		}
	}
}
