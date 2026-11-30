package snapshot

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

func TestEveryNextStepOfAnItemHasItsState(t *testing.T) {
	tests := []struct {
		step   next.Step
		reason next.Reason
		want   ItemState
	}{
		{next.DefineWork, next.Unverifiable, ItemToDefine},
		{next.DefineWork, next.NoRepository, ItemToDefine},
		{next.Wait, next.DependenciesNotDone, ItemWaiting},
		{next.SettleQuestions, next.WaitsOnDecisions, ItemWaiting},
		{next.ImplementWork, next.NotImplemented, ItemToImplement},
		{next.ImplementWork, next.NotesMissing, ItemToImplement},
		{next.ImplementWork, next.VerdictFails, ItemFailing},
		{next.ValidateWork, next.NotValidated, ItemToValidate},
		{next.ValidateWork, next.VerdictIncomplete, ItemToValidate},
		{next.ValidateWork, next.SelfChecked, ItemToValidate},
		{next.ValidateWork, next.WorkChanged, ItemToValidate},
		{next.ValidateWork, next.DeliveryUnmatched, ItemToValidate},
		{next.PrepareDelivery, next.VerdictPasses, ItemToDeliver},
		{next.PrepareDelivery, next.VerdictAccepted, ItemToDeliver},
		{next.PrepareDelivery, next.VerdictAfterDelivery, ItemToDeliver},
		{next.ApplyDelivery, next.DeliveryPrepared, ItemToApply},
		{next.Done, next.Delivered, ItemDelivered},
		{next.Done, next.NoVersionControl, ItemDelivered},
		{next.Nothing, next.Deprecated, ItemDeprecated},
	}
	for _, tt := range tests {
		if got := itemStateOf(next.Next{Step: tt.step, Reason: tt.reason}); got != tt.want {
			t.Errorf("state of %s, %s = %s, want %s", tt.step, tt.reason, got, tt.want)
		}
	}
}

func TestEveryNextStepOfAPackageHasItsState(t *testing.T) {
	tests := []struct {
		step   next.Step
		reason next.Reason
		want   PackageState
	}{
		{next.Nothing, next.Deprecated, PackageDeprecated},
		{next.WritePlan, next.NoPlan, PackageToDefine},
		{next.RevisePlan, next.NoSuccessCriteria, PackageToDefine},
		{next.DefineWork, next.NoItems, PackageToDefine},
		{next.Done, next.ClosedOut, PackageClosedOut},
		{next.Wait, next.ItemsInProgress, PackageWaiting},
		{next.ValidatePackage, next.ItemsDelivered, PackageToValidate},
	}
	for _, tt := range tests {
		if got := packageStateOf(next.Next{Step: tt.step, Reason: tt.reason}); got != tt.want {
			t.Errorf("state of %s, %s = %s, want %s", tt.step, tt.reason, got, tt.want)
		}
	}
}

// accepted is a bundle whose item api-m2qd fails c2, which a settled decision
// that a person verified accepts, and whose item docs-q7wd has no notes.
var accepted = map[string]string{
	"plan.md":                          document("Plan", "plan", "Credit", "success_criteria:\n  - {id: s1, text: t}\n"),
	"decisions/latency-k4wd.md":        document("Decision", "decision", "Latency kept", "verified: {by: human:dana, at: 2026-11-10T11:00:00Z}\nstate: settled\nanswers: []\naccepts:\n  - {work: work/api-m2qd, criterion: c2}\n"),
	"work/api-m2qd.md":                 document("Work Item", "work-item", "API", "kind: work-item\nreadiness: ready\nrepository: r\ncriteria:\n  - {id: c1, text: Works, verification: v}\n  - {id: c2, text: Fast, verification: v}\n"),
	"work/docs-q7wd.md":                document("Work Item", "work-item", "Docs", "kind: work-item\nreadiness: ready\nrepository: r\ncriteria:\n  - {id: c1, text: Written, verification: v}\n"),
	"implementation/api-m2qd/notes.md": document("Implementation Notes", "implementation-notes", "Notes", "work: work/api-m2qd\n"),
	"verdicts/api-m2qd.md":             document("Verdict", "verdict", "Verdict", "work: work/api-m2qd\nworktree_hash_method: git\nworktree_hash: a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1\nchange_hash_method: none\nsource: independent\nresults:\n  - {criterion: c1, result: pass, evidence: e}\n  - {criterion: c2, result: fail, evidence: slow}\n"),
	"log/2026-11-10-s-a2b3.md":         document("Log Entry", "log-entry", "Log", "skill: s\naction: Creation\n"),
}

// TestAnAcceptedItemIsToDeliver reads an item whose only failure a decision
// accepts: its class is accepted, its state to deliver, the validation phase
// counts it and the attention list leaves its criterion out.
func TestAnAcceptedItemIsToDeliver(t *testing.T) {
	read := readOf(t, "plans/credit", accepted)
	read.Checks = map[workflow.ConceptID]treecheck.Result{"work/api-m2qd": {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"}}}
	v := OfBundle(Snapshot{}, read, at).Bundles[0].View
	if v == nil {
		t.Fatal("the bundle is not valid")
	}
	api := v.Items[0]
	if api.Work != "work/api-m2qd" || api.Class != Accepted || api.State != ItemToDeliver || api.Stage != progress.Failing || api.Proof.Proven() {
		t.Errorf("item %s: class %s, state %s, stage %s, proof %+v", api.Work, api.Class, api.State, api.Stage, api.Proof)
	}
	if want := (next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAccepted, Criteria: []string{"c2"}}); !reflect.DeepEqual(api.Next, want) {
		t.Errorf("next %+v, want %+v", api.Next, want)
	}
	if api.Progress.Work.ID != api.Work || api.Progress.Criteria[1].AcceptedBy != "decisions/latency-k4wd" {
		t.Errorf("progress %+v", api.Progress)
	}
	if want := map[ItemState]int{ItemToDeliver: 1, ItemToImplement: 1}; !reflect.DeepEqual(v.Counts.States, want) {
		t.Errorf("states %v, want %v", v.Counts.States, want)
	}
	if want := map[ProofClass]int{Accepted: 1, Unvalidated: 1}; !reflect.DeepEqual(v.Counts.Classes, want) {
		t.Errorf("classes %v, want %v", v.Counts.Classes, want)
	}
	for _, p := range v.Phases {
		if p.Name == Validation && (p.Done != 1 || p.Total != 2 || p.Status != InProgress) {
			t.Errorf("validation %+v, want 1 of 2 in progress", p)
		}
	}
	if len(v.Attention) != 0 {
		t.Errorf("attention %+v, want none", v.Attention)
	}
	if len(v.Packages) != 1 || v.Packages[0].State != PackageWaiting {
		t.Errorf("packages %+v, want one waiting", v.Packages)
	}
}

// TestTheStatesOfTheAcceptedFixture reads loyalty-points: the points API fails
// only c2, which a decision accepts, so it is to deliver; the points email in
// the same package depends on it and is to implement, because an accepted item
// is done for its dependents; the help page has no package.
func TestTheStatesOfTheAcceptedFixture(t *testing.T) {
	read := readOf(t, "plans/loyalty-points", fixture(t, "loyalty-points"))
	read.Checks = map[workflow.ConceptID]treecheck.Result{"work/points-api-r2xk": {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5"}}}
	b := OfBundle(Snapshot{}, read, at).Bundles[0]
	if b.View == nil {
		t.Fatalf("the loyalty-points fixture is not valid: %v", b.Findings)
	}
	type row struct {
		Work   workflow.ConceptID
		Class  ProofClass
		Reason next.Reason
		State  ItemState
	}
	var items []row
	for _, item := range b.View.Items {
		items = append(items, row{item.Work, item.Class, item.Next.Reason, item.State})
	}
	want := []row{
		{"work/points-api-r2xk", Accepted, next.VerdictAccepted, ItemToDeliver},
		{"work/points-email-t6jw", Unvalidated, next.NotImplemented, ItemToImplement},
		{"work/points-help-w3ms", Unvalidated, next.NotImplemented, ItemToImplement},
	}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("items =\n%+v\nwant\n%+v", items, want)
	}
	var packages []Package
	for _, p := range b.View.Packages {
		packages = append(packages, Package{ID: p.ID, State: p.State})
	}
	if want := []Package{{ID: "work/points-rollout-h4nb", State: PackageWaiting}, {State: PackageWaiting}}; !reflect.DeepEqual(packages, want) {
		t.Errorf("packages = %+v, want %+v", packages, want)
	}
	if len(b.View.Attention) != 0 || b.View.Counts.Classes[Accepted] != 1 || b.View.Counts.States[ItemToDeliver] != 1 {
		t.Errorf("attention %+v, counts %+v", b.View.Attention, b.View.Counts)
	}
}
