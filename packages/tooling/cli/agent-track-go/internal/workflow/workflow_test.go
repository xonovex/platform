package workflow

import (
	"errors"
	iofs "io/fs"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/workflowtest"
)

const generated = "generated: {by: writing-plan/0.1.0, at: 2026-10-22T09:00:00+02:00}\n"

func document(kind, schema, title, rest string) string {
	return "---\ntype: Workflow " + kind + "\nschema: workflow/" + schema + "/1\ntitle: " + title + "\ndescription: d\n" + generated + rest + "---\n"
}

// sample is a bundle with a work package of two ordered items, one validated,
// a waiting item without a package, a close-out of the package and a log.
var sample = map[string]string{
	"plan.md":                             document("Plan", "plan", "Invoice feed", ""),
	"close-out.md":                        document("Close-out Record", "close-out", "Close-out", "plan: plan\npackage: work/rollout-k3ne\nresult: partly-met\ncriteria:\n  - {criterion: Feed is live, status: open, evidence: none}\n"),
	"decisions/retention-7k2f.md":         document("Decision", "decision", "Nightly retention", "state: open\nowner: Finance\n"),
	"work/rollout-k3ne.md":                document("Work Item", "work-item", "Rollout", "kind: work-package\nreadiness: ready\n"),
	"work/portal-c5rt.md":                 document("Work Item", "work-item", "Portal", "kind: work-item\nparent: work/rollout-k3ne\nreadiness: ready\ndepends_on: [work/publish-m2qd]\ncriteria:\n  - {id: c1, text: t, verification: v}\n"),
	"work/publish-m2qd.md":                document("Work Item", "work-item", "Publish", "kind: work-item\nparent: work/rollout-k3ne\nreadiness: ready\ncriteria:\n  - {id: c1, text: t, verification: v}\n  - {id: c2, text: t, verification: v}\n"),
	"work/retire-q7wd.md":                 document("Work Item", "work-item", "Retire", "kind: work-item\nreadiness: waiting\nwaits_on: [decisions/retention-7k2f]\ndepends_on: [work/publish-m2qd]\ncriteria:\n  - {id: c1, text: t, verification: v}\n"),
	"verdicts/publish-m2qd-a2b3.md":       document("Verdict", "verdict", "Verdict", "work: work/publish-m2qd\nworktree_hash: 3a3a3a3a3a3a3a3a3a3a3a3a3a3a3a3a3a3a3a3a\nsource: independent\nresults:\n  - {criterion: c1, result: pass, evidence: e}\n  - {criterion: c2, result: pass, evidence: e}\n"),
	"log/2026-10-22-writing-plan-a2b3.md": document("Log Entry", "log-entry", "Write the plan", "skill: writing-plan\naction: Creation\n"),
}

// schemas returns the schemas of workflowtest under prefix, with a plan
// schema that requires the keys required, so a key the plan lacks makes the
// bundle fail.
func schemas(prefix string, required ...string) map[string]string {
	out := map[string]string{}
	for p, text := range workflowtest.Schemas() {
		out[prefix+p] = text
	}
	if len(required) > 0 {
		out[prefix+path.Join(workflowtest.SchemaDirectory, "plan.schema.json")] = workflowtest.Schema("plan", required...)
	}
	return out
}

func addFiles(host *oshosttest.Fake, files map[string]string) *oshosttest.Fake {
	for p, text := range files {
		host.AddFile(p, text, 0o644)
	}
	return host
}

type plugins struct {
	tree artifact.Tree
	err  error
	asks []string
}

func (p *plugins) Tree(store, name string) (artifact.Tree, error) {
	p.asks = append(p.asks, store+" "+name)
	return p.tree, p.err
}

func pluginTree(t *testing.T, files map[string]string) artifact.Tree {
	t.Helper()
	var list []artifact.File
	for p, text := range files {
		list = append(list, artifact.File{Path: p, Content: []byte(text)})
	}
	tree, err := artifact.NewTree(list)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func newHost(root string, files map[string]string) *oshosttest.Fake {
	host := oshosttest.New()
	host.WorkingDir = "/work"
	for p, text := range files {
		host.AddFile(root+"/"+p, text, 0o644)
	}
	return host
}

func reader(host Host, p Plugins) Reader {
	return Reader{Host: host, Decoder: goyaml.New(), Plugins: p}
}

func TestStatusReportsThePackagesInOrder(t *testing.T) {
	source := &plugins{tree: pluginTree(t, schemas("", "title"))}
	status, err := reader(newHost("/work/plans/feed", sample), source).Status(Request{Bundle: "plans/feed", Plugin: DefaultPlugin, Store: "/store"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(source.asks, []string{"/store xonovex-workflow"}) {
		t.Errorf("plugin asks = %q", source.asks)
	}
	if !status.Valid() || len(status.Bundles) != 1 {
		t.Fatalf("status = %+v", status)
	}
	b := status.Bundles[0]
	if b.Path != "plans/feed" || b.Title != "Invoice feed" {
		t.Errorf("bundle = %q %q", b.Path, b.Title)
	}
	for _, f := range b.Findings {
		if strings.Contains(f.Message, "workflow/plan/1") {
			t.Errorf("the plan schema of the plugin did not apply: %v", f)
		}
	}
	want := []Package{
		{ID: "work/rollout-k3ne", Title: "Rollout", CloseOut: "partly-met", Items: []Item{
			{ID: "work/publish-m2qd", Title: "Publish", Readiness: "ready", Stage: "validated", Criteria: Criteria{Passed: 2, Total: 2}},
			{ID: "work/portal-c5rt", Title: "Portal", Readiness: "ready", Stage: "defined", Criteria: Criteria{Total: 1}, DependsOn: []string{"work/publish-m2qd"}},
		}},
		{Items: []Item{
			{ID: "work/retire-q7wd", Title: "Retire", Readiness: "waiting", Stage: "defined", Criteria: Criteria{Total: 1}, DependsOn: []string{"work/publish-m2qd"}, WaitsOn: []Decision{{ID: "decisions/retention-7k2f", Title: "Nightly retention", State: "open"}}},
		}},
	}
	if !reflect.DeepEqual(b.Packages, want) {
		t.Errorf("packages =\n%+v\nwant\n%+v", b.Packages, want)
	}
}

func TestStatusListsTheAcceptedCriteriaOfAnItem(t *testing.T) {
	files, err := workflowtest.Files("store-credit")
	if err != nil {
		t.Fatal(err)
	}
	status, err := reader(newHost("/work/plans/store-credit", files), &plugins{tree: pluginTree(t, schemas(""))}).Status(Request{Bundle: "plans/store-credit"})
	if err != nil || len(status.Bundles) != 1 || len(status.Bundles[0].Packages) != 1 {
		t.Fatalf("status = %+v, error %v", status, err)
	}
	want := []Item{{ID: "work/credit-api-c5rt", Title: "Store credit API", Readiness: "ready", Stage: "failing", Criteria: Criteria{Passed: 1, Total: 3}, Accepted: []string{"c2"}}}
	if got := status.Bundles[0].Packages[0].Items; !reflect.DeepEqual(got, want) {
		t.Errorf("items =\n%+v\nwant\n%+v", got, want)
	}
}

func TestStatusOfAnInvalidBundleHasFindingsAndNoPackages(t *testing.T) {
	host := newHost("/work/plans/feed", sample)
	host.AddFile("/work/extra/plan.schema.json", workflowtest.Schema("plan", "owners"), 0o644)
	source := &plugins{tree: pluginTree(t, schemas("", "title"))}
	status, err := reader(host, source).Status(Request{Bundle: "/work/plans/feed", Schemas: []string{"extra"}})
	if err != nil {
		t.Fatal(err)
	}
	b := status.Bundles[0]
	if status.Valid() || b.Valid || len(b.Packages) != 0 || b.Packages == nil || b.Title != "" {
		t.Fatalf("status = %+v", status)
	}
	found := false
	for _, f := range b.Findings {
		found = found || (f.Path == "plan.md" && strings.Contains(f.Message, "owners"))
	}
	if !found {
		t.Errorf("findings = %v, want the added schema to fail the plan", b.Findings)
	}
}

func TestStatusReadsTheSchemasOfASkillsDirectory(t *testing.T) {
	host := addFiles(newHost("/work/plans/feed", sample), schemas("/work/checkout/", "owners"))
	source := &plugins{err: errors.New("not asked")}
	status, err := reader(host, source).Status(Request{Bundle: "plans/feed", Skills: "checkout/skills"})
	if err != nil || status.Valid() || len(source.asks) != 0 {
		t.Errorf("status valid %v, error %v, plugin asks %q; want the checkout schema to fail the plan", status.Valid(), err, source.asks)
	}
}

func TestStatusOfAFamilyReportsEveryMember(t *testing.T) {
	files := map[string]string{"roadmap.md": document("Roadmap", "roadmap", "Fam", "changes:\n  - {bundle: a, depends_on: []}\n  - {bundle: b, depends_on: [a]}\n")}
	for p, text := range sample {
		files["b/"+p] = text
	}
	files["a/plan.md"] = "no frontmatter\n"
	files["a/log/2026-10-22-writing-plan-a2b3.md"] = sample["log/2026-10-22-writing-plan-a2b3.md"]
	status, err := reader(newHost("/work/plans/fam", files), &plugins{tree: pluginTree(t, schemas(""))}).Status(Request{Bundle: "plans/fam"})
	if err != nil || len(status.Bundles) != 2 {
		t.Fatalf("status = %+v, error %v", status, err)
	}
	if a, b := status.Bundles[0], status.Bundles[1]; a.Path != "plans/fam/a" || a.Valid || b.Path != "plans/fam/b" || !b.Valid || len(b.Packages) != 2 {
		t.Errorf("members = %+v", status.Bundles)
	}
	if r := status.Roadmap; r == nil || !r.Valid || r.Path != "plans/fam/roadmap.md" || r.Findings == nil || len(r.Findings) != 0 {
		t.Errorf("roadmap = %+v, want a valid roadmap without findings", r)
	}
	if status.Valid() {
		t.Error("a family with an invalid member is valid")
	}
}

func TestStatusOfAFamilyIsInvalidWhenOnlyTheRoadmapFails(t *testing.T) {
	files := map[string]string{"roadmap.md": document("Roadmap", "roadmap", "Fam", "changes: []\n")}
	for p, text := range sample {
		files["b/"+p] = text
	}
	status, err := reader(newHost("/work/plans/fam", files), &plugins{tree: pluginTree(t, schemas(""))}).Status(Request{Bundle: "plans/fam"})
	if err != nil || len(status.Bundles) != 1 || !status.Bundles[0].Valid {
		t.Fatalf("status = %+v, error %v", status, err)
	}
	if r := status.Roadmap; r == nil || r.Valid || status.Valid() {
		t.Errorf("roadmap = %+v, valid %v, want the unlisted member to fail the family", r, status.Valid())
	}
}

func TestStatusOfABundleWithoutFindingsListsNoFindings(t *testing.T) {
	status, err := reader(newHost("/work/b", map[string]string{"notes.md": "---\ntype: Note\n---\n"}), &plugins{tree: pluginTree(t, schemas(""))}).Status(Request{Bundle: "b"})
	if err != nil || len(status.Bundles) != 1 {
		t.Fatalf("status = %+v, error %v", status, err)
	}
	if b := status.Bundles[0]; !b.Valid || b.Findings == nil || len(b.Findings) != 0 || b.Title != "" || len(b.Packages) != 0 {
		t.Errorf("bundle = %+v", b)
	}
}

// failingHost fails one operation on one path, or Getwd.
type failingHost struct {
	*oshosttest.Fake
	noCwd bool
	stat  string
	dir   string
}

func (h failingHost) Getwd() (string, error) {
	if h.noCwd {
		return "", errors.New("no cwd")
	}
	return h.Fake.Getwd()
}

func (h failingHost) Stat(p string) (iofs.FileInfo, error) {
	if p == h.stat {
		return nil, errors.New("stat fault")
	}
	return h.Fake.Stat(p)
}

func (h failingHost) ReadDir(p string) ([]iofs.DirEntry, error) {
	if p == h.dir {
		return nil, errors.New("readdir fault")
	}
	return h.Fake.ReadDir(p)
}

func TestStatusErrors(t *testing.T) {
	tree := pluginTree(t, schemas("", "title"))
	host := func() *oshosttest.Fake {
		return addFiles(newHost("/work/plans/feed", sample), schemas("/work/checkout/", "title"))
	}
	tests := []struct {
		name    string
		host    Host
		plugins Plugins
		request Request
		message string
	}{
		{"no working directory", failingHost{Fake: host(), noCwd: true}, &plugins{tree: tree}, Request{Bundle: "plans/feed"}, "resolve current working directory: no cwd"},
		{"plugin not installed", host(), &plugins{err: errors.New(`plugin "xonovex-workflow" is not installed in /store`)}, Request{Bundle: "plans/feed", Plugin: DefaultPlugin}, `read the Workflow schemas of the xonovex-workflow plugin: plugin "xonovex-workflow" is not installed in /store; install the plugin or name a skills directory`},
		{"plugin without skills", host(), &plugins{tree: pluginTree(t, map[string]string{".claude-plugin/plugin.json": "{}"})}, Request{Bundle: "plans/feed"}, "skills"},
		{"missing skills directory", host(), &plugins{}, Request{Bundle: "plans/feed", Skills: "nope"}, "/work/nope"},
		{"missing added directory", host(), &plugins{tree: tree}, Request{Bundle: "plans/feed", Schemas: []string{"nope"}}, "read schema directory /work/nope"},
		{"missing bundle", host(), &plugins{tree: tree}, Request{Bundle: "plans/nope"}, "/work/plans/nope"},
		{"unreadable bundle", failingHost{Fake: host(), dir: "/work/plans/feed/work"}, &plugins{tree: tree}, Request{Bundle: "plans/feed"}, "readdir fault"},
		{"unreadable schema directory", failingHost{Fake: host(), stat: "/work/checkout/" + workflowtest.SchemaDirectory}, &plugins{}, Request{Bundle: "plans/feed", Skills: "/work/checkout/skills"}, "stat fault"},
		{"outdated schemas of the plugin", host(), &plugins{tree: pluginTree(t, map[string]string{"skills/writing-plan/assets/schemas/plan.schema.json": workflowtest.Schema("plan")})}, Request{Bundle: "plans/nope", Plugin: "other"}, "the Workflow schemas of the installed other plugin are older than this agent-track, which reads keys they do not define: Workflow Close-out Record (workflow/close-out/1): no loaded schema file declares workflow/close-out/1; "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, err := reader(tt.host, tt.plugins).Status(tt.request)
			if err == nil || !strings.Contains(err.Error(), tt.message) || status.Bundles != nil {
				t.Errorf("status %+v, error %v, want %q", status, err, tt.message)
			}
		})
	}
}

func TestFilesReportLinksAndDirectories(t *testing.T) {
	host := oshosttest.New()
	host.AddFile("/d/a.md", "abc", 0o644).AddDir("/d/sub").AddLink("/d/l.md", "a.md")
	disk := files{host}
	entries, err := disk.ReadDir("/d")
	want := []struct {
		name      string
		dir, link bool
	}{{"a.md", false, false}, {"l.md", false, true}, {"sub", true, false}}
	if err != nil || len(entries) != len(want) {
		t.Fatalf("entries %+v, error %v", entries, err)
	}
	for i, w := range want {
		if e := entries[i]; e.Name != w.name || e.IsDir != w.dir || e.IsLink != w.link {
			t.Errorf("entry %d = %+v, want %+v", i, e, w)
		}
	}
	if info, err := disk.Stat("/d/a.md"); err != nil || info.Size != 3 || info.IsDir {
		t.Errorf("Stat = %+v, %v", info, err)
	}
	if data, err := disk.ReadFile("/d/a.md"); err != nil || string(data) != "abc" {
		t.Errorf("ReadFile = %q, %v", data, err)
	}
	if _, err := disk.ReadDir("/nope"); !errors.Is(err, iofs.ErrNotExist) {
		t.Errorf("ReadDir of a missing directory = %v", err)
	}
	if _, err := disk.Stat("/nope"); !errors.Is(err, iofs.ErrNotExist) {
		t.Errorf("Stat of a missing path = %v", err)
	}
}
