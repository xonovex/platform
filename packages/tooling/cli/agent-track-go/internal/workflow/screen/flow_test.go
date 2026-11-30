package screen

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	bundleread "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/flowtest"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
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
	for _, b := range f.Graph.Sheets[0].Boxes {
		if b.Key == key {
			return b, true
		}
	}
	return FlowBox{}, false
}

func lineOf(f Flow, from, to string) (FlowLine, bool) {
	for _, l := range f.Graph.Sheets[0].Lines {
		if l.From == from && l.To == to {
			return l, true
		}
	}
	return FlowLine{}, false
}

func keys(f Flow) []string {
	var out []string
	for _, b := range f.Graph.Sheets[0].Boxes {
		out = append(out, b.Key)
	}
	return out
}

// frame is the place and the size of a box.
func frame(b graph.Box) [4]int { return [4]int{b.X, b.Y, b.Width, b.Height} }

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
	if page.Head.Title != "Flow" || page.Head.Eyebrow != nil || page.Frame.Title != "Flow: Loyalty points" {
		t.Errorf("the head is %+v, the frame title %q", page.Head, page.Frame.Title)
	}
	if got := page.Frame.Crumbs; len(got) != 1 || got[0] != link("Overview", "/") {
		t.Errorf("the crumbs are %+v", got)
	}
	if got := page.Head.Lead[0].Text; got != "8 current documents in 5 phases, with 4 links." {
		t.Errorf("the lead is %q", got)
	}
	if f.Reset != nil || f.Changes != "Phases, links, documents and folding" || f.Focus != nil || f.Notices != nil || f.Hidden != nil {
		t.Errorf("the default view has %+v", f)
	}
	if f.Size != "8 boxes, 3 lines" {
		t.Errorf("the size of the view is %q", f.Size)
	}
	if f.Graph.Caption != "Flow of the documents" || f.Graph.Head != flowHead || f.Graph.Sheets[0].Height == 0 || f.Graph.Sheets[0].Width == 0 || f.Graph.Sheets[0].FontSize != 12 || !f.Graph.Sheets[0].Fits || f.Graph.MarkRadius != flowMark {
		t.Errorf("the drawing is %+v", f.Graph)
	}
	if !page.Frame.Wide || !reflect.DeepEqual(page.Frame.Nav[1], NavEntry{Text: "Flow", URL: "/flow/", Count: "8", Current: true}) || page.Frame.Nav[0].Current {
		t.Errorf("the frame of the flow page is wide %v with the navigation %+v", page.Frame.Wide, page.Frame.Nav)
	}
}

func TestTheHeadOfAColumnHoldsItsTitleItsCountAndItsFoldButton(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "")
	plan, work := f.Graph.Sheets[0].Bands[1], f.Graph.Sheets[0].Bands[2]
	if plan.Anchor != "flow-column:plan" || plan.Title != "Plan" || plan.Count != 1 || len(plan.Lines) != 1 || plan.Lines[0] != (graph.Line{Text: "Plan", At: graph.Point{X: plan.X + flowTitleInset, Y: flowTitleLine}}) {
		t.Errorf("the head of the plan column is %+v", plan)
	}
	if plan.Fold != nil || frame(plan.Target) != frame(graph.Box{}) {
		t.Errorf("a column without groups folds with %+v at %+v", plan.Fold, plan.Target)
	}
	// The button is a square of the least target size in the top right corner
	// of the band, with its mark in the middle.
	if want := (graph.Box{X: work.X + work.Width - flowTarget - flowTargetInset, Y: flowTargetInset, Width: flowTarget, Height: flowTarget}); work.Fold == nil || work.Unfolds || frame(work.Target) != frame(want) || flowTarget < 24 || work.Target.Y+work.Target.Height > flowHead {
		t.Errorf("the fold button of the work column is %+v at %+v, want %+v", work.Fold, work.Target, want)
	}
	if work.FoldAt != (graph.Point{X: work.Target.X + flowTarget/2, Y: work.Target.Y + flowTarget/2}) {
		t.Errorf("the mark of the fold button is at %+v in %+v", work.FoldAt, work.Target)
	}
	_, folded := flowAt(t, loyalty(t), "fold=all")
	if got := folded.Graph.Sheets[0].Bands[2]; got.Fold == nil || !got.Unfolds {
		t.Errorf("the button of a column with a folded group is %+v, unfolds %v", got.Fold, got.Unfolds)
	}
}

func TestTheTitleOfAColumnWrapsBesideItsCount(t *testing.T) {
	for _, tc := range []struct {
		title, count string
		room         int
		want         []string
	}{
		{"Work", "17", 100, []string{"Work"}},
		{"Implementation notes", "17", 100, []string{"Implementation", "notes"}},
		// The count does not fit after the title: the last word goes down
		// with it.
		{"Follow-up seeds", "104", 100, []string{"Follow-up", "seeds"}},
		// A title of one word is not broken, so its count takes the second
		// line alone.
		{"Decisions", "39", 76, []string{"Decisions", ""}},
	} {
		if got := bandTitle(tc.title, tc.count, tc.room, 12); !slices.Equal(got, tc.want) {
			t.Errorf("%q with %s in %dpx wraps to %q, want %q", tc.title, tc.count, tc.room, got, tc.want)
		}
	}
}

func TestADrawingWiderThanItsFitSaysSo(t *testing.T) {
	_, f := flowAt(t, large(t), "fold=none&inner=draw")
	if f.Graph.Sheets[0].Fits || f.Graph.Sheets[0].Width <= flowWidths[0] {
		t.Errorf("the drawing of every box is %dpx wide and fits: %v", f.Graph.Sheets[0].Width, f.Graph.Sheets[0].Fits)
	}
	_, nine := flowAt(t, large(t), "")
	if !nine.Graph.Sheets[0].Fits || nine.Graph.Sheets[0].Width > flowWidths[0] || len(nine.Graph.Sheets[0].Bands) != 9 {
		t.Errorf("the drawing of %d phases is %dpx wide", len(nine.Graph.Sheets[0].Bands), nine.Graph.Sheets[0].Width)
	}
}

func TestTheDrawingHasOneSheetForEachWidthThatChangesItsLayout(t *testing.T) {
	_, small := flowAt(t, loyalty(t), "")
	if got := small.Graph.Sheets; len(got) != 1 || !slices.Equal(got[0].Widths, flowWidths) || !got[0].Fits {
		t.Fatalf("a drawing that every width holds at its full size has the sheets %+v", got)
	}
	_, f := flowAt(t, large(t), "fold=none")
	sheets := f.Graph.Sheets
	if len(sheets) != len(flowWidths) {
		t.Fatalf("the drawing of the large bundle has %d sheets", len(sheets))
	}
	for i, sheet := range sheets {
		width := flowWidths[i]
		if !slices.Equal(sheet.Widths, []int{width}) || !sheet.Fits || sheet.Width > width || sheet.FontSize != 12 {
			t.Errorf("the sheet for %dpx serves %v, is %dpx wide with text of %dpx and fits: %v", width, sheet.Widths, sheet.Width, sheet.FontSize, sheet.Fits)
		}
		if i > 0 && (sheet.Width <= sheets[i-1].Width || sheet.Boxes[0].Layout.Width <= sheets[i-1].Boxes[0].Layout.Width) {
			t.Errorf("the sheet for %dpx is %dpx wide with boxes of %dpx, after %dpx and %dpx", width, sheet.Width, sheet.Boxes[0].Layout.Width, sheets[i-1].Width, sheets[i-1].Boxes[0].Layout.Width)
		}
		if len(sheet.Boxes) != len(sheets[0].Boxes) || len(sheet.Lines) != len(sheets[0].Lines) || len(sheet.Bands) != len(sheets[0].Bands) {
			t.Errorf("the sheet for %dpx holds %d boxes, %d lines and %d bands", width, len(sheet.Boxes), len(sheet.Lines), len(sheet.Bands))
		}
	}
	// The links of the pages name the boxes of the first sheet. Every other
	// sheet has element IDs of its own and names the box that it copies.
	first, second := sheets[0], sheets[1]
	for i, b := range second.Boxes {
		if at := first.Boxes[i]; at.Anchor != route.FlowAnchor(b.Key) || at.Twin != "" || b.Anchor != route.FlowTwin(b.Key, flowWidths[1]) || b.Twin != at.Anchor {
			t.Fatalf("the box %s has the IDs %q and %q, with the twin %q", b.Key, at.Anchor, b.Anchor, b.Twin)
		}
	}
	if first.Bands[0].Anchor != "flow-column:research" || second.Bands[0].Anchor != route.FlowTwin("column:research", flowWidths[1]) {
		t.Errorf("the heads of the first column have the IDs %q and %q", first.Bands[0].Anchor, second.Bands[0].Anchor)
	}
	for _, sheet := range sheets {
		for _, l := range sheet.Lines {
			from, to := slices.IndexFunc(sheet.Boxes, func(b FlowBox) bool { return b.Key == l.From }), slices.IndexFunc(sheet.Boxes, func(b FlowBox) bool { return b.Key == l.To })
			if l.FromAt != sheet.Boxes[from].Anchor || l.ToAt != sheet.Boxes[to].Anchor {
				t.Fatalf("the line from %s to %s names the elements %q and %q", l.From, l.To, l.FromAt, l.ToAt)
			}
		}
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
	if got := build(t, s, "/plan").Head.Flow; got != link("Show in the flow", "/flow/?focus=plan#flow-plan") {
		t.Errorf("the plan shows the flow with %+v", got)
	}
	if got := build(t, s, "/deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt").Head.Flow.URL; got != "/flow/?focus=deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt#flow-deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt" {
		t.Errorf("a commit message shows the flow at %q", got)
	}
	item := build(t, s, "/work/refund-api-k3ne")
	if item.Head.Flow != link("Show in the flow", "/flow/?focus=work/refund-api-k3ne#flow-work/refund-api-k3ne") {
		t.Errorf("a work item shows the flow with %+v", item.Head.Flow)
	}
	if got := build(t, s, "/work/refund-bundle-p4kg").Head.Flow.URL; got != "/flow/?focus=work/refund-bundle-p4kg#flow-work/refund-bundle-p4kg" {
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
	if _, found := boxOf(f, "decisions/points-latency-kept-q3fa"); !found || f.Graph.Sheets[0].Bands[0].Column != snapshot.DecisionsColumn {
		t.Errorf("a focus in a hidden phase gives the bands %+v", f.Graph.Sheets[0].Bands)
	}
	hide := f.Controls[0].Options[0]
	if hide.Text != "Decisions" || hide.Name != "Decisions: shown. Hide Decisions and clear the focus." || hide.Href != "/flow/?phases=plan&phases=work#flow-controls" {
		t.Errorf("the control of the column of the focus is %+v", hide)
	}
	self, _ := boxOf(f, "decisions/points-latency-kept-q3fa")
	if self.FocusAt != "" || self.Stays || self.Focus != FocusSelf || self.Action != "/decisions/points-latency-kept-q3fa" || self.Label != "Focus" || self.Name != "Focus: Decision: The slow points API ships as it is. settled. Open the document." {
		t.Errorf("the focused box is %+v", self)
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
	if got := page.Frame.Crumbs; len(got) != 2 || got[1].URL != "/payments-api/" {
		t.Errorf("the crumbs are %+v", got)
	}
	if f := page.Body.(Flow); f.Reset != nil {
		t.Errorf("the default view of a member resets with %+v", f.Reset)
	}
	changed, _ := Build(s, route.Page{Kind: route.Flow, Bundle: "payments-api", View: route.FlowView{Old: true}})
	if f := changed.Body.(Flow); f.Reset == nil || *f.Reset != link("Reset the view", "/payments-api/flow/") {
		t.Errorf("the reset of a changed view is %+v", f.Reset)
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
	if len(eight.Graph.Sheets[0].Boxes) != 8 || strings.Contains(eight.Graph.Sheets[0].Bands[0].Fold.Name, "Unfold") {
		t.Errorf("eight decisions give the boxes %v and the fold %+v", keys(eight), eight.Graph.Sheets[0].Bands[0].Fold)
	}
	page, nine := flowAt(t, settled(9), "")
	group, found := boxOf(nine, "decisions:settled")
	if len(nine.Graph.Sheets[0].Boxes) != 1 || !found || group.Kind != GroupBox || group.Title != "Settled decisions" || group.Eyebrow != "Group of 9 decisions" || stateText(group.State) != "9 settled" || group.Tone != Positive {
		t.Errorf("nine decisions give %+v", nine.Graph.Sheets[0].Boxes)
	}
	if group.Href != "/flow/?open=decisions:settled#flow-decisions/d00-aaaa" || group.Action != group.Href || !group.Stays || group.Name != "Group of 9 decisions: Settled decisions. 9 settled. Unfold the group." {
		t.Errorf("the group leads to %q and is named %q", group.Href, group.Name)
	}
	if got := page.Head.Lead[0].Text; got != "9 current documents in 1 phase, with 0 links." {
		t.Errorf("the lead is %q", got)
	}
	rule := "Groups with more than 8 documents are folded."
	if !slices.Contains(nine.Legend.Help, rule) || slices.Contains(eight.Legend.Help, rule) {
		t.Errorf("the key of nine decisions says %q, the key of eight %q", nine.Legend.Help, eight.Legend.Help)
	}
	if fold := nine.Graph.Sheets[0].Bands[0].Fold; fold == nil || fold.Text != "Unfold" || fold.Name != "Unfold Decisions" || fold.Href != group.Href {
		t.Errorf("the fold of the column is %+v", fold)
	}
}

func TestTheDefaultViewOfTheLargeBundleFoldsItsLargeColumns(t *testing.T) {
	page, f := flowAt(t, large(t), "")
	want := []string{"research/whole-bundle-view-rkrk", "decisions:settled", "plan", "critiques/round-1-ckck", "critiques/round-2-ckck", "work:none", "implementation:none", "verdicts:none", "close-out", "seeds:1", "seeds:2", "seeds:3", "seeds:4"}
	if got := keys(f); !slices.Equal(got, want) {
		t.Errorf("the boxes are %v", got)
	}
	if len(f.Graph.Sheets[0].Lines) != 15 {
		t.Errorf("%d lines", len(f.Graph.Sheets[0].Lines))
	}
	if got := page.Head.Lead[0].Text; got != "95 current documents and 4 follow-up seeds in 9 phases, with 279 links." {
		t.Errorf("the lead is %q", got)
	}
	applies, _ := lineOf(f, "decisions:settled", "work:none")
	if applies.Count != flowtest.Applies || applies.Label != "84" || applies.Family != route.ApplyLinks || applies.Title != "Settled decisions leads to Work items without a package: 84 applies" {
		t.Errorf("the line of the applied decisions is %+v", applies)
	}
	decisions, _ := boxOf(f, "decisions:settled")
	work, _ := boxOf(f, "work:none")
	notes, _ := boxOf(f, "implementation:none")
	if !strings.Contains(decisions.Name, fmt.Sprintf(". %d links in this phase. Unfold the group.", flowtest.DecisionOrder)) || !strings.Contains(work.Name, fmt.Sprintf(". %d links in this phase. ", flowtest.ItemOrder)) || notes.Title != "Notes of 17 work items" || notes.Eyebrow != "Group of 17 documents" || notes.Label != "17 documents" {
		t.Errorf("the groups are %+v, %+v and %+v", decisions, work, notes)
	}
	if e, _ := entryOf(f, "decisions:settled"); e.Inner != fmt.Sprintf("%d links in this phase", flowtest.DecisionOrder) {
		t.Errorf("the list counts %q inside the decisions", e.Inner)
	}
	if notes.Href != "/flow/?open=work:none#flow-implementation/w01-wkwk/notes" {
		t.Errorf("the notes unfold with their work items at %q", notes.Href)
	}
	if folding := f.Controls[3]; !folding.Choice || folding.Note != "Unfold all draws 99 boxes, 204 lines." || folding.Options[1].Text != "Unfold all" || folding.Options[1].Name != "Unfold all: 99 boxes, 204 lines. Unfold every group." {
		t.Errorf("the folding row is %+v", folding)
	}
	if f.Size != "13 boxes, 15 lines" {
		t.Errorf("the size of the view is %q", f.Size)
	}
	if got := f.Hidden[0].Text; got != "21 deprecated and corrected documents are hidden." {
		t.Errorf("the hidden documents are %q", got)
	}
}

func TestTheWorkChainFoldsAndUnfoldsWithItsWorkItems(t *testing.T) {
	_, f := flowAt(t, large(t), "open=work:none")
	columns := map[string]int{}
	for _, b := range f.Graph.Sheets[0].Boxes {
		if b.Kind == DocumentBox {
			columns[strings.SplitN(b.Key, "/", 2)[0]]++
		}
	}
	if columns["work"] != flowtest.Items || columns["implementation"] != flowtest.Items || columns["verdicts"] != flowtest.Items {
		t.Errorf("the unfolded work group shows %v", columns)
	}
	if fold := f.Graph.Sheets[0].Bands[4].Fold; fold == nil || fold.Name != "Fold Work" || fold.Href != "/flow/#flow-work:none" {
		t.Errorf("the fold of the work column is %+v", fold)
	}
	_, alone := flowAt(t, large(t), "phases=implementation")
	if len(alone.Graph.Sheets[0].Boxes) != 1 {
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
	if got := all.Graph.Sheets[0].Bands[2].Fold; got == nil || got.Href != pack.Href {
		t.Errorf("the fold of the work column is %+v", got)
	}
	if all.Changes != "Every group folded" {
		t.Errorf("the changes of fold=all are %q", all.Changes)
	}
	_, closed := flowAt(t, s, "closed=work:work/points-rollout-h4nb")
	if _, found := boxOf(closed, "work:work/points-rollout-h4nb"); !found || len(closed.Graph.Sheets[0].Clusters) != 0 {
		t.Errorf("closed gives %v", keys(closed))
	}
	_, l := flowAt(t, large(t), "fold=none")
	if len(l.Graph.Sheets[0].Boxes) != 99 || len(l.Graph.Sheets[0].Lines) != 204 {
		t.Errorf("fold=none gives %d boxes and %d lines", len(l.Graph.Sheets[0].Boxes), len(l.Graph.Sheets[0].Lines))
	}
	if l.Changes != "Every group unfolded" {
		t.Errorf("the changes of fold=none are %q", l.Changes)
	}
	_, reclosed := flowAt(t, large(t), "fold=none&closed=decisions:settled")
	if _, found := boxOf(reclosed, "decisions:settled"); !found {
		t.Error("closed folds a group against fold=none")
	}
	_, opened := flowAt(t, large(t), "open=decisions:settled")
	if _, found := boxOf(opened, "decisions/d01-dkdk"); !found {
		t.Error("open unfolds a group against the rule")
	}
	if got := opened.Controls[3].Options[0]; got.Current || opened.Changes != "Folding changed" {
		t.Errorf("a view with an open group is not the default folding: %q", opened.Changes)
	}
}

func TestTheLoyaltyPointsFlowShowsTheAcceptedItemInItsPackage(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "")
	api, _ := boxOf(f, "work/points-api-r2xk")
	if stateText(api.State) != "to deliver, accepted" || api.Tone != Attention || api.Old || api.FocusAt != "/flow/?focus=work/points-api-r2xk#flow-work/points-api-r2xk" || api.Action != api.FocusAt || !api.Stays {
		t.Errorf("Points API is %+v", api)
	}
	if len(f.Graph.Sheets[0].Clusters) != 1 {
		t.Fatalf("clusters %+v", f.Graph.Sheets[0].Clusters)
	}
	c := f.Graph.Sheets[0].Clusters[0]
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
	if api.Inner != "1 link in this phase" || api.Box.Name != "Work item: Points API. to deliver, accepted. 1 link in this phase. Focus on the document." {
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
	if got := drawn.Controls[2].Options; len(got) != 1 || got[0].Text != "Links inside a phase" || got[0].Name != "Links inside a phase: drawn. Count them." || !got[0].Current || got[0].Href != "/flow/#flow-controls" {
		t.Errorf("a bundle without old documents has the show controls %+v", got)
	}
	_, focused := flowAt(t, s, "inner=count&focus=work/points-api-r2xk")
	if got := focused.Controls[2].Options[0]; got.Name != "Links inside a phase: counted. Draw them." || got.Current || got.Href != "/flow/?focus=work/points-api-r2xk#flow-controls" {
		t.Errorf("the inner control of a focus view is %+v", got)
	}
	_, named := flowAt(t, s, "old=show")
	if got := named.Controls[2].Options[0]; got.Text != "Deprecated and corrected documents (0)" || !got.Current || got.Href != "/flow/#flow-controls" {
		t.Errorf("a view that shows the old documents of a bundle without them has the control %+v", got)
	}
}

func TestTheFocusPathReachesItsStepsWithTheWorkChainFree(t *testing.T) {
	s := large(t)
	path := func(query string) []string {
		_, f := flowAt(t, s, query)
		var out []string
		for _, b := range f.Graph.Sheets[0].Boxes {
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
	if got := page.Head.Lead[0].Text; got != "5 documents on the path of Points API." {
		t.Errorf("the lead is %q", got)
	}
	f := hidden.Focus
	if f == nil || f.Box.Eyebrow != "Focus: Work item" || f.Counts != "1 upstream, 3 downstream, 3 hidden" || f.Page != link("Open the document", "/work/points-api-r2xk") {
		t.Fatalf("the focus panel is %+v", f)
	}
	if f.Clear != link("Clear the focus", "/flow/#flow-work/points-api-r2xk") || f.Options[0].Options[1].Href != "/flow/?focus=work/points-api-r2xk&around=up#flow-work/points-api-r2xk" || !f.Options[0].Options[0].Current {
		t.Errorf("the focus links are %+v and %+v", f.Clear, f.Options[0])
	}
	if got := f.Options[2]; !got.Choice || got.Label != "Rest" || got.Options[0].Text != "Hidden" || got.Options[1].Text != "Dimmed" || got.Options[1].Name != "" {
		t.Errorf("the choice of the rest is %+v", got)
	}
	if len(f.Options) != 3 || f.Options[0].Label != "Around" || f.Options[1].Options[2].Href != "/flow/?focus=work/points-api-r2xk&steps=all#flow-work/points-api-r2xk" || !f.Options[1].Options[0].Current || f.Options[2].Options[1].Href != "/flow/?focus=work/points-api-r2xk&rest=dim#flow-work/points-api-r2xk" || !f.Options[2].Options[0].Current {
		t.Errorf("the steps %+v and the rest %+v", f.Options[1], f.Options[2])
	}
	if got := hidden.Hidden; len(got) != 5 || got[0].Text != "3 documents off the path are hidden." || got[2].Text != "Show the rest dimmed." || got[4].Text != "Show 2 steps." {
		t.Errorf("the hidden sentence is %+v", got)
	}
	for _, l := range hidden.Graph.Sheets[0].Lines {
		if !l.OnPath || l.Rest {
			t.Errorf("the line %s to %s is off the path", l.From, l.To)
		}
	}
	self := LegendBox{Tone: Neutral, Focus: FocusSelf, Meaning: "The focused document."}
	rest := LegendBox{Tone: Neutral, Focus: FocusRest, Meaning: "Off the path of the focus."}
	chain := "The work chain of each work item on the path comes with it."
	if got := hidden.Legend; !slices.Contains(got.Boxes, self) || slices.Contains(got.Boxes, rest) || !slices.Contains(got.Help, "Thick border: The focused document.") || !slices.Contains(got.Help, "A thick line lies on the path of the focus.") || !slices.Contains(got.Help, chain) {
		t.Errorf("the key of a focus view is %+v", got)
	}
	if _, unchained := flowAt(t, s, "focus=work/points-api-r2xk&links=applies&links=feeds&links=order"); slices.Contains(unchained.Legend.Help, chain) {
		t.Errorf("the key of a focus view without the work chain says %q", unchained.Legend.Help)
	}
	sides := func(f Flow) [][]string {
		var out [][]string
		for _, side := range f.Focus.Sides {
			line := []string{side.Title}
			for _, b := range side.Boxes {
				line = append(line, b.Key)
			}
			out = append(out, line)
		}
		return out
	}
	if got, want := sides(hidden), [][]string{{"Leads to it", "decisions/points-latency-kept-q3fa"}, {"Follows from it", "work/points-email-t6jw", "implementation/points-api-r2xk/notes", "verdicts/points-api-r2xk"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the sides of the path are %v, want %v", got, want)
	}
	// A side without a document is left out.
	if _, down := flowAt(t, s, "focus=decisions/points-latency-kept-q3fa&around=down"); len(sides(down)) != 1 || sides(down)[0][0] != "Follows from it" {
		t.Errorf("the sides of the downstream path of a decision are %v", sides(down))
	}
	if email, _ := boxOf(hidden, "work/points-email-t6jw"); !reflect.DeepEqual(hidden.Focus.Sides[1].Boxes[0].State, email.State) || hidden.Focus.Sides[1].Boxes[0].FocusAt != email.FocusAt || email.FocusAt == "" {
		t.Errorf("a document of a side is %+v, and its box %+v", hidden.Focus.Sides[1].Boxes[0], email)
	}
	page, dimmed := flowAt(t, s, "focus=work/points-api-r2xk&rest=dim")
	if len(dimmed.Graph.Sheets[0].Boxes) != 8 || dimmed.Hidden != nil || dimmed.Focus.Counts != "1 upstream, 3 downstream, 3 dimmed" {
		t.Errorf("the dimmed view has %v and the counts %q", keys(dimmed), dimmed.Focus.Counts)
	}
	if page.Head.Lead[0].Text != "5 documents on the path of Points API." || !slices.Contains(dimmed.Legend.Boxes, rest) || !slices.Contains(dimmed.Legend.Help, "Dimmed box: Off the path of the focus.") {
		t.Errorf("the lead is %q and the key %+v", page.Head.Lead[0].Text, dimmed.Legend)
	}
	plan, _ := boxOf(dimmed, "plan")
	if plan.Focus != FocusRest {
		t.Errorf("the plan is %+v", plan)
	}
}

func TestTheCountsOfAFocusNameTheSidesOfItsPath(t *testing.T) {
	s := large(t)
	for query, absent := range map[string]string{
		"focus=work/w05-wkwk&around=up&steps=all": "downstream",
		"focus=work/w05-wkwk&around=down&steps=2": "upstream",
	} {
		page, f := flowAt(t, s, query)
		if got := page.Head.Lead[0].Text; !strings.HasSuffix(got, " on the path of Work item 05.") {
			t.Errorf("the lead of %q is %q", query, got)
		}
		if strings.Contains(f.Focus.Counts, absent) {
			t.Errorf("the counts of %q are %q", query, f.Focus.Counts)
		}
	}
	_, all := flowAt(t, s, "focus=work/w05-wkwk&steps=all")
	for _, v := range all.Hidden {
		if strings.HasPrefix(v.Text, "Show ") && strings.HasSuffix(v.Text, " steps.") {
			t.Errorf("a view of every step offers %q", v.Text)
		}
	}
	if got := all.Focus.Options[1].Options[2]; got.Text != "All steps" || !got.Current {
		t.Errorf("the choice of every step is %+v", got)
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
	if seed.Kind != SeedBox || seed.Eyebrow != "Follow-up seed" || seed.Href != "/close-out" || seed.FocusAt != "" || seed.Action != seed.Href || !strings.HasSuffix(seed.Name, ". follow-up. Open the close-out record.") {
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
	if missing.Kind != MissingBox || !missing.Old || missing.Href != "" || missing.Action != "" || missing.Tone != Attention || missing.Eyebrow != "Not in the bundle" || missing.Label != "Not in the bundle" || !strings.HasSuffix(missing.Name, ". not in the bundle.") {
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
	for _, b := range f.Graph.Sheets[0].Boxes {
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
	if phases.Label != "Phases" || len(phases.Options) != 10 || phases.Choice || phases.Options[7] != (Control{Text: "Deliveries", Name: "Deliveries: shown. Hide Deliveries.", Href: "/flow/?phases=close-out&phases=critiques&phases=decisions&phases=implementation&phases=plan&phases=research&phases=seeds&phases=verdicts&phases=work#flow-controls", Current: true}) {
		t.Errorf("the phases are %+v", phases)
	}
	if links.Options[4] != (Control{Text: "Revisions", Name: "Revisions: hidden. Show Revisions.", Href: "/flow/?links=applies&links=chain&links=feeds&links=order&links=revisions#flow-controls", Family: route.RevisionLinks}) || !links.Options[0].Current {
		t.Errorf("the links are %+v", links)
	}
	if show.Options[0] != (Control{Text: "Deprecated and corrected documents (3)", Name: "Deprecated and corrected documents (3): hidden. Show 3 deprecated and corrected documents.", Href: "/flow/?old=show#flow-controls"}) {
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
	if len(empty.Graph.Sheets) != 0 || len(empty.List) != 0 || empty.Controls[0].Options[0].Href != "/flow/?phases=research#flow-controls" {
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
	if got := old.Controls[2].Options[0]; got.Name != "Deprecated and corrected documents (1): shown. Hide 1 deprecated or corrected document." || !got.Current {
		t.Errorf("the old control is %+v", got)
	}
	_, noLinks := flowAt(t, credit(t), "links=")
	if len(noLinks.Graph.Sheets[0].Lines) != 0 || len(noLinks.Legend.Lines) != 0 || noLinks.Controls[1].Options[0].Href != "/flow/?links=feeds#flow-controls" {
		t.Errorf("a view without families has %d lines and %+v", len(noLinks.Graph.Sheets[0].Lines), noLinks.Controls[1].Options[0])
	}
}

func TestTheSummaryOfTheControlsNamesWhatDiffersFromTheDefaultView(t *testing.T) {
	s := refunds(t)
	for query, want := range map[string]string{
		"": "Phases, links, documents and folding",
		"phases=close-out&phases=critiques&phases=decisions&phases=implementation&phases=plan&phases=research&phases=seeds&phases=verdicts&phases=work": "1 phase hidden",
		"phases=plan&phases=work": "8 phases hidden",
		"links=applies&links=chain&links=feeds&links=order&links=revisions": "Revisions shown",
		"links=feeds":                            "Applies hidden, Work chain hidden, Order and replacement hidden",
		"old=show":                               "Deprecated and corrected documents shown",
		"inner=draw":                             "Links inside a phase drawn",
		"inner=count&focus=work/refund-api-k3ne": "Links inside a phase counted",
		"fold=all":                               "Every group folded",
		"fold=none":                              "Every group unfolded",
		"closed=work:work/refund-bundle-p4kg":    "Folding changed",
		"phases=plan&phases=work&old=show&fold=all": "8 phases hidden, deprecated and corrected documents shown, every group folded",
	} {
		_, f := flowAt(t, s, query)
		if f.Changes != want {
			t.Errorf("the changes of %q are %q, want %q", query, f.Changes, want)
		}
		if (f.Reset == nil) != (query == "") {
			t.Errorf("the view %q resets with %+v", query, f.Reset)
		}
	}
	_, focus := flowAt(t, s, "focus=work/refund-api-k3ne")
	if focus.Changes != "Phases, links, documents and folding" || focus.Reset != nil {
		t.Errorf("a focus is no change of the controls: %q, %+v", focus.Changes, focus.Reset)
	}
	// A phase that the default view leaves out, because it holds no document,
	// counts as added.
	_, added := flowAt(t, loyalty(t), "phases=decisions&phases=implementation&phases=plan&phases=research&phases=verdicts&phases=work")
	if added.Changes != "1 phase added" || *added.Reset != link("Reset the view", "/flow/") {
		t.Errorf("the changes of a view with an added phase are %q, %+v", added.Changes, added.Reset)
	}
}

func TestTheKeyShowsTheLineStylesAndTheRolesThatTheViewHolds(t *testing.T) {
	_, f := flowAt(t, refunds(t), "")
	order := LegendLine{Family: route.OrderLinks, Name: "Order and replacement"}
	if got := f.Legend.Lines; len(got) != 3 || got[0] != (LegendLine{Family: route.FeedLinks, Name: "Feeds"}) || slices.Contains(got, order) {
		t.Errorf("the lines of the key are %+v", got)
	}
	// The links of the order lie inside a phase, so the drawing has their
	// line style only when it draws them.
	if _, drawn := flowAt(t, refunds(t), "inner=draw"); !slices.Contains(drawn.Legend.Lines, order) || !slices.Contains(drawn.Legend.Help, "Dotted line: Order and replacement (depends on, supersedes).") {
		t.Errorf("the key of a view that draws the order is %+v", drawn.Legend)
	}
	if got := f.Legend.Help[0]; got != "Solid line: Feeds (cites, corrects, answers, reviews, closes out, seeds)." {
		t.Errorf("the key reads its first line style as %q", got)
	}
	want := []LegendBox{
		{Tone: Attention, Meaning: "An action is due."},
		{Tone: Risk, Meaning: "Failing."},
		{Tone: Positive, Meaning: "Done, or in force."},
		{Tone: Neutral, Meaning: "Waiting, or nothing to do."},
	}
	if !slices.Equal(f.Legend.Boxes, want) {
		t.Errorf("the roles of the key are %+v", f.Legend.Boxes)
	}
	for _, sentence := range []string{
		"Red box with a dashed border: Failing.",
		"Select a document to focus on it: the drawing then shows the path of that document.",
		"A box names its kind only when the title of its phase does not give it.",
		"A number on a line: the line stands for that many links.",
		"An arrowhead marks the downstream document, also on a line that leads back to an earlier phase.",
	} {
		if !slices.Contains(f.Legend.Help, sentence) {
			t.Errorf("the key does not say %q: %q", sentence, f.Legend.Help)
		}
	}
	for _, absent := range []string{"A thick line lies on the path of the focus.", "A dotted frame holds the work items of one package.", "Grey box: Deprecated, corrected, or not in the bundle."} {
		if slices.Contains(f.Legend.Help, absent) {
			t.Errorf("the key of a view without it says %q", absent)
		}
	}
	_, old := flowAt(t, refunds(t), "old=show")
	if grey := (LegendBox{Tone: Neutral, Old: true, Meaning: "Deprecated, corrected, or not in the bundle."}); !slices.Contains(old.Legend.Boxes, grey) || !slices.Contains(old.Legend.Help, "Grey box: Deprecated, corrected, or not in the bundle.") {
		t.Errorf("the key of a view with old documents is %+v", old.Legend)
	}
	_, pack := flowAt(t, loyalty(t), "")
	if !slices.Contains(pack.Legend.Help, "A dotted frame holds the work items of one package.") || slices.ContainsFunc(pack.Legend.Boxes, func(b LegendBox) bool { return b.Tone == Risk }) {
		t.Errorf("the key of a view with a package and no failing document is %+v", pack.Legend)
	}
	_, folded := flowAt(t, loyalty(t), "fold=all")
	group := "A box with a second edge and a plus mark is a folded group: select it to unfold it. Its bar shows the share of each state, and it has the tone of its most urgent document."
	if !slices.Contains(folded.Legend.Help, group) || slices.Contains(pack.Legend.Help, group) {
		t.Errorf("the key of a view with a group says %q, the key without one %q", folded.Legend.Help, pack.Legend.Help)
	}
}

func TestABoxShowsItsKindOnlyWhenItsColumnDoesNotGiveIt(t *testing.T) {
	_, f := flowAt(t, refunds(t), "")
	for key, want := range map[string]struct{ eyebrow, label string }{
		"research/refund-sources-4hki":            {"Research", ""},
		"plan":                                    {"Plan", ""},
		"work/refund-api-k3ne":                    {"Work item", ""},
		"implementation/refund-api-k3ne/notes":    {"Implementation notes", ""},
		"verdicts/refund-email-c5rt":              {"Verdict", ""},
		"close-out":                               {"Close-out record", ""},
		"seeds:1":                                 {"Follow-up seed", ""},
		"deliveries/refund-api-k3ne/pull-request": {"Pull request description", "Pull request description"},
	} {
		b, found := boxOf(f, key)
		if !found || b.Eyebrow != want.eyebrow || b.Label != want.label {
			t.Errorf("%s has the eyebrow %q and shows %q, want %+v", key, b.Eyebrow, b.Label, want)
		}
		if len(b.Layout.Eyebrow) != 0 != (want.label != "") {
			t.Errorf("%s draws the eyebrow %+v", key, b.Layout.Eyebrow)
		}
	}
	_, pack := flowAt(t, loyalty(t), "")
	if b, _ := boxOf(pack, "work/points-rollout-h4nb"); b.Eyebrow != "Work package" || b.Label != "Work package" {
		t.Errorf("the file of a package in the work column is %+v", b)
	}
}

func TestAGroupBoxHasASecondEdgeAnUnfoldMarkAndTheBarOfItsStates(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "fold=all")
	work, _ := boxOf(f, "work:work/points-rollout-h4nb")
	l := work.Layout
	if work.Label != "Work package" || work.Action != work.Href || l.BarWidth == 0 {
		t.Fatalf("the group of the package is %+v", work)
	}
	if frame(work.Stack) != frame(graph.Box{X: l.X + flowStack, Y: l.Y - flowStack, Width: l.Width - 2*flowStack, Height: l.Height}) || work.Mark != (graph.Point{X: l.X + l.Width - flowStack - flowMark, Y: l.Y - flowStack/2}) {
		t.Errorf("the second edge is %+v and the mark at %+v of the box %+v", work.Stack, work.Mark, l)
	}
	if len(work.Shares) != len(work.State) || len(work.Shares) < 2 {
		t.Fatalf("the bar has %+v for the words %+v", work.Shares, work.State)
	}
	documents, end := 0, l.Bar.X-flowShareGap
	for i, s := range work.Shares {
		documents += s.Count
		if s.Tone != work.State[i].Tone || !strings.HasPrefix(work.State[i].Text, itoa(s.Count)+" ") || s.X != end+flowShareGap || s.Y != l.Bar.Y || s.Height != graph.BarHeight || s.Width < flowShareMin {
			t.Errorf("the share %d is %+v for %+v, after %d", i, s, work.State[i], end)
		}
		end = s.X + s.Width
	}
	if documents != 2 || end != l.Bar.X+l.BarWidth {
		t.Errorf("the bar counts %d documents and ends at %d of %d", documents, end, l.Bar.X+l.BarWidth)
	}
	if plan, _ := boxOf(f, "plan"); plan.Shares != nil || frame(plan.Stack) != frame(graph.Box{}) || plan.Layout.BarWidth != 0 {
		t.Errorf("a document box has the shares %+v", plan.Shares)
	}
}

func TestTheSharesOfABarFillItsWidth(t *testing.T) {
	at := graph.Point{X: 8, Y: 40}
	for _, tc := range []struct {
		counts []int
		width  int
		want   []int
	}{
		{[]int{9}, 160, []int{160}},
		{[]int{1, 1}, 160, []int{79, 79}},
		// The division leaves 1px over, which the largest share takes.
		{[]int{1, 2}, 160, []int{52, 106}},
		// One document of a hundred keeps the least width, which the largest
		// share gives up.
		{[]int{1, 99, 1}, 160, []int{flowShareMin, 150, flowShareMin}},
	} {
		in := make([]FlowShare, len(tc.counts))
		for i, n := range tc.counts {
			in[i] = FlowShare{Tone: Neutral, Count: n}
		}
		got := spread(in, at, tc.width)
		x := at.X
		for i, s := range got {
			if s.Width != tc.want[i] || s.X != x || s.Y != at.Y || s.Height != graph.BarHeight || s.Count != tc.counts[i] {
				t.Errorf("the share %d of %v in %dpx is %+v, want %dpx at %d", i, tc.counts, tc.width, s, tc.want[i], x)
			}
			x += s.Width + flowShareGap
		}
		if x-flowShareGap != at.X+tc.width {
			t.Errorf("the shares of %v end at %d of %d", tc.counts, x-flowShareGap, at.X+tc.width)
		}
		if in[0].Width != 0 {
			t.Errorf("spread changed its input %+v", in)
		}
	}
}

func TestABoxOfTheDrawingLeadsToItsFocusViewItsPageOrItsUnfoldedGroup(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "fold=all")
	plan, _ := boxOf(f, "plan")
	if plan.Action != plan.FocusAt || plan.Action != "/flow/?fold=all&focus=plan#flow-plan" || plan.Href != "/plan" || plan.Name != "Plan: Loyalty points. verified. Focus on the document." {
		t.Errorf("a document box is %+v", plan)
	}
	group, _ := boxOf(f, "work:work/points-rollout-h4nb")
	if group.Action != group.Href || group.FocusAt != "" || !strings.HasPrefix(group.Name, "Work package: Points rollout. ") || !strings.HasSuffix(group.Name, ". Unfold the group.") {
		t.Errorf("a group box is %+v", group)
	}
}

func TestAClusterNeedsTwoBoxesOfItsPackage(t *testing.T) {
	_, f := flowAt(t, loyalty(t), "focus=decisions/points-latency-kept-q3fa")
	if len(f.Graph.Sheets[0].Clusters) != 0 {
		t.Errorf("a package with one box on the path has the cluster %+v", f.Graph.Sheets[0].Clusters)
	}
	_, dimmed := flowAt(t, loyalty(t), "focus=work/points-api-r2xk&rest=dim")
	if fold := dimmed.Graph.Sheets[0].Bands[2].Fold; fold != nil {
		t.Errorf("a work column whose groups keep one box off the path folds with %+v", fold)
	}
	_, path := flowAt(t, loyalty(t), "focus=work/points-api-r2xk")
	if fold := path.Graph.Sheets[0].Bands[1].Fold; fold != nil {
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
		for _, l := range f.Graph.Sheets[0].Lines {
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
		if boxes != len(f.Graph.Sheets[0].Boxes) || len(drawn) != len(listed) || len(drawn) != len(f.Graph.Sheets[0].Lines) {
			t.Errorf("%s ?%s: %d boxes and %d entries, %d lines and %d leads", tc.s.Path, tc.query, len(f.Graph.Sheets[0].Boxes), boxes, len(drawn), len(listed))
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
	for i, b := range f.Graph.Sheets[0].Bands {
		band[string(b.Column)] = b
		if b.Alternate != (i%2 == 1) || b.Title != columnTitles[b.Column] {
			t.Errorf("the band %+v", b)
		}
	}
	for _, b := range f.Graph.Sheets[0].Boxes {
		column := strings.SplitN(b.Key, "/", 2)[0]
		column = strings.SplitN(column, ":", 2)[0]
		at, found := band[column]
		if !found || b.Layout.X < at.X || b.Layout.X+b.Layout.Width > at.X+at.Width {
			t.Errorf("the box %s at %d lies outside the band %+v", b.Key, b.Layout.X, at)
		}
	}
}
