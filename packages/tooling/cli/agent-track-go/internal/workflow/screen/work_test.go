package screen

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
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
	if got := page.Head.Lead[0].Text; got != "4 work items: 3 need an action and 1 waits. 1 is failing." {
		t.Errorf("the lead is %q", got)
	}
	if !reflect.DeepEqual(page.Frame.Outline[0], part("Summary", "summary")) {
		t.Errorf("the outline starts with %+v", page.Frame.Outline[0])
	}
	g := without.Graph
	if g.Describes != "items-without-a-package" || len(g.Nodes) != 4 || len(g.Edges) != 1 || g.Edges[0].Done || len(g.Layout.Routes) != 1 {
		t.Errorf("the graph is %+v", g)
	}
	if g.Summary != "4 work items, 1 dependency, 1 not done" || !g.Open || g.Keys != (GraphKeys{Waits: true, Failing: true, Marks: true}) {
		t.Errorf("the graph says %q, open %t, with the keys %+v", g.Summary, g.Open, g.Keys)
	}
	legend := w.Legend
	if len(legend.States) != len(itemStates)-1 || len(legend.Proofs) != len(proofWords) || !reflect.DeepEqual(legend.Marks, markMeanings) {
		t.Errorf("the legend has %d states, %d proofs and the marks %+v", len(legend.States), len(legend.Proofs), legend.Marks)
	}
}

func TestTheWorkPageSumsTheItemsByStateAndByStep(t *testing.T) {
	w := build(t, refunds(t), "/work/").Body.(Work)
	var states []string
	for _, p := range w.Summary.States.Parts {
		states = append(states, p.Word.Text+" "+itoa(p.Count)+": "+p.Note)
	}
	if want := []string{
		"to validate 2: Validate the item (validating-work-item).",
		"failing 1: Fix the item (implementing-work-item).",
		"waiting 1: Finish the work items and settle the decisions that the item waits on.",
	}; !reflect.DeepEqual(states, want) {
		t.Errorf("the states are %q", states)
	}
	want := []StepTotal{
		{Label: "Implement", Words: []StepCount{{MarkDone, "done", 3}, {MarkPending, "not started", 1}}},
		{Label: "Validate", Words: []StepCount{{MarkDue, "self-checked", 1}, {MarkDue, "changed", 1}, {MarkFailing, "failing", 1}, {MarkPending, "not validated", 1}}},
		{Label: "Deliver", Words: []StepCount{{MarkDue, "prepared", 1}, {MarkPending, "not prepared", 3}}},
	}
	if !reflect.DeepEqual(w.Summary.Steps, want) {
		t.Errorf("the steps are %+v", w.Summary.Steps)
	}
	if got := workSummary(&bundle{View: &snapshot.View{}}); len(got.States.Parts) != 0 || got.Steps != nil {
		t.Errorf("a change without work items sums %+v", got)
	}
}

func TestTheLeadOfTheWorkPageCountsWhatIsDoneWhatNeedsAnActionAndWhatWaits(t *testing.T) {
	for want, states := range map[string]map[snapshot.ItemState]int{
		"The change has no current work item.":                                    {},
		"The work item is failing.":                                               {snapshot.ItemFailing: 1, snapshot.ItemWaiting: 0},
		"All 17 work items are to deliver.":                                       {snapshot.ItemToDeliver: 17},
		"5 work items: 2 delivered, 2 need an action and 1 waits.":                {snapshot.ItemDelivered: 2, snapshot.ItemToApply: 1, snapshot.ItemToDefine: 1, snapshot.ItemWaiting: 1},
		"3 work items: 1 delivered and 2 wait.":                                   {snapshot.ItemDelivered: 1, snapshot.ItemWaiting: 2},
		"3 work items: 3 need an action. 2 are failing.":                          {snapshot.ItemToImplement: 1, snapshot.ItemFailing: 2},
		"2 work items: 1 needs an action and 1 waits.":                            {snapshot.ItemToImplement: 1, snapshot.ItemWaiting: 1},
		"4 work items: 3 need an action and 1 waits. 1 is failing.":               {snapshot.ItemToDeliver: 1, snapshot.ItemToValidate: 1, snapshot.ItemFailing: 1, snapshot.ItemWaiting: 1},
		"6 work items: 1 delivered, 4 need an action and 1 waits. 2 are failing.": {snapshot.ItemDelivered: 1, snapshot.ItemToValidate: 2, snapshot.ItemFailing: 2, snapshot.ItemWaiting: 1},
	} {
		if got := workLead(states); got != want {
			t.Errorf("%v: %q, want %q", states, got, want)
		}
	}
}

func TestARowKeepsOnlyTheFactsThatNotEveryRowOfItsPackageShares(t *testing.T) {
	same, rest := shared([][]string{
		{"team payments", "repository shop-app", "written by agent", ""},
		{"team payments", "repository shop-web", "written by agent", ""},
		{"team payments", "repository shop-app", "written by agent", ""},
	})
	if !reflect.DeepEqual(same, []string{"team payments", "written by agent"}) || !reflect.DeepEqual(rest, [][]string{{"repository shop-app"}, {"repository shop-web"}, {"repository shop-app"}}) {
		t.Errorf("the rows share %q and keep %q", same, rest)
	}
	if same, rest := shared([][]string{{"team payments", ""}}); same != nil || !reflect.DeepEqual(rest, [][]string{{"team payments"}}) {
		t.Errorf("one row shares %q and keeps %q", same, rest)
	}
	if same, rest := shared(nil); same != nil || len(rest) != 0 {
		t.Errorf("no row shares %q and keeps %q", same, rest)
	}
	w := build(t, refunds(t), "/work/").Body.(Work)
	p := w.Packages[1]
	if p.Shared != "The same for all 4 work items: team payments, repository shop-app, written by agent, verified by dana." {
		t.Errorf("the package shares %q", p.Shared)
	}
	for _, r := range p.Rows {
		if len(r.Meta) != 0 {
			t.Errorf("the row of %s keeps %+v", r.Title.Text, r.Meta)
		}
	}
}

func TestTheNoteOfARowSaysHowTheItemDiffersFromItsState(t *testing.T) {
	_, b := refundsBundle(t)
	ledger := link("Refund ledger entry", "/work/refund-ledger-q7wd")
	window := link("Refund within one day", "/decisions/refund-window-7k2f")
	on := workflow.WorkItem{DependsOn: []workflow.ConceptID{"work/refund-ledger-q7wd"}}
	for name, c := range map[string]struct {
		w    workflow.WorkItem
		n    next.Next
		p    progress.Item
		want []Value
	}{
		"plain":     {workflow.WorkItem{}, next.Next{Step: next.PrepareDelivery}, progress.Item{}, nil},
		"wait":      {on, next.Next{Step: next.Wait, Blockers: []next.Blocker{{Work: "work/refund-ledger-q7wd"}}}, progress.Item{}, []Value{text("Waits on "), ledger, text(".")}},
		"decisions": {on, next.Next{Step: next.SettleQuestions, Reason: next.WaitsOnDecisions, Decisions: []workflow.ConceptID{"decisions/refund-window-7k2f"}}, progress.Item{}, []Value{text("Waits on the decision "), window, text("."), text(" "), text("Depends on "), ledger, text(": not done (failing).")}},
		"fails":     {workflow.WorkItem{}, next.Next{Step: next.ImplementWork, Reason: next.VerdictFails, Criteria: []string{"c1", "c2"}}, progress.Item{}, []Value{text("c1 and c2 fail.")}},
		"accepted": {workflow.WorkItem{}, next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAccepted}, progress.Item{Criteria: []progress.Criterion{
			{Criterion: workflow.Criterion{ID: "c1"}, AcceptedBy: "decisions/refund-window-7k2f"},
		}}, []Value{window, text(" accepts c1.")}},
		"self check": {workflow.WorkItem{}, next.Next{Step: next.ValidateWork, Reason: next.SelfChecked}, progress.Item{}, []Value{text(capital(reasons[next.SelfChecked]) + ".")}},
		"dependency": {workflow.WorkItem{DependsOn: []workflow.ConceptID{"work/refund-ledger-q7wd"}}, next.Next{Step: next.ValidateWork, Reason: next.WorkChanged}, progress.Item{}, []Value{text("The work changed after the verdict."), text(" "), text("Depends on "), ledger, text(": not done (failing).")}},
	} {
		if got := b.rowNote(c.w, snapshot.Item{Next: c.n, Progress: c.p}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

func TestAValueThatMostRowsOfAListRepeatIsUsualAndAFailingValueNever(t *testing.T) {
	row := func(state Value, words ...Value) WorkRow {
		r := WorkRow{State: state}
		for _, w := range words {
			r.Track = append(r.Track, Step{Word: w})
		}
		return r
	}
	done, failing, waiting := word("delivered", Positive), word("failing", Risk), word("to validate", Attention)
	rows := []WorkRow{
		row(done, word("done", Positive), word("passed", Positive)),
		row(done, word("done", Positive), word("failed", Risk)),
		row(waiting, word("done", Positive), word("not validated", Neutral)),
		row(done, word("not started", Neutral), word("passed", Positive)),
	}
	markUsual(rows)
	var got [][]bool
	for _, r := range rows {
		got = append(got, []bool{r.Usual, r.Track[0].Usual, r.Track[1].Usual})
	}
	// Two of four rows are not most rows.
	if want := [][]bool{{true, true, false}, {true, true, false}, {false, true, false}, {true, false, false}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the usual values are %v, want %v", got, want)
	}
	risk := []WorkRow{row(failing), row(failing), row(failing)}
	markUsual(risk)
	short := []WorkRow{row(done), row(done)}
	markUsual(short)
	if risk[0].Usual || short[0].Usual {
		t.Errorf("a failing state is usual: %v, or the state of a short list: %v", risk[0].Usual, short[0].Usual)
	}
	p := build(t, refunds(t), "/work/").Body.(Work).Packages[1]
	for _, r := range p.Rows {
		if r.Usual || !r.Track[0].Usual != (r.Track[0].Word.Text != "done") {
			t.Errorf("the row of %s is %v with %+v", r.Title.Text, r.Usual, r.Track[0])
		}
	}
}

func TestAStepHasTheMarkOfItsWordAndOfItsTurn(t *testing.T) {
	for name, c := range map[string]struct {
		word    Value
		current bool
		want    Mark
	}{
		"a word that fails":               {word("failing", Risk), false, MarkFailing},
		"a word that fails at its turn":   {word("failing", Risk), true, MarkFailing},
		"the next step":                   {word("not prepared", Neutral), true, MarkDue},
		"a word that asks for an action":  {word("self-checked", Attention), false, MarkDue},
		"an accepted failure":             {proofClass(snapshot.Accepted), false, MarkAccepted},
		"an accepted failure at its turn": {proofClass(snapshot.Accepted), true, MarkAccepted},
		"a word that is done":             {word("passed", Positive), false, MarkDone},
		"a word that is done at its turn": {word("done", Positive), true, MarkDone},
		"a word that has not started":     {word("not started", Neutral), false, MarkPending},
		"a prepared delivery is not done": {deliveryWords[1].word, false, MarkDue},
		"a delivery that is out of date":  {deliveryWords[2].word, false, MarkDue},
		"a delivery that is applied":      {deliveryWords[0].word, false, MarkDone},
		"a delivery that is not prepared": {deliveryWords[3].word, false, MarkPending},
	} {
		if got := stepMark(c.word, c.current); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

func TestADependencyGraphSaysWhatItHoldsAndIsOpenWhenAnItemWaitsOrTheDrawingIsSmall(t *testing.T) {
	for want, c := range map[string][3]int{
		"1 work item, no dependency":                       {1, 0, 0},
		"3 work items, no dependency":                      {3, 0, 0},
		"2 work items, 1 dependency, done":                 {2, 1, 0},
		"2 work items, 1 dependency, 1 not done":           {2, 1, 1},
		"17 work items, 26 dependencies, all of them done": {17, 26, 0},
		"4 work items, 3 dependencies, 2 not done":         {4, 3, 2},
	} {
		if got := graphSummary(c[0], c[1], c[2]); got != want {
			t.Errorf("%v: %q, want %q", c, got, want)
		}
	}
	b := siteOf(loyalty(t)).bundles[0]
	chain := func(n int) []workflow.WorkItem {
		items := make([]workflow.WorkItem, n)
		for i := range items {
			items[i].ID = workflow.ConceptID("work/step-" + itoa(i))
			if i > 0 {
				items[i].DependsOn = []workflow.ConceptID{"work/points-api-r2xk"}
			}
		}
		return items
	}
	small := b.packageGraph("small", "Small", chain(2), nil)
	if !small.Open || small.Layout.Height > graphOpenHeight || small.Keys != (GraphKeys{Done: true, Marks: true}) {
		t.Errorf("a small graph whose dependency is done is open %t at %d pixels with the keys %+v", small.Open, small.Layout.Height, small.Keys)
	}
	var deep []workflow.WorkItem
	for i := 0; i < 8; i++ {
		w := workflow.WorkItem{Meta: workflow.Meta{ID: workflow.ConceptID("work/deep-" + itoa(i))}}
		if i == 0 {
			w.DependsOn = []workflow.ConceptID{"work/points-api-r2xk"}
		}
		deep = append(deep, w)
	}
	tall := b.packageGraph("tall", "Tall", deep, nil)
	if tall.Layout.Height > graphOpenHeight && tall.Open {
		t.Errorf("a tall graph whose dependencies are done is open at %d pixels", tall.Layout.Height)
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
	if rollout.Rows[0].Title.URL != "/work/points-api-r2xk" || rollout.Rows[0].ID != "item-work-points-api-r2xk" {
		t.Errorf("the rows are not in dependency order: %+v", rollout.Rows[0])
	}
	if note := rollout.Rows[0].Note; len(note) != 2 || note[1].Text != " accepts c2." || len(rollout.Rows[1].Note) != 0 {
		t.Errorf("the notes of the rows are %+v and %+v", note, rollout.Rows[1].Note)
	}
	s := siteOf(loyalty(t))
	b := s.bundles[0]
	help := workflow.WorkItem{Meta: workflow.Meta{ID: "work/points-help-x1yz"}, DependsOn: []workflow.ConceptID{"work/points-api-r2xk", "work/points-rollout-h4nb", "work/gone-zzz2"}}
	g := b.packageGraph("other", "Other", []workflow.WorkItem{help}, map[workflow.ConceptID]string{"work/points-api-r2xk": "Points rollout"})
	first := g.Layout.Boxes[1].Status[0].At
	want := []Node{
		{Title: "work/points-help-x1yz", Status: "not in the bundle", Tone: Attention, Label: "work/points-help-x1yz: not in the bundle"},
		{URL: "/work/points-api-r2xk", Title: "Points API", Status: "to deliver, accepted, in Points rollout", Tone: Attention, External: "in Points rollout",
			Label: "Points API: to deliver, accepted, in Points rollout. Implement done, Validate accepted, Deliver not prepared.",
			Marks: []NodeMark{
				{MarkDone, graph.Point{X: first.X - graphIndent, Y: first.Y - graphMarkRise}},
				{MarkAccepted, graph.Point{X: first.X - graphIndent + graphMark + graphMarkGap, Y: first.Y - graphMarkRise}},
				{MarkDue, graph.Point{X: first.X - graphIndent + 2*(graphMark+graphMarkGap), Y: first.Y - graphMarkRise}},
			}},
		{URL: "/work/points-rollout-h4nb", Title: "Points rollout", Status: "deprecated", Tone: Neutral, Label: "Points rollout: deprecated"},
		{Title: "work/gone-zzz2", Status: "not in the bundle", Tone: Attention, Label: "work/gone-zzz2: not in the bundle"},
	}
	if !reflect.DeepEqual(g.Nodes, want) || !reflect.DeepEqual(g.Edges, []Edge{{Done: true}, {}, {}}) || g.Caption != "Dependency graph of Other" {
		t.Errorf("the graph is %+v", g)
	}
	if g.Keys != (GraphKeys{Waits: true, Done: true, External: true, Marks: true}) || !g.Open || g.Summary != "1 work item, 3 dependencies, 2 not done" {
		t.Errorf("the graph says %q, open %t, with the keys %+v", g.Summary, g.Open, g.Keys)
	}
	if first.X-graphIndent != g.Layout.Boxes[1].Title[0].At.X {
		t.Errorf("the marks start at %d, the title at %d", first.X-graphIndent, g.Layout.Boxes[1].Title[0].At.X)
	}
	if got := nodeMarks([]Step{{Mark: MarkDone}}, nil); got != nil {
		t.Errorf("a node without a status line has the marks %+v", got)
	}
}

func TestEachStepOfTheTrackSaysWhereItStands(t *testing.T) {
	_, b := refundsBundle(t)
	rename := workflow.CommitMessage{Meta: workflow.Meta{ID: "deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm"}}
	start := workflow.CommitMessage{Meta: workflow.Meta{ID: "deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt"}}
	for name, c := range map[string]struct {
		item    snapshot.Item
		words   [3]string
		marks   [3]Mark
		current int
		link    string
	}{
		"delivered":               {snapshot.Item{State: snapshot.ItemDelivered, Stage: progress.DeliveryPrepared, Class: snapshot.Proven, Next: next.Next{Step: next.Done}}, [3]string{"done", "proven", "delivered"}, [3]Mark{MarkDone, MarkDone, MarkDone}, -1, ""},
		"to apply":                {snapshot.Item{State: snapshot.ItemToApply, Stage: progress.DeliveryPrepared, Class: snapshot.Proven, Progress: progress.Item{CommitMessages: []workflow.CommitMessage{start}}}, [3]string{"done", "proven", "prepared"}, [3]Mark{MarkDone, MarkDone, MarkDue}, 2, "/deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt"},
		"to apply in two commits": {snapshot.Item{State: snapshot.ItemToApply, Stage: progress.DeliveryPrepared, Class: snapshot.Proven, Progress: progress.Item{CommitMessages: []workflow.CommitMessage{rename, start}}}, [3]string{"done", "proven", "prepared"}, [3]Mark{MarkDone, MarkDone, MarkDue}, 2, "/deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm"},
		"stale":                   {snapshot.Item{State: snapshot.ItemToDeliver, Stage: progress.Validated, Class: snapshot.Passed, Next: next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAfterDelivery}}, [3]string{"done", "passed", "out of date"}, [3]Mark{MarkDone, MarkDone, MarkDue}, 2, ""},
		"to validate":             {snapshot.Item{State: snapshot.ItemToValidate, Stage: progress.Implemented, Class: snapshot.Unvalidated}, [3]string{"done", "not validated", "not prepared"}, [3]Mark{MarkDone, MarkDue, MarkPending}, 1, ""},
		"failing":                 {snapshot.Item{State: snapshot.ItemFailing, Stage: progress.Implemented, Class: snapshot.Failing}, [3]string{"done", "failing", "not prepared"}, [3]Mark{MarkDone, MarkFailing, MarkPending}, 0, ""},
		"to implement":            {snapshot.Item{State: snapshot.ItemToImplement, Stage: progress.Defined, Class: snapshot.Unvalidated}, [3]string{"not started", "not validated", "not prepared"}, [3]Mark{MarkDue, MarkPending, MarkPending}, 0, ""},
		"waiting":                 {snapshot.Item{State: snapshot.ItemWaiting, Stage: progress.Defined, Class: snapshot.Unvalidated}, [3]string{"not started", "not validated", "not prepared"}, [3]Mark{MarkPending, MarkPending, MarkPending}, -1, ""},
	} {
		steps := track(b, c.item)
		for i, step := range steps {
			if step.Word.Text != c.words[i] || step.Mark != c.marks[i] || step.Current != (i == c.current) {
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
