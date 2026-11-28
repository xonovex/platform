package screen

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	bundleread "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/flowtest"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// flowAt builds the flow page of the view that the query names.
func flowAt(t *testing.T, s snapshot.Snapshot, query string) (Page, Flow) {
	t.Helper()
	view, _, ok := route.ParseFlow(query)
	if !ok {
		t.Fatalf("%q is no flow query", query)
	}
	page, found := Build(s, route.Page{Kind: route.Flow, View: view})
	if !found {
		t.Fatalf("the flow page of %q is not found", query)
	}
	return page, page.Body.(Flow)
}

func large(t *testing.T) snapshot.Snapshot {
	t.Helper()
	return snapshot.OfBundle(snapshot.Snapshot{}, flowtest.Large("plans/large", now), now)
}

// modelSnapshot is the Snapshot of a model built in memory, every list in
// concept ID order.
func modelSnapshot(m workflow.Model) snapshot.Snapshot {
	return snapshot.OfBundle(snapshot.Snapshot{}, snapshot.Read{Path: "plans/model", Result: bundleread.Result{Model: &m}, Times: map[string]time.Time{}}, now)
}

func flowMeta(id, title string) workflow.Meta {
	return workflow.Meta{ID: workflow.ConceptID(id), Path: id + ".md", Header: workflow.Header{Title: title, Generated: workflow.Event{By: "agent", At: now.Add(-time.Hour)}}}
}

// settled is a model with n settled decisions.
func settled(n int) snapshot.Snapshot {
	m := workflow.Model{}
	for i := range n {
		m.Decisions = append(m.Decisions, workflow.Decision{Meta: flowMeta(fmt.Sprintf("decisions/d%02d-aaaa", i), fmt.Sprintf("Decision %d", i)), State: workflow.Settled})
	}
	return modelSnapshot(m)
}

// oddities is a model with the documents and links that the fixtures do not
// hold: a research file and a decision that cite each other, a link from a
// research file that adds two kinds of one family, a
// critique of a plan and a decision that the bundle lacks, a link from a file
// outside the flow, notes of a deprecated work item, two verdicts of one item
// and one of an unknown item, and a pull request that does not match its
// verdict.
func oddities() snapshot.Snapshot {
	gone := flowMeta("work/gone-aaaa", "Gone")
	gone.Header.Status = workflow.Deprecated
	answer := flowMeta("decisions/answer-aaaa", "Answer")
	answer.Header.Sources = []workflow.Source{{Resource: "/research/second-bbbb.md"}}
	second := flowMeta("research/second-bbbb", "Second")
	second.Header.Sources = []workflow.Source{{Resource: "../decisions/answer-aaaa.md"}}
	old := flowMeta("verdicts/live-bbbb-old", "Old verdict")
	old.Header.Generated.At = now.Add(-2 * time.Hour)
	return modelSnapshot(workflow.Model{
		Research: []workflow.Research{
			{Meta: flowMeta("research/first-aaaa", "First")},
			{Meta: second, Corrects: []workflow.ConceptID{"research/first-aaaa"}, Questions: []workflow.Question{{ID: "q1"}}},
		},
		Decisions: []workflow.Decision{{Meta: answer, State: workflow.Settled, Answers: []workflow.Answer{{Research: "research/second-bbbb", Question: "q1"}}}},
		Critiques: []workflow.Critique{{Meta: flowMeta("critiques/lost-aaaa", "Lost critique"), Plan: "plan"}},
		WorkItems: []workflow.WorkItem{
			{Meta: gone, Kind: workflow.Item},
			{Meta: flowMeta("work/live-bbbb", "Live"), Kind: workflow.Item, Decisions: []workflow.ConceptID{"decisions/answer-aaaa", "decisions/missing-zzzz"}, DependsOn: []workflow.ConceptID{"notes/other"}},
		},
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: flowMeta("implementation/gone-aaaa/notes", "Notes of Gone"), Work: "work/gone-aaaa"}},
		Verdicts: []workflow.Verdict{
			{Meta: flowMeta("verdicts/live-bbbb", "Verdict"), Work: "work/live-bbbb"},
			{Meta: old, Work: "work/live-bbbb"},
			{Meta: flowMeta("verdicts/lost-zzzz", "Lost verdict"), Work: "work/lost-zzzz"},
		},
		PullRequests: []workflow.PullRequest{{Meta: flowMeta("deliveries/live-bbbb/pull-request", "Pull request"), Work: "work/live-bbbb", Verdict: "verdicts/live-bbbb"}},
	})
}

func boxOf(f Flow, key string) (FlowBox, bool) {
	for _, b := range f.Graph.Boxes {
		if b.Key == key {
			return b, true
		}
	}
	return FlowBox{}, false
}

func lineOf(f Flow, from, to string) (FlowLine, bool) {
	for _, l := range f.Graph.Lines {
		if l.From == from && l.To == to {
			return l, true
		}
	}
	return FlowLine{}, false
}

func keys(f Flow) []string {
	var out []string
	for _, b := range f.Graph.Boxes {
		out = append(out, b.Key)
	}
	return out
}

func entryOf(f Flow, key string) (FlowEntry, bool) {
	for _, c := range f.List {
		for _, e := range c.Entries {
			if e.Box.Key == key {
				return e, true
			}
		}
	}
	return FlowEntry{}, false
}

func TestTheFlowPageSitsUnderTheOverviewOfItsBundle(t *testing.T) {
	page, f := flowAt(t, loyalty(t), "")
	if page.Head.Title != "Flow" || page.Head.Eyebrow[0].Text != "Change: Loyalty points" || page.Frame.Title != "Flow: Loyalty points" {
		t.Errorf("the head is %+v, the frame title %q", page.Head, page.Frame.Title)
	}
	if got := page.Frame.Crumbs; len(got) != 2 || got[0] != link("Overview", "/") || got[1] != text("Flow") {
		t.Errorf("the crumbs are %+v", got)
	}
	if got := page.Head.Lead[0].Text; got != "8 current documents in 5 phases, with 4 links." {
		t.Errorf("the lead is %q", got)
	}
	if f.Reset != link("Reset the view", "/flow/") || f.Focus != nil || f.Notices != nil || f.Hidden != nil {
		t.Errorf("the default view has %+v", f)
	}
	if f.Graph.Caption != "Flow of the documents" || f.Graph.Head != flowHead || f.Graph.Height <= f.Graph.Head || f.Graph.Width == 0 {
		t.Errorf("the drawing is %+v", f.Graph)
	}
	if !page.Frame.Wide || page.Frame.Nav[1] != (NavEntry{Text: "Flow", URL: "/flow/", Count: "8", Current: true}) || page.Frame.Nav[0].Current {
		t.Errorf("the frame of the flow page is wide %v with the navigation %+v", page.Frame.Wide, page.Frame.Nav)
	}
	if band := f.Graph.Bands[1]; band.TitleAt != (graph.Point{X: band.X + flowTitleInset, Y: flowTitleLine}) || band.FoldAt.Y != flowFoldLine {
		t.Errorf("the titles of a band sit at %+v and %+v", band.TitleAt, band.FoldAt)
	}
	// The fold link takes a tap on the whole foot of the head, below the title.
	if band := f.Graph.Bands[1]; band.Target.X != band.X || band.Target.Width != band.Width || band.Target.Y+band.Target.Height != flowHead || band.Target.Height < 24 || band.Target.Y <= flowTitleLine {
		t.Errorf("the fold link of a band takes a tap on %+v", band.Target)
	}
}

func TestEveryDocumentOfTheFlowLinksItsFocusView(t *testing.T) {
	s := refunds(t)
	overview := build(t, s, "/")
	if overview.Frame.Wide || overview.Frame.Nav[1].Text != "Flow" || overview.Frame.Nav[1].Count != "23" || overview.Frame.Nav[1].Current {
		t.Errorf("the navigation of the overview is %+v", overview.Frame.Nav)
	}
	if got := overview.Body.(Overview).Flow; got != link("Flow of the documents", "/flow/") {
		t.Errorf("the overview links the flow with %+v", got)
	}
	if got := build(t, s, "/plan").Head.Action; got != link("Show in the flow", "/flow/?focus=plan#flow-plan") {
		t.Errorf("the plan shows the flow with %+v", got)
	}
	if got := build(t, s, "/deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt").Head.Action.URL; got != "/flow/?focus=deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt#flow-deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt" {
		t.Errorf("a commit message shows the flow at %q", got)
	}
	item := build(t, s, "/work/refund-api-k3ne")
	if item.Head.Action.URL != "" || item.Body.(WorkItem).Status.Flow != link("Show in the flow", "/flow/?focus=work/refund-api-k3ne#flow-work/refund-api-k3ne") {
		t.Errorf("a work item shows the flow with %+v and %+v", item.Head.Action, item.Body.(WorkItem).Status.Flow)
	}
	if got := build(t, s, "/work/refund-bundle-p4kg").Body.(PackageFile).Status.Flow.URL; got != "/flow/?focus=work/refund-bundle-p4kg#flow-work/refund-bundle-p4kg" {
		t.Errorf("a package file shows the flow at %q", got)
	}
	for _, p := range []string{"/log/2026-11-15-validating-work-item-66cz", "/notes/idea"} {
		if got := build(t, s, p).Head.Action; got.URL != "" {
			t.Errorf("%s, which the flow does not show, links %+v", p, got)
		}
	}
}

func TestTheFocusedDocumentKeepsItsColumn(t *testing.T) {
	s := loyalty(t)
	_, f := flowAt(t, s, "phases=plan&phases=work&focus=decisions/points-latency-kept-q3fa")
	if _, found := boxOf(f, "decisions/points-latency-kept-q3fa"); !found || f.Graph.Bands[0].Column != snapshot.DecisionsColumn {
		t.Errorf("a focus in a hidden phase gives the bands %+v", f.Graph.Bands)
	}
	hide := f.Controls[0].Options[0]
	if hide.Text != "Decisions: shown" || hide.Name != "Decisions: shown. Hide Decisions and clear the focus." || hide.Href != "/flow/?phases=plan&phases=work#flow-controls" {
		t.Errorf("the control of the column of the focus is %+v", hide)
	}
	self, _ := boxOf(f, "decisions/points-latency-kept-q3fa")
	if self.FocusAt != "" || self.Focus != FocusSelf {
		t.Errorf("the focused box links its focus view %q", self.FocusAt)
	}
}

func TestALineOfAGroupGivesNoDetails(t *testing.T) {
	_, f := flowAt(t, large(t), "")
	research, _ := entryOf(f, "research/whole-bundle-view-rkrk")
	if len(research.LeadsTo) == 0 {
		t.Fatal("the research leads nowhere")
	}
	for _, l := range research.LeadsTo {
		if strings.HasSuffix(l.Target.Text, " (group)") && l.Detail != nil {
			t.Errorf("a line to a group gives the details %v", l.Detail)
		}
	}
}

func TestAFamilyMemberHasAFlowPageOfItsOwn(t *testing.T) {
	s := shop(t)
	page, found := Build(s, route.Page{Kind: route.Flow, Bundle: "payments-api"})
	if !found {
		t.Fatal("the member has no flow page")
	}
	if got := page.Frame.Crumbs; len(got) != 3 || got[1].URL != "/payments-api/" || got[2] != text("Flow") {
		t.Errorf("the crumbs are %+v", got)
	}
	if f := page.Body.(Flow); f.Reset.URL != "/payments-api/flow/" {
		t.Errorf("the reset leads to %q", f.Reset.URL)
	}
}

func TestAViewOfAPhaseOrAGroupTheFlowDoesNotHaveIsNotFound(t *testing.T) {
	s := loyalty(t)
	for _, view := range []route.FlowView{{Phases: []string{"drafts"}}, {Open: []string{"plan:none"}}, {Closed: []string{"seeds:none"}}} {
		if _, found := Build(s, route.Page{Kind: route.Flow, View: view}); found {
			t.Errorf("the view %+v has a page", view)
		}
	}
	if _, found := Build(neverValid(t), route.Page{Kind: route.Flow}); found {
		t.Error("a bundle without a valid read has a flow page")
	}
}

func TestAColumnShowsUpToEightDocumentsAndFoldsItsGroupsAboveThat(t *testing.T) {
	_, eight := flowAt(t, settled(8), "")
	if len(eight.Graph.Boxes) != 8 || strings.Contains(eight.Graph.Bands[0].Fold.Name, "Unfold") {
		t.Errorf("eight decisions give the boxes %v and the fold %+v", keys(eight), eight.Graph.Bands[0].Fold)
	}
	page, nine := flowAt(t, settled(9), "")
	group, found := boxOf(nine, "decisions:settled")
	if len(nine.Graph.Boxes) != 1 || !found || group.Kind != GroupBox || group.Title != "Settled decisions" || group.Eyebrow != "Group of 9 decisions" || stateText(group.State) != "9 settled" || group.Tone != Positive {
		t.Errorf("nine decisions give %+v", nine.Graph.Boxes)
	}
	if group.Href != "/flow/?open=decisions:settled#flow-decisions/d00-aaaa" || group.Name != "Group of 9 decisions: Settled decisions. 9 settled. Unfold the group." {
		t.Errorf("the group leads to %q and is named %q", group.Href, group.Name)
	}
	if got := page.Head.Lead[0].Text; got != "9 current documents in 1 phase, with 0 links. Groups with more than 8 documents are folded." {
		t.Errorf("the lead is %q", got)
	}
	if fold := nine.Graph.Bands[0].Fold; fold == nil || fold.Text != "Unfold" || fold.Name != "Unfold Decisions" || fold.Href != group.Href {
		t.Errorf("the fold of the column is %+v", fold)
	}
}

func TestTheDefaultViewOfTheLargeBundleFoldsItsLargeColumns(t *testing.T) {
	page, f := flowAt(t, large(t), "")
	want := []string{"research/whole-bundle-view-rkrk", "decisions:settled", "plan", "critiques/round-1-ckck", "critiques/round-2-ckck", "work:none", "implementation:none", "verdicts:none", "close-out", "seeds:1", "seeds:2", "seeds:3", "seeds:4"}
	if got := keys(f); !slices.Equal(got, want) {
		t.Errorf("the boxes are %v", got)
	}
	if len(f.Graph.Lines) != 15 {
		t.Errorf("%d lines", len(f.Graph.Lines))
	}
	if got := page.Head.Lead[0].Text; got != "95 current documents and 4 follow-up seeds in 9 phases, with 279 links. Groups with more than 8 documents are folded." {
		t.Errorf("the lead is %q", got)
	}
	applies, _ := lineOf(f, "decisions:settled", "work:none")
	if applies.Count != flowtest.Applies || applies.Label != "84" || applies.Family != route.ApplyLinks || applies.Title != "Settled decisions leads to Work items without a package: 84 applies" {
		t.Errorf("the line of the applied decisions is %+v", applies)
	}
	decisions, _ := boxOf(f, "decisions:settled")
	work, _ := boxOf(f, "work:none")
	notes, _ := boxOf(f, "implementation:none")
	if decisions.Inner != flowtest.DecisionOrder || work.Inner != flowtest.ItemOrder || notes.Title != "Notes of 17 work items" || notes.Eyebrow != "Group of 17 documents" {
		t.Errorf("the groups are %+v, %+v and %+v", decisions, work, notes)
	}
	if notes.Href != "/flow/?open=work:none#flow-implementation/w01-wkwk/notes" {
		t.Errorf("the notes unfold with their work items at %q", notes.Href)
	}
	if got := f.Controls[3].Options[1].Text; got != "Unfold all: 99 boxes, 204 lines" {
		t.Errorf("the unfold control says %q", got)
	}
	if got := f.Hidden[0].Text; got != "21 deprecated and corrected documents are hidden." {
		t.Errorf("the hidden documents are %q", got)
	}
}

func TestTheWorkChainFoldsAndUnfoldsWithItsWorkItems(t *testing.T) {
	_, f := flowAt(t, large(t), "open=work:none")
	columns := map[string]int{}
	for _, b := range f.Graph.Boxes {
		if b.Kind == DocumentBox {
			columns[strings.SplitN(b.Key, "/", 2)[0]]++
		}
	}
	if columns["work"] != flowtest.Items || columns["implementation"] != flowtest.Items || columns["verdicts"] != flowtest.Items {
		t.Errorf("the unfolded work group shows %v", columns)
	}
	if fold := f.Graph.Bands[4].Fold; fold == nil || fold.Name != "Fold Work" || fold.Href != "/flow/#flow-work:none" {
		t.Errorf("the fold of the work column is %+v", fold)
	}
	_, alone := flowAt(t, large(t), "phases=implementation")
	if len(alone.Graph.Boxes) != 1 {
		t.Errorf("the notes without their work items fold by their own count: %v", keys(alone))
	}
}

func TestFoldOpenAndClosedChangeTheFoldingRule(t *testing.T) {
	s := loyalty(t)
	_, all := flowAt(t, s, "fold=all")
	pack, found := boxOf(all, "work:work/points-rollout-h4nb")
	if !found || pack.Title != "Points rollout" || pack.Eyebrow != "Work package" || pack.Href != "/flow/?fold=all&open=work:work/points-rollout-h4nb#flow-work/points-rollout-h4nb" {
		t.Errorf("fold=all gives %v, the package %+v", keys(all), pack)
	}
	if got := all.Graph.Bands[2].Fold; got == nil || got.Href != pack.Href {
		t.Errorf("the fold of the work column is %+v", got)
	}
	page, _ := flowAt(t, s, "fold=all")
	if !strings.HasSuffix(page.Head.Lead[0].Text, " Every group is folded.") {
		t.Errorf("the lead is %q", page.Head.Lead[0].Text)
	}
	_, closed := flowAt(t, s, "closed=work:work/points-rollout-h4nb")
	if _, found := boxOf(closed, "work:work/points-rollout-h4nb"); !found || len(closed.Graph.Clusters) != 0 {
		t.Errorf("closed gives %v", keys(closed))
	}
	_, l := flowAt(t, large(t), "fold=none")
	if len(l.Graph.Boxes) != 99 || len(l.Graph.Lines) != 204 {
		t.Errorf("fold=none gives %d boxes and %d lines", len(l.Graph.Boxes), len(l.Graph.Lines))
	}
	none, _ := flowAt(t, large(t), "fold=none")
	if !strings.HasSuffix(none.Head.Lead[0].Text, " Every group is unfolded.") {
		t.Errorf("the lead is %q", none.Head.Lead[0].Text)
	}
	_, reclosed := flowAt(t, large(t), "fold=none&closed=decisions:settled")
	if _, found := boxOf(reclosed, "decisions:settled"); !found {
		t.Error("closed folds a group against fold=none")
	}
	_, opened := flowAt(t, large(t), "open=decisions:settled")
	if _, found := boxOf(opened, "decisions/d01-dkdk"); !found {
		t.Error("open unfolds a group against the rule")
	}
	if got := opened.Controls[3].Options[0]; got.Current {
		t.Error("a view with an open group is not the default folding")
	}
}

func TestTheLoyaltyPointsFlowShowsTheAcceptedItemInItsPackage(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "")
	api, _ := boxOf(f, "work/points-api-r2xk")
	if stateText(api.State) != "to deliver, accepted" || api.Tone != Attention || api.Old || api.FocusAt != "/flow/?focus=work/points-api-r2xk#flow-work/points-api-r2xk" {
		t.Errorf("Points API is %+v", api)
	}
	if len(f.Graph.Clusters) != 1 {
		t.Fatalf("clusters %+v", f.Graph.Clusters)
	}
	c := f.Graph.Clusters[0]
	inside := api.Layout.X >= c.Box.X && api.Layout.X+api.Layout.Width <= c.Box.X+c.Box.Width && api.Layout.Y >= c.Box.Y && api.Layout.Y+api.Layout.Height <= c.Box.Y+c.Box.Height
	if c.Title != "Points rollout (package)" || !inside || c.Fold.Href != "/flow/?closed=work:work/points-rollout-h4nb#flow-work:work/points-rollout-h4nb" {
		t.Errorf("the cluster %+v holds Points API at %+v: %v", c, api.Layout, inside)
	}
	// The fold link of the cluster takes a tap on the strip above its items.
	if c.Target.X != c.Box.X || c.Target.Y != c.Box.Y || c.Target.Width != c.Box.Width || c.Target.Height != graph.ClusterTop || c.Target.Height < 24 || c.Target.Y+c.Target.Height > api.Layout.Y {
		t.Errorf("the fold link of the cluster takes a tap on %+v above Points API at %+v", c.Target, api.Layout)
	}
	verdict, _ := boxOf(f, "verdicts/points-api-r2xk")
	if verdict.State[0] != word("accepted", Positive) || verdict.Tone != Positive {
		t.Errorf("the verdict is %+v", verdict)
	}
	accepts, _ := entryOf(f, "decisions/points-latency-kept-q3fa")
	if len(accepts.LeadsTo) != 1 || accepts.LeadsTo[0].Words != "accepts" || !slices.Equal(accepts.LeadsTo[0].Detail, []string{"c2, in force"}) {
		t.Errorf("the acceptance in the list is %+v", accepts.LeadsTo)
	}
}

func TestAWithdrawnAcceptanceSaysWhyInTheList(t *testing.T) {
	_, f := flowAt(t, credit(t), "old=show")
	first, _ := entryOf(f, "decisions/credit-latency-first-m2qd")
	var details []string
	for _, l := range first.LeadsTo {
		details = append(details, l.Detail...)
	}
	if !slices.Contains(details, "c2, c3, withdrawn: deprecated") {
		t.Errorf("the deprecated decision leads with %v", details)
	}
	if first.Box.Old != true || first.Box.State[0] != word("deprecated", Neutral) {
		t.Errorf("the deprecated decision is %+v", first.Box)
	}
	page, _ := flowAt(t, credit(t), "old=show")
	if got := page.Head.Lead[0].Text; !strings.HasPrefix(got, "5 documents in 4 phases") {
		t.Errorf("the lead of a view with the old documents is %q", got)
	}
}

func TestTheLinksInsideAColumnAreCountedOrDrawn(t *testing.T) {
	s := loyalty(t)
	_, counted := flowAt(t, s, "")
	api, _ := entryOf(counted, "work/points-api-r2xk")
	if api.Box.Inner != 1 || api.Inner != "1 link in this phase" || api.Box.Name != "Work item: Points API. to deliver, accepted. 1 link in this phase." {
		t.Errorf("the counted box is %+v", api)
	}
	if _, drawn := lineOf(counted, "work/points-api-r2xk", "work/points-email-t6jw"); drawn {
		t.Error("a counted link is drawn")
	}
	if i := slices.IndexFunc(api.LeadsTo, func(l FlowLeads) bool { return l.To == "work/points-email-t6jw" }); i < 0 || !api.LeadsTo[i].Inside || api.LeadsTo[i].Words != "depends on" {
		t.Errorf("the list leads %+v", api.LeadsTo)
	}
	_, drawn := flowAt(t, s, "inner=draw")
	if _, found := lineOf(drawn, "work/points-api-r2xk", "work/points-email-t6jw"); !found {
		t.Error("a drawn link inside a column has no line")
	}
	if got := drawn.Controls[2].Options; len(got) != 1 || got[0].Text != "Links inside a phase: drawn" || !got[0].Current || got[0].Href != "/flow/#flow-controls" {
		t.Errorf("a bundle without old documents has the show controls %+v", got)
	}
	_, focused := flowAt(t, s, "inner=count&focus=work/points-api-r2xk")
	if got := focused.Controls[2].Options[0]; got.Text != "Links inside a phase: counted" || got.Href != "/flow/?focus=work/points-api-r2xk#flow-controls" {
		t.Errorf("the inner control of a focus view is %+v", got)
	}
	_, named := flowAt(t, s, "old=show")
	if got := named.Controls[2].Options[0]; got.Text != "Deprecated and corrected (0): shown" || !got.Current || got.Href != "/flow/#flow-controls" {
		t.Errorf("a view that shows the old documents of a bundle without them has the control %+v", got)
	}
}

func TestTheFocusPathReachesItsStepsWithTheWorkChainFree(t *testing.T) {
	s := large(t)
	path := func(query string) []string {
		_, f := flowAt(t, s, query)
		var out []string
		for _, b := range f.Graph.Boxes {
			if b.Focus == FocusSelf || b.Focus == FocusPath {
				out = append(out, b.Key)
			}
		}
		return out
	}
	up := path("focus=work/w05-wkwk&around=up")
	want := []string{"decisions/d21-dkdk", "decisions/d22-dkdk", "decisions/d23-dkdk", "decisions/d24-dkdk", "decisions/d25-dkdk", "work/w03-wkwk", "work/w04-wkwk", "work/w05-wkwk", "implementation/w03-wkwk/notes", "implementation/w04-wkwk/notes", "implementation/w05-wkwk/notes", "verdicts/w03-wkwk", "verdicts/w04-wkwk", "verdicts/w05-wkwk"}
	if !slices.Equal(up, want) {
		t.Errorf("one step up reaches %v", up)
	}
	down := path("focus=work/w05-wkwk&around=down")
	if slices.Contains(down, "work/w04-wkwk") || !slices.Contains(down, "work/w16-wkwk") || !slices.Contains(down, "verdicts/w05-wkwk") || !slices.Contains(down, "implementation/w07-wkwk/notes") {
		t.Errorf("one step down reaches %v", down)
	}
	one, two, all := path("focus=work/w05-wkwk"), path("focus=work/w05-wkwk&steps=2"), path("focus=work/w05-wkwk&steps=all")
	if len(one) >= len(two) || len(two) >= len(all) || !slices.Contains(two, "work/w02-wkwk") || slices.Contains(one, "work/w02-wkwk") {
		t.Errorf("1, 2 and all steps reach %d, %d and %d documents", len(one), len(two), len(all))
	}
	notes := path("focus=implementation/w05-wkwk/notes&around=up")
	if !slices.Contains(notes, "work/w03-wkwk") {
		t.Errorf("the link from the notes to their work item is no step: %v", notes)
	}
	unchained := path("focus=work/w05-wkwk&links=applies&links=feeds&links=order")
	if slices.Contains(unchained, "verdicts/w05-wkwk") {
		t.Errorf("a view without the work chain brings no chain: %v", unchained)
	}
}

func TestTheRestOfAFocusIsHiddenOrDimmed(t *testing.T) {
	s := loyalty(t)
	page, hidden := flowAt(t, s, "focus=work/points-api-r2xk")
	if got := keys(hidden); !slices.Equal(got, []string{"decisions/points-latency-kept-q3fa", "work/points-api-r2xk", "work/points-email-t6jw", "implementation/points-api-r2xk/notes", "verdicts/points-api-r2xk"}) {
		t.Errorf("the path is %v", got)
	}
	if got := page.Head.Lead[0].Text; got != "5 documents on the path of Points API, 1 step each way. The other documents are hidden." {
		t.Errorf("the lead is %q", got)
	}
	f := hidden.Focus
	if f == nil || f.Box.Eyebrow != "Focus: Work item" || f.Counts != "1 upstream, 3 downstream, 3 hidden. The work chain of each work item on the path comes with it." || f.Page != link("Open the page", "/work/points-api-r2xk") {
		t.Fatalf("the focus panel is %+v", f)
	}
	if f.Clear != link("Clear the focus", "/flow/#flow-work/points-api-r2xk") || f.Options[0].Options[1].Href != "/flow/?focus=work/points-api-r2xk&around=up#flow-work/points-api-r2xk" || !f.Options[0].Options[0].Current {
		t.Errorf("the focus links are %+v and %+v", f.Clear, f.Options[0])
	}
	if len(f.Options) != 3 || f.Options[0].Label != "Around" || f.Options[1].Options[2].Href != "/flow/?focus=work/points-api-r2xk&steps=all#flow-work/points-api-r2xk" || !f.Options[1].Options[0].Current || f.Options[2].Options[1].Href != "/flow/?focus=work/points-api-r2xk&rest=dim#flow-work/points-api-r2xk" || !f.Options[2].Options[0].Current {
		t.Errorf("the steps %+v and the rest %+v", f.Options[1], f.Options[2])
	}
	if got := hidden.Hidden; len(got) != 5 || got[0].Text != "3 documents off the path are hidden." || got[2].Text != "Show the rest dimmed." || got[4].Text != "Show 2 steps." {
		t.Errorf("the hidden sentence is %+v", got)
	}
	for _, l := range hidden.Graph.Lines {
		if !l.OnPath || l.Rest {
			t.Errorf("the line %s to %s is off the path", l.From, l.To)
		}
	}
	if len(hidden.Legend.Boxes) != 6 || hidden.Legend.Notes[0] != "A thick line lies on the path of the focus." {
		t.Errorf("the legend is %+v", hidden.Legend)
	}
	page, dimmed := flowAt(t, s, "focus=work/points-api-r2xk&rest=dim")
	if len(dimmed.Graph.Boxes) != 8 || dimmed.Hidden != nil || dimmed.Focus.Counts != "1 upstream, 3 downstream, 3 dimmed. The work chain of each work item on the path comes with it." {
		t.Errorf("the dimmed view has %v and the counts %q", keys(dimmed), dimmed.Focus.Counts)
	}
	if !strings.HasSuffix(page.Head.Lead[0].Text, "The other documents are dimmed.") || len(dimmed.Legend.Boxes) != 7 {
		t.Errorf("the lead is %q", page.Head.Lead[0].Text)
	}
	rest, _ := boxOf(dimmed, "plan")
	if rest.Focus != FocusRest {
		t.Errorf("the plan is %+v", rest)
	}
}

func TestTheLeadOfAFocusNamesItsReach(t *testing.T) {
	s := large(t)
	for query, want := range map[string]string{
		"focus=work/w05-wkwk&around=up&steps=all": "on the path of Work item 05, every step upstream.",
		"focus=work/w05-wkwk&around=down&steps=2": "on the path of Work item 05, 2 steps downstream.",
	} {
		page, f := flowAt(t, s, query)
		if got := page.Head.Lead[0].Text; !strings.Contains(got, want) {
			t.Errorf("the lead of %q is %q", query, got)
		}
		if strings.Contains(query, "around=up") && strings.Contains(f.Focus.Counts, "downstream") || strings.Contains(query, "around=down") && strings.Contains(f.Focus.Counts, "upstream") {
			t.Errorf("the counts of %q are %q", query, f.Focus.Counts)
		}
	}
	_, all := flowAt(t, s, "focus=work/w05-wkwk&steps=all")
	for _, v := range all.Hidden {
		if strings.HasPrefix(v.Text, "Show ") && strings.HasSuffix(v.Text, " steps.") {
			t.Errorf("a view of every step offers %q", v.Text)
		}
	}
}

func TestAFocusTheViewCannotShowGivesANotice(t *testing.T) {
	s := refunds(t)
	_, unknown := flowAt(t, s, "focus=work/nothing-zzzz")
	if unknown.Focus != nil || len(unknown.Notices) != 1 || unknown.Notices[0].Text[1] != code("work/nothing-zzzz") || unknown.Notices[0].Text[2].Text != " now, so the view has no focus." {
		t.Errorf("an unknown focus gives %+v", unknown.Notices)
	}
	_, entry := flowAt(t, s, "focus=log/2026-11-08-researching-change-eass")
	if entry.Focus != nil || len(entry.Notices) != 1 || entry.Notices[0].Text[0].Text != "The flow does not show " || entry.Notices[0].Text[1].URL == "" {
		t.Errorf("a log entry as the focus gives %+v", entry.Notices)
	}
	_, old := flowAt(t, credit(t), "focus=decisions/credit-latency-first-m2qd")
	if old.Focus == nil || len(old.Notices) != 1 || !strings.HasPrefix(old.Notices[0].Text[0].Text, "The focused document is deprecated or corrected.") {
		t.Errorf("an old focus gives %+v", old.Notices)
	}
}

func TestTheWordsOfEachKindOfDocument(t *testing.T) {
	_, f := flowAt(t, refunds(t), "old=show")
	for key, want := range map[string]string{
		"research/refund-sources-4hki":            "1 open question",
		"research/early-sources-abc2":             "corrected",
		"critiques/refund-plan-phue":              "1 open finding",
		"plan":                                    "verified",
		"work/refund-ledger-q7wd":                 "failing",
		"work/refund-bundle-p4kg":                 "deprecated",
		"implementation/refund-api-k3ne/notes":    "done",
		"verdicts/refund-email-c5rt":              "changed",
		"deliveries/refund-api-k3ne/pull-request": "prepared",
		"deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm": "prepared",
		"deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt":           "prepared",
		"deliveries/refund-api-k3ne/comments/wnd4":                                 "prepared",
		"close-out":                 "partly met",
		"seeds:1":                   "follow-up",
		"decisions/old-window-awz4": "deprecated",
	} {
		b, found := boxOf(f, key)
		if !found || stateText(b.State) != want {
			t.Errorf("%s says %q, want %q", key, stateText(b.State), want)
		}
	}
	seed, _ := boxOf(f, "seeds:1")
	if seed.Kind != SeedBox || seed.Eyebrow != "Follow-up seed" || seed.Href != "/close-out" || seed.FocusAt != "" {
		t.Errorf("the seed is %+v", seed)
	}
	_, l := flowAt(t, large(t), "")
	if plan, _ := boxOf(l, "plan"); plan.State[0] != word("not verified", Attention) {
		t.Errorf("the plan of the large bundle is %+v", plan.State)
	}
	read := flowtest.Large("plans/large", now)
	read.Result.Model.Plan.Header.Verified = []workflow.Event{{By: "human:dana", At: now.Add(-48 * time.Hour)}}
	_, before := flowAt(t, snapshot.OfBundle(snapshot.Snapshot{}, read, now), "")
	if plan, _ := boxOf(before, "plan"); plan.State[0] != word("verified before its last change", Attention) {
		t.Errorf("a plan verified before its change is %+v", plan.State)
	}
	_, pack := flowAt(t, loyalty(t), "")
	if b, _ := boxOf(pack, "work/points-rollout-h4nb"); stateText(b.State) != "waiting" {
		t.Errorf("the package file says %q", stateText(b.State))
	}
}

func TestTheOdditiesOfABundleShowInTheFlow(t *testing.T) {
	_, f := flowAt(t, oddities(), "old=show")
	for key, want := range map[string]string{
		"implementation/gone-aaaa/notes":    "of a deprecated work item",
		"verdicts/lost-zzzz":                "no current work item",
		"verdicts/live-bbbb-old":            "not the latest verdict",
		"deliveries/live-bbbb/pull-request": "does not match the verdict",
		"decisions/missing-zzzz":            "not in the bundle",
		"plan":                              "not in the bundle",
		"work/lost-zzzz":                    "not in the bundle",
	} {
		b, found := boxOf(f, key)
		if !found || stateText(b.State) != want {
			t.Errorf("%s says %q, want %q", key, stateText(b.State), want)
		}
	}
	missing, _ := boxOf(f, "decisions/missing-zzzz")
	if missing.Kind != MissingBox || !missing.Old || missing.Href != "" || missing.Tone != Attention || missing.Eyebrow != "Not in the bundle" {
		t.Errorf("the missing decision is %+v", missing)
	}
	feeds, _ := lineOf(f, "research/second-bbbb", "decisions/answer-aaaa")
	if feeds.Count != 2 || !slices.Equal(feeds.Kinds, []string{"answers", "cites"}) || !strings.HasSuffix(feeds.Title, ": 2 feeds (answers, cites)") {
		t.Errorf("the merged line is %+v", feeds)
	}
	verdict, _ := entryOf(f, "verdicts/live-bbbb")
	if len(verdict.LeadsTo) != 1 || !slices.Equal(verdict.LeadsTo[0].Detail, []string{"does not match"}) {
		t.Errorf("the verdict leads %+v", verdict.LeadsTo)
	}
	for _, b := range f.Graph.Boxes {
		if strings.HasPrefix(b.Key, "notes/") {
			t.Errorf("a file outside the flow has the box %+v", b)
		}
	}
	_, cycle := flowAt(t, oddities(), "focus=decisions/answer-aaaa")
	if !strings.HasPrefix(cycle.Focus.Counts, "1 upstream, 4 downstream,") {
		t.Errorf("a document both upstream and downstream counts once: %q", cycle.Focus.Counts)
	}
	_, matching := flowAt(t, refunds(t), "")
	if e, _ := entryOf(matching, "verdicts/refund-api-k3ne"); !slices.ContainsFunc(e.LeadsTo, func(l FlowLeads) bool { return slices.Equal(l.Detail, []string{"matches"}) }) {
		t.Errorf("the verdict of the refund API leads %+v", e.LeadsTo)
	}
}

func TestTheControlsChangeOneThingOfTheView(t *testing.T) {
	_, f := flowAt(t, refunds(t), "")
	phases, links, show, folding := f.Controls[0], f.Controls[1], f.Controls[2], f.Controls[3]
	if phases.Label != "Phases" || len(phases.Options) != 10 || phases.Options[7] != (Control{Text: "Deliveries: shown", Name: "Deliveries: shown. Hide Deliveries.", Href: "/flow/?phases=close-out&phases=critiques&phases=decisions&phases=implementation&phases=plan&phases=research&phases=seeds&phases=verdicts&phases=work#flow-controls", Current: true}) {
		t.Errorf("the phases are %+v", phases)
	}
	if links.Options[4] != (Control{Text: "Revisions: hidden", Name: "Revisions: hidden. Show Revisions.", Href: "/flow/?links=applies&links=chain&links=feeds&links=order&links=revisions#flow-controls"}) || !links.Options[0].Current {
		t.Errorf("the links are %+v", links)
	}
	if show.Options[0] != (Control{Text: "Deprecated and corrected (3): hidden", Name: "Deprecated and corrected (3): hidden. Show 3 deprecated and corrected documents.", Href: "/flow/?old=show#flow-controls"}) {
		t.Errorf("the old control is %+v", show.Options[0])
	}
	if folding.Options[0] != (Control{Text: "Default", Name: "Fold by the default rule", Href: "/flow/#flow-controls", Current: true}) || folding.Options[2].Href != "/flow/?fold=all#flow-controls" {
		t.Errorf("the folding is %+v", folding)
	}
	_, without := flowAt(t, refunds(t), "phases=close-out&phases=critiques&phases=decisions&phases=implementation&phases=plan&phases=research&phases=seeds&phases=verdicts&phases=work")
	if got := without.Hidden; len(got) != 5 || got[0].Text != "3 deprecated and corrected documents and the Deliveries phase are hidden." || got[4] != link("Show Deliveries.", "/flow/?phases=close-out&phases=critiques&phases=decisions&phases=deliveries&phases=implementation&phases=plan&phases=research&phases=seeds&phases=verdicts&phases=work#flow-controls") {
		t.Errorf("the hidden sentence is %+v", got)
	}
	if got := without.Controls[0].Options[7]; got.Current || got.Href != "/flow/#flow-controls" {
		t.Errorf("showing the last hidden phase gives the default view: %+v", got)
	}
	_, empty := flowAt(t, refunds(t), "phases=")
	if len(empty.Graph.Boxes) != 0 || len(empty.List) != 0 || empty.Controls[0].Options[0].Href != "/flow/?phases=research#flow-controls" {
		t.Errorf("a view without phases has %v and the phases %+v", keys(empty), empty.Controls[0].Options[0])
	}
	_, single := flowAt(t, credit(t), "phases=decisions&phases=plan&phases=work")
	if got := single.Hidden[0].Text; got != "1 deprecated or corrected document and the Verdicts phase are hidden." {
		t.Errorf("the hidden sentence is %q", got)
	}
	_, one := flowAt(t, credit(t), "")
	if got := one.Hidden[0].Text; got != "1 deprecated or corrected document is hidden." {
		t.Errorf("the hidden sentence is %q", got)
	}
	_, old := flowAt(t, credit(t), "old=show")
	if got := old.Controls[2].Options[0]; got.Name != "Deprecated and corrected (1): shown. Hide 1 deprecated or corrected document." || !got.Current {
		t.Errorf("the old control is %+v", got)
	}
	_, noLinks := flowAt(t, credit(t), "links=")
	if len(noLinks.Graph.Lines) != 0 || len(noLinks.Legend.Lines) != 0 || noLinks.Controls[1].Options[0].Href != "/flow/?links=feeds#flow-controls" {
		t.Errorf("a view without families has %d lines and %+v", len(noLinks.Graph.Lines), noLinks.Controls[1].Options[0])
	}
}

func TestTheLegendExplainsTheShownFamiliesAndTheRoles(t *testing.T) {
	_, f := flowAt(t, refunds(t), "")
	if len(f.Legend.Lines) != 4 || f.Legend.Lines[0] != (LegendLine{Family: route.FeedLinks, Name: "Solid line", Meaning: "Feeds (cites, corrects, answers, reviews, closes out, seeds)."}) {
		t.Errorf("the legend lines are %+v", f.Legend.Lines)
	}
	if len(f.Legend.Boxes) != 5 || !f.Legend.Boxes[4].Old || len(f.Legend.Notes) != 3 {
		t.Errorf("the legend is %+v", f.Legend)
	}
}

func TestAClusterNeedsTwoBoxesOfItsPackage(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "focus=decisions/points-latency-kept-q3fa")
	if len(f.Graph.Clusters) != 0 {
		t.Errorf("a package with one box on the path has the cluster %+v", f.Graph.Clusters)
	}
	_, dimmed := flowAt(t, loyalty(t), "focus=work/points-api-r2xk&rest=dim")
	if fold := dimmed.Graph.Bands[2].Fold; fold != nil {
		t.Errorf("a work column whose groups keep one box off the path folds with %+v", fold)
	}
	_, path := flowAt(t, loyalty(t), "focus=work/points-api-r2xk")
	if fold := path.Graph.Bands[1].Fold; fold != nil {
		t.Errorf("a column of path documents only folds with %+v", fold)
	}
}

// TestEveryLineOfTheDrawingIsInTheList keeps the list a full text equivalent
// of the drawing: the drawn lines are the leads that the list does not mark
// as counted, and each box has its entry.
func TestEveryLineOfTheDrawingIsInTheList(t *testing.T) {
	for _, tc := range []struct {
		s     snapshot.Snapshot
		query string
	}{
		{loyalty(t), ""}, {loyalty(t), "focus=work/points-api-r2xk"}, {loyalty(t), "focus=work/points-api-r2xk&rest=dim"}, {loyalty(t), "fold=all"},
		{credit(t), "old=show"}, {refunds(t), ""}, {refunds(t), "old=show&inner=draw&links=applies&links=chain&links=feeds&links=order&links=revisions"},
		{large(t), ""}, {large(t), "fold=none"}, {large(t), "open=decisions:settled"}, {large(t), "focus=work/w05-wkwk&rest=dim"}, {oddities(), "old=show"},
	} {
		_, f := flowAt(t, tc.s, tc.query)
		drawn := map[string]bool{}
		for _, l := range f.Graph.Lines {
			drawn[l.From+" "+l.To+" "+l.Title] = true
		}
		listed := map[string]bool{}
		boxes := 0
		for _, c := range f.List {
			for _, e := range c.Entries {
				boxes++
				for _, l := range e.LeadsTo {
					if !l.Inside {
						to, _ := boxOf(f, l.To)
						listed[e.Box.Key+" "+l.To+" "+e.Box.Title+" leads to "+to.Title+": "+l.Words] = true
					}
				}
			}
		}
		if boxes != len(f.Graph.Boxes) || len(drawn) != len(listed) || len(drawn) != len(f.Graph.Lines) {
			t.Errorf("%s ?%s: %d boxes and %d entries, %d lines and %d leads", tc.s.Path, tc.query, len(f.Graph.Boxes), boxes, len(drawn), len(listed))
		}
		for k := range drawn {
			if !listed[k] {
				t.Errorf("%s ?%s: the line %q is not in the list", tc.s.Path, tc.query, k)
			}
		}
	}
}

func TestEveryBoxStaysInTheBandOfItsColumn(t *testing.T) {
	_, f := flowAt(t, large(t), "fold=none")
	band := map[string]FlowBand{}
	for i, b := range f.Graph.Bands {
		band[string(b.Column)] = b
		if b.Alternate != (i%2 == 1) || b.Title != columnTitles[b.Column] {
			t.Errorf("the band %+v", b)
		}
	}
	for _, b := range f.Graph.Boxes {
		column := strings.SplitN(b.Key, "/", 2)[0]
		column = strings.SplitN(column, ":", 2)[0]
		at, found := band[column]
		if !found || b.Layout.X < at.X || b.Layout.X+b.Layout.Width > at.X+at.Width {
			t.Errorf("the box %s at %d lies outside the band %+v", b.Key, b.Layout.X, at)
		}
	}
}
