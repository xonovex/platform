package screen

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// values collects every Value that a page shows, at any depth of its model,
// except the legend, which shows every word with its meaning.
func values(v reflect.Value, out *[]Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			values(v.Elem(), out)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			values(v.Index(i), out)
		}
	case reflect.Struct:
		switch x := v.Interface().(type) {
		case Value:
			*out = append(*out, x)
			return
		case Legend:
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				values(v.Field(i), out)
			}
		}
	}
}

// TestAnAcceptedFailureNeverShowsAsAFailure walks every page of
// loyalty-points, whose one failed criterion a decision accepts, and checks
// each place of the accepted state.
func TestAnAcceptedFailureNeverShowsAsAFailure(t *testing.T) {
	s := loyalty(t)
	for _, p := range documentPaths(s) {
		var all []Value
		values(reflect.ValueOf(build(t, s, p)), &all)
		for _, v := range all {
			if v.Tone == Risk {
				t.Errorf("%s shows %q as a risk", p, v.Text)
			}
		}
	}
	by := link("The slow points API ships as it is", "/decisions/points-latency-kept-q3fa")
	acceptance := Fact{Label: "Acceptance", Values: []Value{text("The verdict gives fail. "), by, text(" accepts this result, so the item does not count as failing.")}}
	itemPage := build(t, s, "/work/points-api-r2xk")
	item := itemPage.Body.(WorkItem)
	if got := item.Criteria.Rows[1]; got.Result != word("accepted", Positive) || !got.Open || !reflect.DeepEqual(got.Facts[0], acceptance) || got.Facts[1].Label != "Verification" || got.ID != "criterion-c2" {
		t.Errorf("the criterion of the work item is %+v", got)
	}
	if got := item.Criteria; !got.Folded || got.Count != "1 of 2 criteria pass, 1 accepted" || !reflect.DeepEqual(got.Pips, []Value{word("pass", Positive), word("accepted", Positive)}) || got.Rows[0].Open {
		t.Errorf("the criteria of the work item are %+v", got)
	}
	if itemPage.Head.State != word("to deliver", Attention) || item.Status.Track[1].Word != word("accepted", Positive) || item.Status.Track[1].Mark != MarkAccepted || len(item.Notices) != 0 {
		t.Errorf("the status of the work item is %+v with %+v", itemPage.Head.State, item.Notices)
	}
	verdictPage := build(t, s, "/verdicts/points-api-r2xk")
	verdict := verdictPage.Body.(Verdict)
	if got := verdict.Results.Rows[1]; got.Result != word("accepted", Positive) || !reflect.DeepEqual(got.Facts[0], acceptance) || !reflect.DeepEqual(got.Text, item.Criteria.Rows[1].Text) || verdictPage.Head.State != word("accepted", Positive) {
		t.Errorf("the verdict shows %+v and %+v", verdictPage.Head.State, got)
	}
	if got := verdict.Status; verdict.Results.Folded || !reflect.DeepEqual(got.Pips, item.Criteria.Pips) || got.Facts[0].Values[0] != link("Points API", "/work/points-api-r2xk") || got.Facts[1].Label != "Source" {
		t.Errorf("the panel of the verdict is %+v", got)
	}
	if got := verdict.Status.Next; got[0].Text != "1 of 2 criteria pass." || got[2].Text != "c2 fails, and " || got[3] != by {
		t.Errorf("the findings of the verdict are %v", got)
	}
	decision := build(t, s, "/decisions/points-latency-kept-q3fa").Body.(Decision)
	if got := decision.Accepts.List.Groups[0].Rows[0].Cells[3].Values[0]; got != word("in force", Positive) {
		t.Errorf("the acceptance is %+v", got)
	}
	validation := build(t, s, "/verdicts/").Body.(ValidationSection)
	for _, r := range validation.Rows {
		if r.Item.Text == "Points API" && (r.Proof != word("accepted", Positive) || r.Count != "1 of 2" || r.Unit != "criteria pass" || len(r.Note) != 2 || r.Note[0] != by) {
			t.Errorf("the validation row is %+v", r)
		}
	}
	overview := build(t, s, "/")
	o := overview.Body.(Overview)
	if got := o.Phases.Steps[5]; got.Name.Text != "Validation" || got.Figure != "1 of 3" || got.Unit != "work items" {
		t.Errorf("the validation step is %+v", got)
	}
	if got := o.Counts[2]; got != (PhaseCount{Phase: "Validation", Fact: "1 of 3 work items passed, proven or accepted"}) {
		t.Errorf("the validation phase counts %+v", got)
	}
	if got := overview.Frame.Phases[4]; got.Text != "Work" || got.Note != (Value{}) {
		t.Errorf("the work phase notes %+v", got)
	}
}

func TestAWithdrawnAcceptanceShowsTheFailureAndWhyTheAcceptanceDoesNotHold(t *testing.T) {
	s := credit(t)
	item := build(t, s, "/work/credit-api-c5rt").Body.(WorkItem)
	blocked := item.Criteria.Rows[2]
	if blocked.Result != word("blocked", Risk) || !blocked.Open || blocked.Facts[0].Label != "Acceptance" || blocked.Facts[0].Values[0].Text != "The acceptance by " || !strings.HasPrefix(blocked.Facts[0].Values[2].Text, " does not hold: ") {
		t.Errorf("the blocked criterion is %+v", blocked)
	}
	deprecated := build(t, s, "/decisions/credit-latency-first-m2qd").Body.(Decision)
	if got := deprecated.Notices[0]; got.Tone != Attention || !strings.HasSuffix(got.Text[len(got.Text)-1].Text, "Its acceptance of c3 is withdrawn.") {
		t.Errorf("the notice of the deprecated decision is %+v", got)
	}
	if got := deprecated.Accepts.List.Groups[0].Rows[0].Cells[3].Values[0]; got != word("withdrawn: the decision is deprecated", Neutral) {
		t.Errorf("the withdrawn acceptance is %+v", got)
	}
}

func TestADecisionStatesItsDecisionBeforeWhatItAcceptsAndShowsTheRestOfItsBodyAfter(t *testing.T) {
	page := build(t, refunds(t), "/decisions/hostile-hst2")
	d := page.Body.(Decision)
	if d.Text.Heading != "Decision" || d.Text.ID != "section-decision" || d.Text.Part != markdown.Opening || d.Body.ID != bodyID || d.Body.Part != markdown.Rest {
		t.Errorf("the decision text is %s %s %v, the rest %s %v", d.Text.Heading, d.Text.ID, d.Text.Part, d.Body.ID, d.Body.Part)
	}
	if !reflect.DeepEqual(d.Body.Outline, []markdown.Heading{{Level: 1, Text: "Reason", ID: "section-reason"}}) {
		t.Errorf("the outline of the rest is %+v", d.Body.Outline)
	}
	if got := page.Frame.Outline[0]; !reflect.DeepEqual(got, part("Decision", "section-decision")) {
		t.Errorf("the outline opens with %+v", got)
	}
	// The reason follows the decision, before the lists of what the decision
	// applies to, accepts and answers.
	window := build(t, refunds(t), "/decisions/refund-window-7k2f")
	if want := []NavEntry{part("Decision", "section-decision"), part("Reason", "section-reason"), part("Applies to", "applies"), part("Answers", "answers"), part("About this document", recordID)}; !reflect.DeepEqual(window.Frame.Outline, want) {
		t.Errorf("the outline of a decision is %+v", window.Frame.Outline)
	}
	if got := window.Body.(Decision).Body; got.Heading != "" || got.Part != markdown.Rest {
		t.Errorf("the rest of a decision stands under %q as %v", got.Heading, got.Part)
	}
	short := build(t, refunds(t), "/decisions/old-window-awz4").Body.(Decision)
	if short.Text.Heading != "Decision" || short.Body.Markdown != "" {
		t.Errorf("a decision whose body is its decision shows the rest %q", short.Body.Markdown)
	}
}

func TestEachAcceptanceSaysWhyItHoldsOrHasNoEffect(t *testing.T) {
	const id = "decisions/kept"
	for _, c := range []struct {
		standing progress.Standing
		current  bool
		c        progress.Criterion
		want     Value
	}{
		{progress.NotVerified, true, progress.Criterion{}, word("no effect: no person verified the decision", Neutral)},
		{progress.InForce, false, progress.Criterion{}, word("no effect: the work item is deprecated", Neutral)},
		{progress.InForce, true, progress.Criterion{AcceptedBy: id, Outcome: workflow.Fail}, word("in force", Positive)},
		{progress.InForce, true, progress.Criterion{AcceptedBy: "decisions/other", Outcome: workflow.Fail}, word("no effect: another decision accepts it", Neutral)},
		{progress.InForce, true, progress.Criterion{}, word("no verdict yet", Neutral)},
		{progress.InForce, true, progress.Criterion{Outcome: workflow.Pass}, word("no effect: the criterion passes", Neutral)},
	} {
		if got := acceptance(id, c.standing, c.current, c.c); got != c.want {
			t.Errorf("%s %v %+v: %+v, want %+v", c.standing, c.current, c.c, got, c.want)
		}
	}
	for st, want := range map[progress.Standing]string{progress.Deprecated: "the decision is deprecated", progress.NotSettled: "the decision is not settled", progress.NotVerified: "no person verified the decision"} {
		if got := standingReason(st); got != want {
			t.Errorf("%s: %q", st, got)
		}
	}
}

// states are a tree check of the API item in each state that the item page
// tells apart, with the word it shows.
var states = []struct {
	name, word string
	check      *treecheck.Result
}{
	{"matches", "matches", &treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"}, Path: "/work/refund-api", At: checked}},
	{"differs", "differs", &treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2"}, Path: "/work/refund-api", At: checked}},
	{"delivered", "delivered in a commit", &treecheck.Result{State: treecheck.Delivered, Current: progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: "c3c3c3c3"}, Revision: "e5e5e5e5e5e5", At: checked}},
	{"not-provable", "not provable", &treecheck.Result{State: treecheck.NotProvable, Reason: "no revision on the main line has the change hash", At: checked}},
	{"not-checkable", "not checkable", &treecheck.Result{State: treecheck.NotCheckable, Current: progress.Current{Method: workflow.HashNone}, At: checked}},
	{"elsewhere", "worktree elsewhere", &treecheck.Result{State: treecheck.Elsewhere, Path: "/work/moved", Reason: "the branch is checked out at another path", At: checked}},
	{"not-checked", "not checked", &treecheck.Result{State: treecheck.NotChecked, Reason: "no adapter serves the method git", At: checked}},
	{"never-checked", "not checked", nil},
}

func TestEachItemPageShowsItsTreeCheckWithTheTimeAndOffersANewCheck(t *testing.T) {
	for _, state := range states {
		read := readOf(t, "plans/order-refunds", "", files(t))
		read.Checks = checks()
		delete(read.Checks, "work/refund-api-k3ne")
		if state.check != nil {
			read.Checks["work/refund-api-k3ne"] = *state.check
		}
		c := build(t, snapshot.OfBundle(snapshot.Snapshot{}, read, now), "/work/refund-api-k3ne").Body.(WorkItem).Status.Check
		if c.State.Text != state.word || c.Action != "/_/check?bundle=&item=work%2Frefund-api-k3ne&return=%2Fwork%2Frefund-api-k3ne" {
			t.Errorf("%s: the check is %+v", state.name, c)
		}
		if (state.check == nil) != (c.At == text("never")) || state.check != nil && !c.At.At.Equal(checked) {
			t.Errorf("%s: checked %+v", state.name, c.At)
		}
	}
}

func TestTheOutlineOfAWorkItemFollowsThePageWithItsTextBeforeWhatStandsBesideIt(t *testing.T) {
	for path, want := range map[string][]string{
		"/work/refund-ledger-q7wd": {"Status", "Acceptance criteria", "Description", "Objective", "Dependencies", "About this document"},
		"/work/refund-api-k3ne":    {"Status", "Acceptance criteria", "Description", "Objective", "Decisions applied", "Delivery", "About this document"},
		"/work/refund-email-c5rt":  {"Status", "Acceptance criteria", "Description", "Objective", "About this document"},
	} {
		if got := entryTexts(build(t, refunds(t), path).Frame.Outline); !reflect.DeepEqual(got, want) {
			t.Errorf("the outline of %s is %v, want %v", path, got, want)
		}
	}
}

func TestAWorkItemShowsTheDecisionsItAppliesAsItsOwnPartAndItsLastChangeInItsHead(t *testing.T) {
	s := refunds(t)
	page := build(t, s, "/work/refund-api-k3ne")
	item := page.Body.(WorkItem)
	if want := []Value{link("Refund within one day", "/decisions/refund-window-7k2f")}; !reflect.DeepEqual(item.Applied, want) {
		t.Errorf("the item applies %+v", item.Applied)
	}
	for _, f := range item.Facts {
		if f.Label == "Decisions applied" {
			t.Errorf("the facts of the file repeat the decisions: %+v", f)
		}
	}
	if got := page.Head.Meta[len(page.Head.Meta)-1]; got.Text != "changed" || got.At.IsZero() || got.Age == "" {
		t.Errorf("the head of the item ends with %+v", got)
	}
	if got := appliedPart(nil); got != nil {
		t.Errorf("an item that applies no decision has the part %+v", got)
	}
	bundlePage := build(t, s, "/work/refund-bundle-p4kg")
	if got := bundlePage.Body.(PackageFile).Applied; len(got) != 0 && got[0].URL == "" {
		t.Errorf("the package applies %+v", got)
	}
	// A log entry lists the documents of its run, so it does not say that
	// no document links to it.
	entry := build(t, s, "/log/2026-11-15-validating-work-item-66cz").Body.(LogEntry)
	if entry.Touched.List.Len() == 0 || entry.Unlinked != "" {
		t.Errorf("the log entry lists %d documents and says %q", entry.Touched.List.Len(), entry.Unlinked)
	}
}

func TestADocumentThatIsNotCurrentSaysSo(t *testing.T) {
	s, b := refundsBundle(t)
	gone := workflow.WorkItem{Meta: workflow.Meta{ID: "work/gone-zzz2"}, SkillsToConsult: []string{"implementing-work-item"}}
	itemPage := s.workItem(b, document{meta: gone.Meta, typed: gone}, gone)
	item := itemPage.body.(WorkItem)
	if item.Unlinked != "No document links to or from this document." {
		t.Errorf("a document without a link says %q", item.Unlinked)
	}
	if itemPage.head.State != word("deprecated", Neutral) || item.Status.Check != nil || item.Facts[2].Label != "Skills to consult" {
		t.Errorf("the work item that is not current is %+v, %+v with %+v", itemPage.head, item.Status, item.Facts)
	}
	old := workflow.Verdict{Meta: workflow.Meta{ID: "verdicts/refund-api-old"}, Work: "work/refund-api-k3ne"}
	oldPage := s.verdict(b, document{meta: old.Meta, typed: old}, old)
	if got := oldPage.body.(Verdict).Status; oldPage.head.State != word("not the latest verdict", Neutral) || got.Next[1] != link("Verdict of Refund API", "/verdicts/refund-api-k3ne") && got.Next[1].URL != "/verdicts/refund-api-k3ne" {
		t.Errorf("an older verdict is %+v, %+v", oldPage.head, got)
	}
	orphan := workflow.Verdict{Meta: workflow.Meta{ID: "verdicts/gone-zzz2"}, Work: "work/gone-zzz2"}
	if got := s.verdict(b, document{meta: orphan.Meta, typed: orphan}, orphan).body.(Verdict).Status.Next; !reflect.DeepEqual(got, []Value{text("The work item is deprecated.")}) {
		t.Errorf("a verdict of a missing item says %+v", got)
	}
	if got := packageOf(b, "work/gone-zzz2"); got.File != nil || got.Items != nil {
		t.Errorf("the package of a missing file is %+v", got)
	}
}

func TestTheFactsOfDocumentsTheFixturesDoNotHold(t *testing.T) {
	s, b := refundsBundle(t)
	notes := workflow.ImplementationNotes{Meta: workflow.Meta{ID: "implementation/refund-api-k3ne/notes"}, Work: "work/refund-api-k3ne", DecisionNotes: []workflow.DecisionNote{{Decision: "decisions/refund-window-7k2f", Location: "src/refund.ts", Note: "The window."}}}
	d := document{meta: notes.Meta, typed: notes}
	if got := b.trace(b.documents["close-out"]); len(got.Upstream) != 2 || !reflect.DeepEqual(got.Upstream[0].Meta, []Value{text("closes out s1, s2"), text("Plan")}) || !reflect.DeepEqual(got.Downstream, []Entry{{Main: []Value{text("Report the refunds")}, Meta: []Value{text("seeds"), text("Follow-up seed")}}}) {
		t.Errorf("the links of the close-out are %+v", got)
	}
	if got := b.traceEntry(trace.Link{From: "decisions/gone-zzz2", To: "work/refund-api-k3ne", Kind: trace.Applies}, "decisions/gone-zzz2"); !reflect.DeepEqual(got, Entry{Main: []Value{code("decisions/gone-zzz2")}, Meta: []Value{text("applies")}}) {
		t.Errorf("a link from no document is %+v", got)
	}
	if got := s.notes(b, d, notes).body.(Notes).DecisionNotes; len(got) != 1 || got[0].Label != "Refund within one day" {
		t.Errorf("decision notes %+v", got)
	}
	closeOut := workflow.CloseOut{Meta: workflow.Meta{ID: "close-out"}, Register: []workflow.Registration{{Question: "Who?", Recorded: true}}}
	if got := s.closeOut(b, document{meta: closeOut.Meta, typed: closeOut}, closeOut).body.(CloseOut).NotSettled.List.Groups[0].Rows[0].Cells[3].Values[0]; got != text("recorded") {
		t.Errorf("a recorded question is %+v", got)
	}
	other := workflow.Critique{Meta: workflow.Meta{ID: "critiques/other-zzz2"}}
	if got := s.critiqueFile(b, document{meta: other.Meta, typed: other}, other).body.(CritiqueFile); got.Findings.List.Len() != 0 || got.Summary.Meters != nil {
		t.Errorf("the findings of another critique are %+v", got.Findings)
	}
	if _, current, c := b.criterion(workflow.Acceptance{Work: "work/refund-api-k3ne", Criterion: "c9"}); !current || c.Criterion.ID != "" {
		t.Errorf("a missing criterion of a current item is %+v", c)
	}
	if got := external("tracker", "not a link"); got != text("tracker") {
		t.Errorf("external %+v", got)
	}
	if got := (Links{Upstream: []Entry{{}}, Downstream: []Entry{{}, {}}}).Count(); got != 3 {
		t.Errorf("the count of the links is %d", got)
	}
}
