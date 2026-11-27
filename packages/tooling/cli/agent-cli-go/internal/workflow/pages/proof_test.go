package pages

import (
	"context"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-launch-go/pkg/oshost/oshosttest"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	agentworkflow "github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/treechecktest"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/workflowtest"
)

// checkedSnapshot reads the fixture bundle name through the reader, checks
// the worktrees of its items through the tree checker, and reads it again
// with the checks, as the server does after a tree check.
func checkedSnapshot(t *testing.T, name string, worktrees map[string]treecheck.Found) snapshot.Snapshot {
	t.Helper()
	host := oshosttest.New()
	host.WorkingDir = "/work"
	host.Clock = now
	for p, text := range fixture(t, name) {
		host.AddFile("/work/plans/"+name+"/"+p, text, 0o644)
	}
	for p, text := range workflowtest.Schemas() {
		host.AddFile("/work/plugin/"+p, text, 0o644)
	}
	reader := agentworkflow.Reader{Host: host, Decoder: goyaml.New()}
	request := agentworkflow.Request{Bundle: "plans/" + name, Skills: "/work/plugin/skills"}
	first, err := reader.Snapshot(request, snapshot.Snapshot{}, nil)
	if err != nil || len(first.Bundles) != 1 || first.Bundles[0].View == nil {
		t.Fatalf("%s: snapshot %+v, error %v", name, first, err)
	}
	checker := treecheck.Checker{Adapters: map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: &treechecktest.Adapter{Worktrees: worktrees}}, Clock: treechecktest.Clock{At: checked}}
	checks := snapshot.Checks{"plans/" + name: checker.Bundle(context.Background(), first.Bundles[0].View.Model, "/work/plans/"+name)}
	s, err := reader.Snapshot(request, first, checks)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

func present(hash string) treecheck.Found {
	return treecheck.Found{Presence: treecheck.Present, Hash: hash}
}

// TestOnlyAnIndependentPassingVerdictThatMatchesItsWorkShowsAsProven covers
// success criterion s5 over the fixture bundles of each kind of verdict:
// order-refunds holds a self-checked and a failing verdict, whose worktrees
// here hash as their verdicts record, and return-labels an independent
// verdict whose worktree changed, one recorded without version control, and
// the one verdict that is proven.
func TestOnlyAnIndependentPassingVerdictThatMatchesItsWorkShowsAsProven(t *testing.T) {
	snapshots := map[string]snapshot.Snapshot{
		"order-refunds": checkedSnapshot(t, "order-refunds", map[string]treecheck.Found{
			"../shop-app-refund-api-k3ne":    present("a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"),
			"../shop-app-refund-ledger-q7wd": present("b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2"),
		}),
		"return-labels": checkedSnapshot(t, "return-labels", map[string]treecheck.Found{
			"../shop-app-label-api-p6vr":   present("e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5"),
			"../shop-app-label-email-h2qs": present("0707070707070707070707070707070707070707"),
		}),
	}
	for _, c := range []struct {
		fixture string
		item    workflow.ConceptID
		class   snapshot.ProofClass
		proof   string
		check   string
	}{
		{"order-refunds", "work/refund-api-k3ne", snapshot.SelfChecked, `<span class="badge badge--blue">self checked</span>`, `<span class="badge badge--green">matches</span>`},
		{"order-refunds", "work/refund-ledger-q7wd", snapshot.Failing, `<span class="badge badge--red">failing</span>`, `<span class="badge badge--green">matches</span>`},
		{"return-labels", "work/label-email-h2qs", snapshot.Changed, `<span class="badge badge--red">changed</span>`, `<span class="badge badge--red">differs</span>`},
		{"return-labels", "work/label-print-m4tz", snapshot.Passed, `<span class="badge">passed</span>`, `<span class="badge">not checkable</span>`},
		{"return-labels", "work/label-api-p6vr", snapshot.Proven, `<span class="badge badge--green">proven</span>`, `<span class="badge badge--green">matches</span>`},
	} {
		s := snapshots[c.fixture]
		var item snapshot.Item
		for _, i := range s.Bundles[0].View.Items {
			if i.Work == c.item {
				item = i
			}
		}
		if item.Class != c.class || item.Proof.Proven() != (c.class == snapshot.Proven) {
			t.Errorf("%s %s: class %s, proven %v; want %s", c.fixture, c.item, item.Class, item.Proof.Proven(), c.class)
		}
		page := render(t, s, "/"+string(c.item))
		if !strings.Contains(page, `<div class="facts__item"><dt class="facts__term">Proof</dt><dd class="facts__detail">`+c.proof+"</dd></div>") || !strings.Contains(page, `<div class="facts__item"><dt class="facts__term">Result</dt><dd class="facts__detail">`+c.check+"</dd></div>") {
			t.Errorf("%s %s: the page lacks the proof %s or the tree check %s:\n%s", c.fixture, c.item, c.proof, c.check, page)
		}
		if c.class != snapshot.Proven && strings.Contains(page, ">proven<") {
			t.Errorf("%s %s: the page shows a verdict as proven", c.fixture, c.item)
		}
	}
	for fixture, want := range map[string]int{"order-refunds": 0, "return-labels": 1} {
		if got := snapshots[fixture].Bundles[0].View.Counts.Classes[snapshot.Proven]; got != want {
			t.Errorf("%s: %d proven items, want %d", fixture, got, want)
		}
	}
}
