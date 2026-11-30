package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/workflowtest"
)

func workflowDocument(kind, schema, title, rest string) string {
	return "---\ntype: Workflow " + kind + "\nschema: workflow/" + schema + "/1\ntitle: " + title + "\ndescription: d\ngenerated: {by: writing-plan/0.1.0, at: 2026-10-22T09:00:00+02:00}\n" + rest + "---\n"
}

// workflowBundle has a package with a close-out, two ordered items, and a
// waiting item without a package.
var workflowBundle = map[string]string{
	"plan.md":                     workflowDocument("Plan", "plan", "Invoice feed", ""),
	"close-out.md":                workflowDocument("Close-out Record", "close-out", "Close-out", "plan: plan\npackage: work/rollout-k3ne\nresult: met\ncriteria:\n  - {criterion: Live, status: met, evidence: e}\n"),
	"decisions/retention-7k2f.md": workflowDocument("Decision", "decision", "Retention", "state: open\nowner: Finance\n"),
	"work/rollout-k3ne.md":        workflowDocument("Work Item", "work-item", "Rollout", "kind: work-package\nreadiness: ready\n"),
	"work/portal-c5rt.md":         workflowDocument("Work Item", "work-item", "Portal", "kind: work-item\nparent: work/rollout-k3ne\nreadiness: ready\ndepends_on: [work/publish-m2qd]\n"),
	"work/publish-m2qd.md":        workflowDocument("Work Item", "work-item", "Publish", "kind: work-item\nparent: work/rollout-k3ne\nreadiness: ready\ncriteria:\n  - {id: c1, text: t, verification: v}\n"),
	"work/retire-q7wd.md":         workflowDocument("Work Item", "work-item", "Retire", "kind: work-item\nreadiness: waiting\nwaits_on: [decisions/retention-7k2f]\n"),
}

// workflowSchemas define every key the library reads and accept every
// document of the fixtures.
var workflowSchemas = workflowtest.Schemas()

type workflowPlugins struct {
	files map[string]string
	err   error
	asked string
}

func (p *workflowPlugins) Tree(store, name string) (artifact.Tree, error) {
	p.asked = store + " " + name
	var list []artifact.File
	for path, text := range p.files {
		list = append(list, artifact.File{Path: path, Content: []byte(text)})
	}
	tree, _ := artifact.NewTree(list)
	return tree, p.err
}

func runWorkflow(t *testing.T, host *oshosttest.Fake, plugins *workflowPlugins, out io.Writer, args ...string) error {
	t.Helper()
	ports := Ports{Reader: workflow.Reader{Host: host, Decoder: goyaml.New(), Plugins: plugins}, Out: out}
	root := NewRootCommand(ports)
	root.SetArgs(args)
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return root.Execute()
}

func workflowHost(files map[string]string) *oshosttest.Fake {
	host := oshosttest.New()
	host.WorkingDir = "/work"
	for path, text := range files {
		host.AddFile("/work/"+path, text, 0o644)
	}
	return host
}

func prefixed(prefix string, files map[string]string) map[string]string {
	out := map[string]string{}
	for path, text := range files {
		out[prefix+path] = text
	}
	return out
}

func TestStatusPrintsThePackages(t *testing.T) {
	var out strings.Builder
	plugins := &workflowPlugins{files: workflowSchemas}
	if err := runWorkflow(t, workflowHost(prefixed("plans/feed/", workflowBundle)), plugins, &out, "status", "plans/feed"); err != nil {
		t.Fatal(err)
	}
	want := `plans/feed: Invoice feed
  Package work/rollout-k3ne: Rollout (close-out: met)
    work/publish-m2qd  ready  defined  0/1  Publish
    work/portal-c5rt   ready  defined  0/0  Portal
      depends on work/publish-m2qd
  Work items without a package
    work/retire-q7wd  waiting  defined  0/0  Retire
      waits on decisions/retention-7k2f (open): Retention
`
	if out.String() != want {
		t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
	}
	if plugins.asked != " xonovex-workflow" {
		t.Errorf("plugin asked = %q, want the default plugin in the default store", plugins.asked)
	}
}

func TestStatusPrintsJSON(t *testing.T) {
	var out strings.Builder
	if err := runWorkflow(t, workflowHost(prefixed("plans/feed/", workflowBundle)), &workflowPlugins{files: workflowSchemas}, &out, "status", "--json", "plans/feed"); err != nil {
		t.Fatal(err)
	}
	var status workflow.Status
	if err := json.Unmarshal([]byte(out.String()), &status); err != nil || len(status.Bundles) != 1 || len(status.Bundles[0].Packages) != 2 {
		t.Fatalf("status = %+v, error %v", status, err)
	}
	for _, key := range []string{`"closeOut": "met"`, `"dependsOn": [`, `"waitsOn": [`, `"findings": []`, `"passed": 0`} {
		if !strings.Contains(out.String(), key) {
			t.Errorf("JSON lacks %s:\n%s", key, out.String())
		}
	}
}

func TestStatusPassesTheFlags(t *testing.T) {
	files := prefixed("plans/feed/", workflowBundle)
	for path, text := range prefixed("checkout/", workflowSchemas) {
		files[path] = text
	}
	files["extra/plan.schema.json"] = workflowtest.Schema("plan", "owners")
	plugins := &workflowPlugins{err: errors.New("not asked")}
	var out strings.Builder
	err := runWorkflow(t, workflowHost(files), plugins, &out, "status", "--skills", "checkout/skills", "--schemas", "extra", "plans/feed")
	if !errors.Is(err, workflow.ErrInvalid) || plugins.asked != "" {
		t.Errorf("error %v, plugin asked %q; want the added schema to fail the plan without the plugin", err, plugins.asked)
	}
	if !strings.HasPrefix(out.String(), "plans/feed: not valid\n  plan.md:") || !strings.Contains(out.String(), "owners") {
		t.Errorf("output =\n%s", out.String())
	}

	plugins = &workflowPlugins{files: workflowSchemas}
	if err := runWorkflow(t, workflowHost(prefixed("plans/feed/", workflowBundle)), plugins, io.Discard, "status", "--plugin", "other", "--store", "/s", "plans/feed"); err != nil || plugins.asked != "/s other" {
		t.Errorf("error %v, plugin asked %q", err, plugins.asked)
	}
}

func TestStatusOfAFamilyAndOfABundleWithoutWork(t *testing.T) {
	files := map[string]string{
		"fam/roadmap.md": workflowDocument("Roadmap", "roadmap", "Fam", "changes:\n  - {bundle: a, depends_on: []}\n  - {bundle: b, depends_on: [a]}\n"),
		"fam/a/notes.md": "---\ntype: Note\n---\n",
		"fam/a/log/2026-10-22-writing-plan-a2b3.md": workflowDocument("Log Entry", "log-entry", "Log", "skill: writing-plan\naction: Creation\n"),
		"fam/b/plan.md":                             workflowDocument("Plan", "plan", "B", ""),
		"fam/b/work/solo-k3ne.md":                   workflowDocument("Work Item", "work-item", "Solo", "kind: work-package\nreadiness: ready\n"),
		"fam/b/log/2026-10-22-writing-plan-a2b3.md": workflowDocument("Log Entry", "log-entry", "Log", "skill: writing-plan\naction: Creation\n"),
	}
	var out strings.Builder
	if err := runWorkflow(t, workflowHost(files), &workflowPlugins{files: workflowSchemas}, &out, "status", "fam"); err != nil {
		t.Fatal(err)
	}
	want := "fam/a\n  No work items\n\nfam/b: B\n  Package work/solo-k3ne: Solo\n    No work items\n"
	if out.String() != want {
		t.Errorf("output =\n%q\nwant\n%q", out.String(), want)
	}
}

func TestStatusOfAFamilyReportsTheRoadmapFindings(t *testing.T) {
	files := map[string]string{
		"fam/roadmap.md": workflowDocument("Roadmap", "roadmap", "Fam", "changes:\n  - {bundle: a, depends_on: [ghost]}\n"),
		"fam/a/notes.md": "---\ntype: Note\n---\n",
		"fam/a/log/2026-10-22-writing-plan-a2b3.md": workflowDocument("Log Entry", "log-entry", "Log", "skill: writing-plan\naction: Creation\n"),
		"fam/b/notes.md": "---\ntype: Note\n---\n",
		"fam/b/log/2026-10-22-writing-plan-a2b3.md": workflowDocument("Log Entry", "log-entry", "Log", "skill: writing-plan\naction: Creation\n"),
	}
	var out strings.Builder
	err := runWorkflow(t, workflowHost(files), &workflowPlugins{files: workflowSchemas}, &out, "status", "fam")
	if !errors.Is(err, workflow.ErrInvalid) {
		t.Errorf("error %v, want the invalid roadmap to fail the status", err)
	}
	want := "fam/roadmap.md: not valid\n" +
		"  roadmap.md:7: fail relation: member bundle is not listed in changes: b\n" +
		"  roadmap.md:8: fail relation: depends_on names no member bundle: ghost\n" +
		"\nfam/a\n  No work items\n\nfam/b\n  No work items\n"
	if out.String() != want {
		t.Errorf("output =\n%q\nwant\n%q", out.String(), want)
	}

	out.Reset()
	err = runWorkflow(t, workflowHost(files), &workflowPlugins{files: workflowSchemas}, &out, "status", "--json", "fam")
	var status workflow.Status
	if !errors.Is(err, workflow.ErrInvalid) || json.Unmarshal([]byte(out.String()), &status) != nil || status.Roadmap == nil || status.Roadmap.Valid || len(status.Roadmap.Findings) != 2 || status.Roadmap.Path != "fam/roadmap.md" {
		t.Errorf("error %v, status %+v\n%s", err, status, out.String())
	}
}

func TestStatusStopsOnOutdatedSchemas(t *testing.T) {
	var out strings.Builder
	plugins := &workflowPlugins{files: map[string]string{"skills/x/assets/schemas/plan.schema.json": workflowtest.Schema("plan")}}
	err := runWorkflow(t, workflowHost(prefixed("plans/feed/", workflowBundle)), plugins, &out, "status", "plans/feed")
	var outdated workflow.OutdatedSchemasError
	if !errors.As(err, &outdated) || outdated.Plugin != workflow.DefaultPlugin || out.Len() != 0 {
		t.Errorf("error %v, output %q; want the outdated schemas to stop the command before it prints", err, out.String())
	}
	if !strings.Contains(err.Error(), "update the xonovex-workflow plugin or name a skills directory") {
		t.Errorf("error %v does not name the plugin to update", err)
	}
}

func TestStatusLeavesAnErrorAfterTheCommandLineToTheCaller(t *testing.T) {
	plugins := &workflowPlugins{files: map[string]string{"skills/x/assets/schemas/plan.schema.json": workflowtest.Schema("plan")}}
	for _, c := range []struct {
		args  []string
		usage bool
	}{
		{[]string{"status", "plans/feed"}, false},
		{[]string{"status"}, true},
	} {
		root := NewRootCommand(Ports{Reader: workflow.Reader{Host: workflowHost(prefixed("plans/feed/", workflowBundle)), Decoder: goyaml.New(), Plugins: plugins}, Out: io.Discard})
		root.SetArgs(c.args)
		var output strings.Builder
		root.SetOut(&output)
		root.SetErr(&output)
		if err := root.Execute(); err == nil {
			t.Fatalf("%v: error = nil", c.args)
		}
		if got := strings.Contains(output.String(), "Usage:"); got != c.usage || (!c.usage && output.Len() != 0) {
			t.Errorf("%v printed %q; want the usage text %v and no error after the command line was read", c.args, output.String(), c.usage)
		}
	}
}

func TestStatusFailures(t *testing.T) {
	host := workflowHost(prefixed("plans/feed/", workflowBundle))
	if err := runWorkflow(t, host, &workflowPlugins{err: errors.New("not installed")}, io.Discard, "status", "plans/feed"); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("an uninstalled plugin: error %v", err)
	}
	for _, args := range [][]string{{"plans/feed"}, {"--json", "plans/feed"}} {
		err := runWorkflow(t, host, &workflowPlugins{files: workflowSchemas}, brokenWriter{}, append([]string{"status"}, args...)...)
		if err == nil || errors.Is(err, workflow.ErrInvalid) {
			t.Errorf("status %v to a broken writer: error %v, want the write failure", args, err)
		}
	}
	if err := runWorkflow(t, host, &workflowPlugins{files: workflowSchemas}, io.Discard, "status"); err == nil {
		t.Error("status without a bundle: error = nil")
	}
}

func TestStatusPrintsTheFindingsOfAValidRoadmap(t *testing.T) {
	var out strings.Builder
	status := workflow.Status{Roadmap: &workflow.Roadmap{Path: "fam/roadmap.md", Valid: true, Findings: []findings.Finding{{Path: "roadmap.md", Message: "a note"}}}}
	if err := printStatus(&out, status); err != nil || !strings.HasPrefix(out.String(), "fam/roadmap.md\n  ") {
		t.Errorf("output = %q, %v", out.String(), err)
	}
}
