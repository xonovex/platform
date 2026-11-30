package screen

import (
	"path"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/workflowtest"
)

var (
	// now is the instant of every read; every log entry of the fixtures is
	// older.
	now = time.Date(2026, time.November, 20, 12, 0, 0, 0, time.UTC)
	// checked is the instant of the tree checks of the fixtures.
	checked = time.Date(2026, time.November, 20, 11, 15, 0, 0, time.UTC)
)

// readOf reads the files of a bundle in memory under the schemas of
// workflowtest, as the reader does on the host.
func readOf(t *testing.T, at, name string, files map[string]string) snapshot.Read {
	t.Helper()
	stored := map[string]string{}
	for p, text := range workflowtest.Schemas() {
		stored[p] = text
	}
	for p, text := range files {
		stored[path.Join("bundle", p)] = text
	}
	disk := memfs.New(stored)
	registry, err := open.Registry(open.Directories{}, open.Directories{Files: disk, Paths: []string{workflowtest.SchemaDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	source, result, err := open.Bundle(disk, goyaml.New(), "bundle", registry)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot.Read{Path: at, Name: name, Source: source, Result: result, Times: map[string]time.Time{}}
}

func fixture(t *testing.T, name string) map[string]string {
	t.Helper()
	files, err := workflowtest.Files(name)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// hostile is a body that tries every way of getting markup, script or a
// leaking link into a page.
const hostile = `# Decision

<script>alert("body")</script>

<div onclick="steal()">A block of raw HTML.</div>

Inline <b onmouseover="steal()">markup</b> and a [script link](javascript:alert(1)).

A [link to another site](https://example.com/page), an autolink <https://example.org>, a [mail](mailto:dana@example.com), a [protocol-relative link](//example.net/x) and a [link of another scheme](ftp://example.com/file).

A [link to the plan](../plan.md), to [the research section](../research/), to [a heading](#reason), to [the index](../index.md), to [the log](../log.md), to [a missing file](../decisions/missing-x1y2.md), to [the root](/plan.md) and to [the outside](../../other/plan.md).

![The flow](../diagrams/flow.svg)

![The order](../diagrams/order.png)

![The source](../diagrams/flow.puml)

![Another site](https://example.com/tracker.png)

![A missing diagram](../diagrams/gone.svg)

# Reason

Because.
`

// files are the files of order-refunds with a document of every type the
// fixture lacks: deliveries of the API item, a close-out record, research
// that corrects the first research, a superseded decision, a deprecated work
// package, an extension document and a decision whose body is hostile.
func files(t *testing.T) map[string]string {
	t.Helper()
	files := fixture(t, "order-refunds")
	add := map[string]string{
		"decisions/hostile-hst2.md":             "---\ntype: Workflow Decision\nschema: workflow/decision/1\ntitle: A <hostile> decision\ndescription: Its body tries to inject markup.\ngenerated: {by: settling-questions/7.0.0, at: 2026-11-09T11:00:00Z}\nverified: {by: human:dana, at: 2026-11-09T12:00:00Z}\nstate: settled\nowner: payments\nsupersedes: [decisions/old-window-awz4]\nanswers:\n  - {research: research/refund-sources-4hki, question: refund-window}\n---\n" + hostile,
		"decisions/old-window-awz4.md":          "---\ntype: Workflow Decision\nschema: workflow/decision/1\ntitle: The old refund window\ndescription: Replaced.\ngenerated: {by: settling-questions/7.0.0, at: 2026-11-09T09:00:00Z}\nstatus: deprecated\nstate: settled\nowner: payments\nsuperseded_by: decisions/hostile-hst2\nanswers: []\n---\n# Decision\n\nThirty days.\n",
		"research/refund-sources-again-r2d2.md": "---\ntype: Workflow Research\nschema: workflow/research/1\ntitle: Refund sources again\ndescription: Corrects the first research.\ngenerated: {by: researching-change/7.0.0, at: 2026-11-10T09:00:00Z}\nsubject: Refunds\nkind: feature\nroles: [producer]\ncorrects: [research/early-sources-abc2]\nquestions: []\nskills_to_consult: [researching-change]\n---\n# Findings\n\nThe first research missed the ledger.\n",
		"research/early-sources-abc2.md":        "---\ntype: Workflow Research\nschema: workflow/research/1\ntitle: Early refund sources\ndescription: The first look.\ngenerated: {by: researching-change/7.0.0, at: 2026-11-07T09:00:00Z}\nsubject: Refunds\nkind: feature\nquestions: []\n---\n# Findings\n\nThe support desk refunds.\n",
		"work/refund-bundle-p4kg.md":            "---\ntype: Workflow Work Item\nschema: workflow/work-item/1\ntitle: Refund package\ndescription: Groups the refund work.\ngenerated: {by: defining-work-items/7.0.0, at: 2026-11-12T10:00:00Z}\nstatus: deprecated\nkind: work-package\nteam: payments\nrepository: shop-app\nreadiness: ready\n---\n# Objective\n\nGroups.\n",
		"deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm.md": "---\ntype: Workflow Commit Message\nschema: workflow/commit-message/1\ntitle: Rename the refund module\ndescription: The rename.\ngenerated: {by: preparing-delivery/7.0.0, at: 2026-11-16T10:00:00Z}\nwork: work/refund-api-k3ne\nbranch: feature/refund-api\npaths: [src/refunds.ts, src/refund.ts]\n---\nrefactor(refunds): rename the refund module\n",
		"deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt.md":           "---\ntype: Workflow Commit Message\nschema: workflow/commit-message/1\ntitle: Commit message of refund-api-k3ne\ndescription: The commit.\ngenerated: {by: preparing-delivery/7.0.0, at: 2026-11-16T10:00:00Z}\nwork: work/refund-api-k3ne\nbranch: feature/refund-api\nfollows: deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm\n---\nfeat(refunds): start a refund <now>\n\nThe body *stays* text.\n",
		"deliveries/refund-api-k3ne/pull-request.md":                                  "---\ntype: Workflow Pull Request Description\nschema: workflow/pull-request/1\ntitle: Pull request of refund-api-k3ne\ndescription: The pull request.\ngenerated: {by: preparing-delivery/7.0.0, at: 2026-11-16T10:00:00Z}\nwork: work/refund-api-k3ne\nbase: main\nhead: feature/refund-api\nverdict: verdicts/refund-api-k3ne\nverdict_matches: true\n---\n# Summary\n\nStarts refunds.\n",
		"deliveries/refund-api-k3ne/comments/wnd4.md":                                 "---\ntype: Workflow Inline Comment\nschema: workflow/inline-comment/1\ntitle: Why the window is fourteen days\ndescription: A comment.\ngenerated: {by: preparing-delivery/7.0.0, at: 2026-11-16T10:00:00Z}\nwork: work/refund-api-k3ne\npath: src/refund.ts\nline: 12\nside: right\nmarker: window\nlabel: decision\ndecision: decisions/refund-window-7k2f\n---\nThe window follows the decision.\n",
		"deliveries/refund-api-k3ne/comments/nte5.md":                                 "---\ntype: Workflow Inline Comment\nschema: workflow/inline-comment/1\ntitle: A note\ndescription: A note.\ngenerated: {by: preparing-delivery/7.0.0, at: 2026-11-16T10:00:00Z}\nwork: work/refund-api-k3ne\npath: src/refund.ts\nline: 20\nside: left\nmarker: note\nlabel: note\n---\nA note.\n",
		"close-out.md":  "---\ntype: Workflow Close-out Record\nschema: workflow/close-out/1\ntitle: Close-out of the refunds\ndescription: What the refunds achieved.\ngenerated: {by: validating-work-package/7.0.0, at: 2026-11-17T10:00:00Z}\nplan: plan\npackage: work/refund-bundle-p4kg\nresult: partly-met\nsource: independent\ncriteria:\n  - {criterion: s1, success_criterion: s1, status: met, evidence: The tests pass.}\n  - {criterion: s2, success_criterion: s2, status: gated, gate: review, owner: dana, evidence: Waits on review.}\nblockers:\n  - {name: The review, kind: human-gate, owner: dana, gates: [s2]}\nregister:\n  - {question: 'Who owns the ledger?', owner: finance, recommendation: Finance, recorded: false}\nseeds:\n  - {title: Report the refunds}\n---\n# Close-out\n\nPartly met.\n",
		"notes/idea.md": "---\ntype: Team Note\ntitle: An idea <b>bold</b>\n---\n# Idea\n\nAn [idea](../plan.md).\n",
	}
	for p, text := range add {
		files[p] = text
	}
	return files
}

// checks are the tree checks of the work items: the email item hashes to a
// hash that differs from its verdict's, the ledger item is elsewhere, and the
// API item matches.
func checks() map[workflow.ConceptID]treecheck.Result {
	return map[workflow.ConceptID]treecheck.Result{
		"work/refund-api-k3ne":    {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"}, At: checked},
		"work/refund-email-c5rt":  {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4"}, At: checked},
		"work/refund-ledger-q7wd": {State: treecheck.Elsewhere, Path: "/work/elsewhere", Reason: "the branch is checked out at another path", At: checked},
	}
}

// diagrams are a shown image, a Git LFS pointer and a source file.
var diagrams = []snapshot.Diagram{{Name: "flow.puml"}, {Name: "flow.svg"}, {Name: "order.png", Pointer: true}}

// refunds is the Snapshot of the rich order-refunds bundle.
func refunds(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := readOf(t, "plans/order-refunds", "", files(t))
	read.Checks, read.Diagrams = checks(), diagrams
	s := snapshot.OfBundle(snapshot.Snapshot{}, read, now)
	if s.Bundles[0].View == nil {
		t.Fatalf("the rich fixture is not valid: %v", s.Bundles[0].Findings)
	}
	return s
}

// shop is the Snapshot of the shop family.
func shop(t *testing.T) snapshot.Snapshot {
	t.Helper()
	return snapshot.OfFamily(snapshot.Snapshot{}, shopRead(t), now)
}

// familyOf reads the files of a family in memory under the schemas of
// workflowtest, as the reader does on the host.
func familyOf(t *testing.T, at string, files map[string]string) snapshot.FamilyRead {
	t.Helper()
	stored := map[string]string{}
	for p, text := range workflowtest.Schemas() {
		stored[p] = text
	}
	for p, text := range files {
		stored[path.Join("family", p)] = text
	}
	disk := memfs.New(stored)
	registry, err := open.Registry(open.Directories{}, open.Directories{Files: disk, Paths: []string{workflowtest.SchemaDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	family, isFamily, err := open.Family(disk, goyaml.New(), "family", registry)
	if err != nil || !isFamily {
		t.Fatalf("family %v, error %v", isFamily, err)
	}
	read := snapshot.FamilyRead{Path: at, Roadmap: family.Roadmap, Findings: family.RoadmapFindings}
	for _, m := range family.Members {
		read.Members = append(read.Members, snapshot.Read{Path: path.Join(at, m.Name), Name: m.Name, Source: m.Source, Result: m.Result})
	}
	return read
}

func shopRead(t *testing.T) snapshot.FamilyRead {
	t.Helper()
	return familyOf(t, "plans/shop", fixture(t, "shop"))
}

// neverValid is a family whose member payments-api no read has found valid.
func neverValid(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	read.Members[1].Result.Model = nil
	read.Members[1].Result.Findings = []findings.Finding{{Check: "frontmatter", Level: findings.Fail, Code: "frontmatter", Path: "plan.md", Line: 3, Message: "did not find <expected> key"}, {Check: "index", Level: findings.Warn, Code: "index", Path: "index.md", Message: "the index is stale"}}
	return snapshot.OfFamily(snapshot.Snapshot{}, read, now)
}

// outOfDate is the shop family after a read of payments-api that failed.
func outOfDate(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	first := snapshot.OfFamily(snapshot.Snapshot{}, read, now.Add(-time.Hour))
	read.Members[1].Result.Model = nil
	read.Members[1].Result.Findings = []findings.Finding{{Level: findings.Fail, Code: "frontmatter", Path: "plan.md", Message: "broken"}}
	return snapshot.OfFamily(first, read, now)
}

// invalidRoadmap is the shop family whose roadmap no read has found valid.
func invalidRoadmap(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	read.Roadmap, read.Findings = nil, []findings.Finding{{Level: findings.Fail, Code: "roadmap", Path: "roadmap.md", Line: 2, Message: "no changes"}}
	return snapshot.OfFamily(snapshot.Snapshot{}, read, now)
}

// outOfDateRoadmap is the shop family after a read of its roadmap that
// failed.
func outOfDateRoadmap(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	first := snapshot.OfFamily(snapshot.Snapshot{}, read, now.Add(-2*time.Hour))
	read.Roadmap, read.Findings = nil, []findings.Finding{{Level: findings.Warn, Code: "roadmap", Path: "roadmap.md", Message: "a change names no bundle"}}
	return snapshot.OfFamily(first, read, now)
}

// lone is the Snapshot of a fixture bundle without the additions of files.
func lone(t *testing.T, name string) snapshot.Snapshot {
	t.Helper()
	s := snapshot.OfBundle(snapshot.Snapshot{}, readOf(t, "plans/"+name, "", fixture(t, name)), now)
	if s.Bundles[0].View == nil {
		t.Fatalf("the %s fixture is not valid: %v", name, s.Bundles[0].Findings)
	}
	return s
}

func labels(t *testing.T) snapshot.Snapshot  { return lone(t, "return-labels") }
func loyalty(t *testing.T) snapshot.Snapshot { return lone(t, "loyalty-points") }

// credit is the Snapshot of store-credit, whose one work item has a failed
// criterion that a decision accepts and a blocked criterion whose acceptance a
// later decision withdrew.
func credit(t *testing.T) snapshot.Snapshot { return lone(t, "store-credit") }
