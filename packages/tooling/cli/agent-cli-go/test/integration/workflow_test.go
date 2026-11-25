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

func TestWorkflowStatusReadsTheSchemasOfTheInstalledPlugin(t *testing.T) {
	env := newPluginEnvironment(t)
	output, err := env.run("workflow", "status", "--store", env.store, evalBundle(t))
	if exitCode(err) != 1 || !strings.Contains(output, "install the plugin or name a skills directory") {
		t.Fatalf("status without the plugin: %v\n%s", err, output)
	}

	output, _ = env.run("plugin", "install", workflowPlugin(t), "--store", env.store)
	if output, err := env.run("plugin", "install", workflowPlugin(t), "--store", env.store, "--approve-config-digest", digestOf(t, output)); err != nil {
		t.Fatalf("install: %v\n%s", err, output)
	}
	output, err = env.run("workflow", "status", "--store", env.store, evalBundle(t))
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

func TestWorkflowStatusOfAFamilyFromACheckout(t *testing.T) {
	env := newPluginEnvironment(t)
	family := filepath.Join(t.TempDir(), "fam")
	for _, member := range []string{"a", "b"} {
		if err := os.CopyFS(filepath.Join(family, member), os.DirFS(evalBundle(t))); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(family, "roadmap.md"), "# Roadmap\n", 0o644)
	writeFile(t, filepath.Join(family, "b", "plan.md"), "no frontmatter\n", 0o644)
	skills := filepath.Join(workflowPlugin(t), "skills")

	output, err := env.run("workflow", "status", "--skills", skills, family)
	if exitCode(err) != 1 || !strings.Contains(output, family+"/a: Invoice feed\n") || !strings.Contains(output, family+"/b: not valid\n  plan.md:1: fail okf: ") {
		t.Fatalf("status of the family: %v\n%s", err, output)
	}

	cmd := exec.Command(testBinary(t), "workflow", "status", "--skills", skills, "--json", filepath.Join(family, "a"))
	cmd.Env = isolatedEnv(env.home)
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
