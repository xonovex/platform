package screen

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// refundsBundle is the indexed bundle of the rich order-refunds Snapshot.
func refundsBundle(t *testing.T) (site, *bundle) {
	t.Helper()
	s := siteOf(refunds(t))
	return s, s.bundles[0]
}

func TestTheWorkPageGroupsTheItemsByPackageInDependencyOrder(t *testing.T) {
	page := build(t, refunds(t), "/work/")
	w := page.Body.(Work)
	if len(w.Packages) != 2 {
		t.Fatalf("%d packages", len(w.Packages))
	}
	empty, without := w.Packages[0], w.Packages[1]
	if empty.ID != "package-work-refund-bundle-p4kg" || empty.State != word("deprecated", Neutral) || len(empty.Rows) != 0 || empty.Graph != nil {
		t.Errorf("the deprecated package is %s %+v with %d rows", empty.ID, empty.State, len(empty.Rows))
	}
	if without.ID != "without-a-package" || without.State != (Value{}) || len(without.Rows) != 4 {
		t.Fatalf("the items without a package are %s %+v with %d rows", without.ID, without.State, len(without.Rows))
	}
	if len(w.Deprecated) != 1 || w.Deprecated[0].Main[0] != link("Refund package", "/work/refund-bundle-p4kg") {
		t.Errorf("the deprecated items are %+v", w.Deprecated)
	}
	if got := page.Head.Lead[0].Text; got != "4 work items, none of them in a package." {
		t.Errorf("the lead is %q", got)
	}
	g := without.Graph
	if g.Describes != "items-without-a-package" || len(g.Nodes) != 4 || len(g.Edges) != 1 || g.Edges[0].Done || len(g.Layout.Routes) != 1 {
		t.Errorf("the graph is %+v", g)
	}
	legend := w.Legend
	if len(legend.States) != len(itemStates)-1 || len(legend.Proofs) != len(proofWords) {
		t.Errorf("the legend has %d states and %d proofs", len(legend.States), len(legend.Proofs))
	}
}

func TestAPackageShowsItsStateItsFileItsNextStepAndAGraphThatMarksItemsOfAnotherPackage(t *testing.T) {
	w := build(t, loyalty(t), "/work/").Body.(Work)
	var rollout WorkPackage
	for _, p := range w.Packages {
		if p.ID == "package-work-points-rollout-h4nb" {
			rollout = p
		}
	}
	if rollout.State.Text == "" || rollout.File != link("Package file", "/work/points-rollout-h4nb") || len(rollout.Next) == 0 || len(rollout.Rows) != 2 {
		t.Fatalf("the rollout package is %s %+v with %d rows", rollout.ID, rollout.State, len(rollout.Rows))
	}
	if rollout.Rows[0].Code != "work/points-api-r2xk" || len(rollout.Rows[1].Deps) != 1 || rollout.Rows[1].Deps[0].Word != "done (accepted)" {
		t.Errorf("the rows are not in dependency order: %s, %+v", rollout.Rows[0].Code, rollout.Rows[1].Deps)
	}
	s := siteOf(loyalty(t))
	b := s.bundles[0]
	help := workflow.WorkItem{Meta: workflow.Meta{ID: "work/points-help-x1yz"}, DependsOn: []workflow.ConceptID{"work/points-api-r2xk", "work/points-rollout-h4nb", "work/gone-zzz2"}}
	g := b.packageGraph("other", "Other", []workflow.WorkItem{help}, map[workflow.ConceptID]string{"work/points-api-r2xk": "Points rollout"})
	want := []Node{
		{Title: "work/points-help-x1yz", Status: "not in the bundle", Tone: Attention},
		{URL: "/work/points-api-r2xk", Title: "Points API", Status: "to deliver, accepted, in Points rollout", Tone: Attention, External: "in Points rollout"},
		{URL: "/work/points-rollout-h4nb", Title: "Points rollout", Status: "deprecated", Tone: Neutral},
		{Title: "work/gone-zzz2", Status: "not in the bundle", Tone: Attention},
	}
	if !reflect.DeepEqual(g.Nodes, want) || !reflect.DeepEqual(g.Edges, []Edge{{Done: true}, {}, {}}) || g.Caption != "Dependency graph of Other" {
		t.Errorf("the graph is %+v", g)
	}
}

func TestEachStepOfTheTrackSaysWhereItStands(t *testing.T) {
	_, b := refundsBundle(t)
	rename := workflow.CommitMessage{Meta: workflow.Meta{ID: "deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm"}}
	start := workflow.CommitMessage{Meta: workflow.Meta{ID: "deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt"}}
	for name, c := range map[string]struct {
		item   snapshot.Item
		words  [3]string
		phases [3]Phase
		link   string
	}{
		"delivered":               {snapshot.Item{State: snapshot.ItemDelivered, Stage: progress.DeliveryPrepared, Class: snapshot.Proven, Next: next.Next{Step: next.Done}}, [3]string{"done", "proven", "delivered"}, [3]Phase{PhaseDone, PhaseDone, PhaseDone}, ""},
		"to apply":                {snapshot.Item{State: snapshot.ItemToApply, Stage: progress.DeliveryPrepared, Class: snapshot.Proven, Progress: progress.Item{CommitMessages: []workflow.CommitMessage{start}}}, [3]string{"done", "proven", "prepared"}, [3]Phase{PhaseDone, PhaseDone, PhaseCurrent}, "/deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt"},
		"to apply in two commits": {snapshot.Item{State: snapshot.ItemToApply, Stage: progress.DeliveryPrepared, Class: snapshot.Proven, Progress: progress.Item{CommitMessages: []workflow.CommitMessage{rename, start}}}, [3]string{"done", "proven", "prepared"}, [3]Phase{PhaseDone, PhaseDone, PhaseCurrent}, "/deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm"},
		"stale":                   {snapshot.Item{State: snapshot.ItemToDeliver, Stage: progress.Validated, Class: snapshot.Passed, Next: next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAfterDelivery}}, [3]string{"done", "passed", "out of date"}, [3]Phase{PhaseDone, PhaseDone, PhaseCurrent}, ""},
		"waiting":                 {snapshot.Item{State: snapshot.ItemWaiting, Stage: progress.Defined, Class: snapshot.Unvalidated}, [3]string{"not started", "not validated", "not prepared"}, [3]Phase{PhasePending, PhasePending, PhasePending}, ""},
	} {
		steps := track(b, c.item)
		for i, step := range steps {
			if step.Word.Text != c.words[i] || step.Phase != c.phases[i] {
				t.Errorf("%s: step %d is %+v", name, i, step)
			}
		}
		if steps[2].Link.URL != c.link {
			t.Errorf("%s: the Deliver step links %+v", name, steps[2].Link)
		}
	}
}

func TestADependencyIsDoneOnlyWhenItsProofCountsAsDone(t *testing.T) {
	_, b := refundsBundle(t)
	for id, want := range map[workflow.ConceptID]Dep{
		"work/refund-ledger-q7wd": {Name: link("Refund ledger entry", "/work/refund-ledger-q7wd"), Word: "not done (failing)"},
		"work/refund-bundle-p4kg": {Name: link("Refund package", "/work/refund-bundle-p4kg"), Word: "not done (deprecated)"},
		"work/missing-zz9z":       {Name: code("work/missing-zz9z"), Word: "not in the bundle"},
	} {
		if got := b.dependency(id); got != want {
			t.Errorf("%s: %+v, want %+v", id, got, want)
		}
	}
	accepted := siteOf(loyalty(t)).bundles[0]
	if got := accepted.dependency("work/points-api-r2xk"); !got.Done || got.Word != "done (accepted)" {
		t.Errorf("an accepted dependency is %+v", got)
	}
}

func TestTheNextActionOfAnItemNamesItsSkillAndWhatItWaitsOn(t *testing.T) {
	_, b := refundsBundle(t)
	api := link("Refund API", "/work/refund-api-k3ne")
	for name, c := range map[string]struct {
		n    next.Next
		p    progress.Item
		want []Value
	}{
		"wait":    {next.Next{Step: next.Wait, Blockers: []next.Blocker{{Work: "work/refund-api-k3ne"}}}, progress.Item{}, []Value{text("Waits on "), api, text(".")}},
		"apply":   {next.Next{Step: next.ApplyDelivery}, progress.Item{}, []Value{text("Apply the delivery: commit the change and open the pull request.")}},
		"done":    {next.Next{Step: next.Done}, progress.Item{}, []Value{text("Nothing to do. The delivery is done.")}},
		"nothing": {next.Next{Step: next.Nothing}, progress.Item{}, []Value{text("Nothing to do. The item is deprecated.")}},
		"plain":   {next.Next{Step: next.ImplementWork, Reason: next.NotImplemented}, progress.Item{}, []Value{text("Implement the item ("), code(next.ImplementWork.Skill()), text(")"), text(".")}},
		"accepted": {next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAccepted}, progress.Item{Criteria: []progress.Criterion{
			{Criterion: workflow.Criterion{ID: "c1"}, AcceptedBy: "decisions/refund-window-7k2f"},
			{Criterion: workflow.Criterion{ID: "c2"}},
			{Criterion: workflow.Criterion{ID: "c3"}, AcceptedBy: "decisions/ledger-owner-9xq3"},
			{Criterion: workflow.Criterion{ID: "c4"}, AcceptedBy: "decisions/refund-window-7k2f"},
		}}, []Value{text("Prepare the delivery ("), code(next.PrepareDelivery.Skill()), text(")"), text(". "), link("Refund within one day", "/decisions/refund-window-7k2f"), text(" accepts c1 and c4."), text(" "), b.link("decisions/ledger-owner-9xq3"), text(" accepts c3.")}},
	} {
		if got := b.nextAction(snapshot.Item{Next: c.n, Progress: c.p}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

func TestTheNextStepOfAPackageNamesItsSkill(t *testing.T) {
	_, b := refundsBundle(t)
	for step, want := range map[next.Step]string{
		next.Wait:            "Waits on 1 of 3 work items. Then validate the package (",
		next.DefineWork:      "Define the work items of the package (",
		next.WritePlan:       "Write the plan (",
		next.RevisePlan:      "Add success criteria to the plan (",
		next.ValidatePackage: "Validate the package (",
		next.Done:            "Nothing to do. A close-out record closes the package.",
		next.Nothing:         "Nothing to do. The package is deprecated.",
	} {
		if got := b.packageNext(next.Next{Step: step, Items: []workflow.ConceptID{"work/refund-api-k3ne"}}, 3); got[0].Text != want {
			t.Errorf("%s: %+v", step, got)
		}
	}
}

func TestAnOverviewShowsTheItemsOfEachPackageByStateAndCountsTheDeliveredOnes(t *testing.T) {
	read := readOf(t, "plans/loyalty-points", "", fixture(t, "loyalty-points"))
	s := snapshot.OfBundle(snapshot.Snapshot{}, read, now)
	for i, item := range s.Bundles[0].View.Items {
		if item.Work == "work/points-api-r2xk" {
			s.Bundles[0].View.Items[i].State = snapshot.ItemDelivered
		}
	}
	o := build(t, s, "/").Body.(Overview)
	if len(o.Packages) != 2 {
		t.Fatalf("%d package rows", len(o.Packages))
	}
	rollout, without := o.Packages[0], o.Packages[1]
	if rollout.Title != link("Points rollout", "/work/#package-work-points-rollout-h4nb") || rollout.State.Text == "" || rollout.Figure != "1 of 2 work items delivered" {
		t.Errorf("the row of the package is %+v", rollout)
	}
	if got := rollout.Segments; len(got) != 2 || got[0].Word != "delivered" || got[0].Tone != Positive || got[0].Count != 1 || got[0].Width != 5000 || got[1].Start != 5000 {
		t.Errorf("the bar of the package is %+v", got)
	}
	if without.Title.Text != "Work items without a package" || without.State != (Value{}) || without.Figure != "0 of 1 work item delivered" || len(without.Segments) != 1 {
		t.Errorf("the row of the items without a package is %+v", without)
	}
}
