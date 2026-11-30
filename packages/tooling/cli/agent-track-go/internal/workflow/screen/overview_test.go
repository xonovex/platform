package screen

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	nextstep "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

func TestAnOverviewGivesTheKeyNumbersOfTheChange(t *testing.T) {
	o := build(t, refunds(t), "/").Body.(Overview)
	want := []Stat{{Label: "Phases done", Count: 1, Unit: "of 8"}, {Label: "Work items", Count: 4}, {Label: "Latest run", Count: 5, Unit: "days ago", At: time.Date(2026, time.November, 15, 10, 0, 0, 0, time.UTC)}}
	if !reflect.DeepEqual(o.Stats, want) {
		t.Errorf("the stats are %+v", o.Stats)
	}
}

func TestAChangeWithoutARunHasNoStatOfItsLatestRun(t *testing.T) {
	s := refunds(t)
	s.Bundles[0].View.Activity = nil
	o := build(t, s, "/").Body.(Overview)
	if len(o.Stats) != 2 || o.Activity != nil {
		t.Errorf("the stats are %+v with the runs %+v", o.Stats, o.Activity)
	}
}

func TestTheStatOfTheLatestRunIsTheAgeOfItsInstantAsANumberWithItsUnit(t *testing.T) {
	at := now.Add(-time.Hour)
	for name, c := range map[string]struct {
		at   time.Time
		want Stat
	}{
		"an hour":             {at, Stat{Label: "Latest run", Count: 1, Unit: "hour ago", At: at}},
		"under a minute":      {now, Stat{Label: "Latest run", Unit: "less than a minute ago", At: now}},
		"a time not recorded": {time.Time{}, Stat{Label: "Latest run", Words: []Value{text("not recorded")}}},
	} {
		if got := runStat(c.at, now); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: the stat is %+v", name, got)
		}
	}
}

// stepFacts is a step of a phase map without its bar and its waits, so two
// steps compare.
func stepFacts(s PipelineStep) PipelineStep {
	s.Bar, s.Waits = nil, nil
	return s
}

func TestThePhasesOfAnOverviewAreStepsWithTheMarkTheWordAndTheFactsOfEach(t *testing.T) {
	steps := build(t, refunds(t), "/").Body.(Overview).Phases.Steps
	for i, want := range []PipelineStep{
		{Name: link("Research", "/research/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "1 of 2", Unit: "questions", Documents: "3 documents"},
		{Name: link("Decisions", "/decisions/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "2 of 3", Unit: "decisions", Documents: "4 documents", Next: true},
		{Name: link("Plan", "/plan"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "2 of 5", Unit: "notes and corrections", Documents: "1 document"},
		{Name: link("Critique", "/critiques/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "1 of 2", Unit: "findings", Documents: "1 document"},
		{Name: link("Work", "/work/"), Mark: MarkInProgress, Status: word("in progress", Neutral), Figure: "3 of 4", Unit: "work items", Documents: "4 documents"},
		{Name: link("Validation", "/verdicts/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "0 of 4", Unit: "work items", Documents: "3 documents"},
		{Name: link("Delivery", "/deliveries/"), Mark: MarkInProgress, Status: word("in progress", Neutral), Figure: "1 of 4", Unit: "work items", Documents: "5 documents"},
		{Name: link("Close-out", "/close-out"), Mark: MarkDone, Status: word("done", Positive), Figure: "1 of 2", Unit: "criteria", Documents: "1 document"},
	} {
		if got := stepFacts(steps[i]); !reflect.DeepEqual(got, want) {
			t.Errorf("the step is %+v, want %+v", got, want)
		}
	}
}

func TestTheBarOfAStepIsTheShareOfWhatThePhaseCountsThatIsDone(t *testing.T) {
	steps := build(t, refunds(t), "/").Body.(Overview).Phases.Steps
	want := []MeterSegment{{Word: "answered", Count: 1, Tone: Positive, Width: 5000}, {Word: "the rest", Count: 1, Rest: true, Start: 5000, Width: 5000}}
	if got := steps[0].Bar; !reflect.DeepEqual(got, want) {
		t.Errorf("the bar of the research step is %+v", got)
	}
	// A phase with nothing done has the track alone.
	if got := steps[5].Bar; !reflect.DeepEqual(got, []MeterSegment{{Word: "the rest", Count: 4, Rest: true, Width: 10000}}) {
		t.Errorf("the bar of the validation step is %+v", got)
	}
}

func TestTheActionsThatWaitHangBelowThePhaseOfTheirNeed(t *testing.T) {
	steps := build(t, refunds(t), "/").Body.(Overview).Phases.Steps
	due := func(heading, group, skill string) PhaseWait {
		return PhaseWait{Words: one(link(heading, "#"+group)), Skill: skill, Mark: MarkDue, Tone: Attention}
	}
	for i, want := range [][]PhaseWait{
		{due("Answer 1 research question", "needs-question", "settling-questions")},
		{due("Settle 1 decision", "needs-decision", "settling-questions")},
		{due("Apply 1 FIXME note", "needs-note", "revising-plan"), due("Apply 1 page correction", "needs-page-correction", "revising-plan"), due("Apply 1 research correction", "needs-research-correction", "revising-plan")},
		{due("Resolve 1 critique finding", "needs-finding", "revising-plan")},
		nil,
		{{Words: one(link("Fix 1 failing criterion", "#needs-criterion")), Skill: "implementing-work-item", Mark: MarkFailing, Tone: Risk}},
		nil,
		nil,
	} {
		if got := steps[i].Waits; !reflect.DeepEqual(got, want) {
			t.Errorf("the actions that wait in %s are %+v, want %+v", steps[i].Name.Text, got, want)
		}
	}
	// Each action links to a group of the panel.
	groups := map[string]bool{}
	for _, g := range build(t, refunds(t), "/").Body.(Overview).Needs {
		groups["#"+g.ID] = true
	}
	for _, step := range steps {
		for _, w := range step.Waits {
			if !groups[w.Words[0].URL] {
				t.Errorf("the action %q links to %q, which is no group of the panel", w.Words[0].Text, w.Words[0].URL)
			}
		}
	}
}

// nextSteps is the names of the steps of the overview that hold the next
// action, and the actions that wait in the steps of the map.
func nextSteps(t *testing.T, s snapshot.Snapshot) (next []string, waits []PhaseWait) {
	t.Helper()
	for _, step := range build(t, s, "/").Body.(Overview).Phases.Steps {
		if step.Next {
			next = append(next, step.Name.Text)
		}
		waits = append(waits, step.Waits...)
	}
	return next, waits
}

func TestTheNextActionOfAChangeWithoutNeedsWaitsInItsPhaseInItsOwnWords(t *testing.T) {
	next, waits := nextSteps(t, labels(t))
	want := []PhaseWait{{Words: []Value{text("Prepare the delivery of "), link("3 work items", "/work/")}, Skill: "preparing-delivery", Mark: MarkDue, Tone: Attention}}
	if !reflect.DeepEqual(next, []string{"Delivery"}) || !reflect.DeepEqual(waits, want) {
		t.Errorf("the next action waits in %v as %+v", next, waits)
	}
	// The fix of a failing item is a fix.
	next, waits = nextSteps(t, with(t, func(v *snapshot.View) { v.Items[2].State = snapshot.ItemFailing }))
	want = []PhaseWait{{Words: []Value{text("Fix "), link("Refund ledger entry", "/work/refund-ledger-q7wd")}, Skill: "implementing-work-item", Mark: MarkFailing, Tone: Risk}}
	if !reflect.DeepEqual(next, []string{"Validation"}) || !reflect.DeepEqual(waits, want) {
		t.Errorf("the fix waits in %v as %+v", next, waits)
	}
	for phase, change := range map[string]func(v *snapshot.View){
		"Research": func(v *snapshot.View) {
			for i := range v.Phases {
				v.Phases[i].Status = snapshot.NotStarted
			}
		},
		"Plan":       func(v *snapshot.View) { v.Model.Plan = nil },
		"Work":       func(v *snapshot.View) { v.Packages = nil },
		"Validation": func(v *snapshot.View) { v.Items[0].State = snapshot.ItemToValidate },
		"Delivery":   func(v *snapshot.View) { v.Items[0].State = snapshot.ItemToApply },
		"Close-out":  func(v *snapshot.View) { v.Packages[0].Next = nextstep.Next{Step: nextstep.ValidatePackage} },
	} {
		if next, waits := nextSteps(t, with(t, change)); !reflect.DeepEqual(next, []string{phase}) || len(waits) != 1 {
			t.Errorf("the next action waits in %v as %+v, want it in %s", next, waits, phase)
		}
	}
	gated := with(t, func(v *snapshot.View) {
		c := *v.Model.CloseOut
		c.Blockers = []workflow.Blocker{{Name: "The review", Kind: workflow.BlockerHumanGate, Owner: "dana"}}
		v.Model.CloseOut = &c
	})
	if next, waits := nextSteps(t, gated); !reflect.DeepEqual(next, []string{"Close-out"}) || waits[0].Skill != "" || waits[0].Words[0].Text != "The review, a human gate of the " {
		t.Errorf("the gate waits in %v as %+v", next, waits)
	}
}

func TestAChangeWithNothingDueHasNoNextStepAndTheFindingsOfTheReadWaitInNoPhase(t *testing.T) {
	if next, waits := nextSteps(t, quiet(t)); next != nil || waits != nil {
		t.Errorf("the quiet change has the next steps %v and the actions %+v", next, waits)
	}
	found := quiet(t)
	found.Bundles[0].Findings = []findings.Finding{{Level: findings.Warn, Code: "index", Path: "index.md", Message: "the index is stale"}}
	if next, waits := nextSteps(t, found); next != nil || waits != nil {
		t.Errorf("the findings of the read wait in %v as %+v", next, waits)
	}
}

func TestAStepThatCountsNothingHasNoFigureAndAStepWithoutAPageNoLink(t *testing.T) {
	o := build(t, shop(t), "/checkout-ui/").Body.(Overview)
	steps := o.Phases.Steps
	if got := stepFacts(steps[0]); !reflect.DeepEqual(got, PipelineStep{Name: link("Research", "/checkout-ui/research/"), Mark: MarkPending, Status: word("not started", Neutral), Documents: "0 documents"}) || steps[0].Bar != nil {
		t.Errorf("the research step is %+v", steps[0])
	}
	if got := steps[1]; got.Figure != "0 of 1" || got.Unit != "decision" || got.Documents != "1 document" {
		t.Errorf("the decisions step is %+v", got)
	}
	if got := stepFacts(steps[7]); !reflect.DeepEqual(got, PipelineStep{Name: text("Close-out"), Mark: MarkPending, Status: word("not started", Neutral), Documents: "0 documents"}) {
		t.Errorf("the close-out step is %+v", got)
	}
	if !reflect.DeepEqual(o.Counts, []PhaseCount{{Phase: "Decisions", Fact: "0 of 1 decision settled"}}) {
		t.Errorf("the counts are %+v", o.Counts)
	}
}

func TestTheStepsOfACardOfAFamilyHaveTheNameTheMarkAndTheWordAlone(t *testing.T) {
	for _, card := range build(t, shop(t), "/").Body.(Family).Cards {
		for _, step := range card.Phases.Steps {
			if !reflect.DeepEqual(step, PipelineStep{Name: step.Name, Mark: step.Mark, Status: step.Status}) || step.Name.Text == "" {
				t.Errorf("the step of the card of %s is %+v", card.Name, step)
			}
		}
	}
}

func TestAnOverviewSaysWhatTheFigureOfEachPhaseCounts(t *testing.T) {
	got := build(t, refunds(t), "/").Body.(Overview).Counts
	want := []PhaseCount{
		{"Research", "1 of 2 questions answered"},
		{"Decisions", "2 of 3 decisions settled"},
		{"Plan", "2 of 5 notes and corrections with a disposition"},
		{"Critique", "1 of 2 findings with a disposition"},
		{"Work", "3 of 4 work items ready"},
		{"Validation", "0 of 4 work items passed, proven or accepted"},
		{"Delivery", "1 of 4 work items with delivery text"},
		{"Close-out", "1 of 2 criteria met"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the counts are %+v", got)
	}
}

func TestTheWorkOfAnOverviewIsAMeterOfTheStatesThatHaveItems(t *testing.T) {
	work := build(t, refunds(t), "/").Body.(Overview).Work
	want := []MeterPart{{Word: word("to validate", Attention), Count: 2}, {Word: word("failing", Risk), Count: 1}, {Word: word("waiting", Neutral), Count: 1}}
	if work.Label != "Work items by state" || !reflect.DeepEqual(work.Parts, want) || len(work.Segments) != 3 || work.Segments[0].Width != 5000 {
		t.Errorf("the meter is %+v", work)
	}
	none := build(t, shop(t), "/checkout-ui/").Body.(Overview)
	if none.Work.Parts != nil || none.Work.Segments != nil || none.Packages != nil {
		t.Errorf("a change without work items shows %+v and %+v", none.Work, none.Packages)
	}
}

func TestAChangeWithoutAPackageFileHasNoPackageRow(t *testing.T) {
	o := build(t, shop(t), "/payments-api/").Body.(Overview)
	if o.Packages != nil || len(o.Work.Parts) != 1 {
		t.Errorf("the overview shows the rows %+v and the meter %+v", o.Packages, o.Work)
	}
}

func TestAPackageWithoutACurrentItemSaysSoAndHasNoBar(t *testing.T) {
	rows := build(t, refunds(t), "/").Body.(Overview).Packages
	if len(rows) != 2 || rows[0].Title.Text != "Refund package" || rows[0].Figure != "no current work item" || rows[0].Segments != nil {
		t.Errorf("the rows are %+v", rows)
	}
	if got := rows[1]; got.Figure != "0 of 4 work items delivered" || len(got.Segments) != 3 {
		t.Errorf("the row of the items without a package is %+v", got)
	}
}

// decisions is the order-refunds bundle with n open decisions.
func decisions(t *testing.T, n int) snapshot.Snapshot {
	t.Helper()
	s := refunds(t)
	v := s.Bundles[0].View
	var open snapshot.Attention
	var rest []snapshot.Attention
	for _, a := range v.Attention {
		if a.Need == snapshot.DecisionOpen {
			open = a
		} else {
			rest = append(rest, a)
		}
	}
	for range n {
		rest = append(rest, open)
	}
	v.Attention = rest
	return s
}

func TestAGroupOfNeedsShowsItsFirstEntriesAndFoldsTheOthers(t *testing.T) {
	for n, want := range map[int][2]int{1: {1, 0}, 3: {3, 0}, 4: {4, 0}, 5: {3, 2}, 9: {3, 6}} {
		page := build(t, decisions(t, n), "/")
		group := page.Body.(Overview).Needs[0]
		if len(group.Entries) != want[0] || len(group.More) != want[1] {
			t.Errorf("%d decisions: %d entries show and %d are folded", n, len(group.Entries), len(group.More))
		}
		if heading := "Settle " + count(n, "decision", "decisions"); group.Heading != heading {
			t.Errorf("%d decisions: the heading is %q", n, group.Heading)
		}
		if headline := "settle " + count(n, "decision", "decisions"); page.Head.Headline[1].Text != headline {
			t.Errorf("%d decisions: the headline is %q", n, page.Head.Headline[1].Text)
		}
		if got := page.Body.(Overview).Needing; got != n+6 {
			t.Errorf("%d decisions: %d things need the reader", n, got)
		}
	}
}

func TestTheOutlineOfAnOverviewNamesTheNeedsOnlyWhenSomethingNeedsTheReader(t *testing.T) {
	needing := build(t, refunds(t), "/")
	if got := entryTexts(needing.Frame.Outline); !reflect.DeepEqual(got, []string{"Phases", "Needs you", "Work", "Latest activity"}) {
		t.Errorf("the outline is %v", got)
	}
	quiet := build(t, loyalty(t), "/")
	if got := entryTexts(quiet.Frame.Outline); !reflect.DeepEqual(got, []string{"Phases", "Work", "Latest activity"}) {
		t.Errorf("the outline is %v", got)
	}
	if o := quiet.Body.(Overview); o.Needs != nil {
		t.Errorf("the quiet overview shows %+v", o.Needs)
	}
}

func TestTheProgressSentenceNamesTheFurthestPhaseThatHasStarted(t *testing.T) {
	for want, phases := range map[string][]snapshot.Phase{
		"No phase has started.":     {{Name: snapshot.Research, Status: snapshot.NotStarted}},
		"Research is done.":         {{Name: snapshot.Research, Status: snapshot.Done}, {Name: snapshot.Decisions, Status: snapshot.NotStarted}},
		"Decisions needs you.":      {{Name: snapshot.Research, Status: snapshot.Done}, {Name: snapshot.Decisions, Status: snapshot.NeedsYou}},
		"Decisions is in progress.": {{Name: snapshot.Research, Status: snapshot.NeedsYou}, {Name: snapshot.Decisions, Status: snapshot.InProgress}},
	} {
		if got := progressSentence(phases); got != want {
			t.Errorf("the sentence is %q, want %q", got, want)
		}
	}
	if got := phasesDone([]snapshot.Phase{{Status: snapshot.Done}, {Status: snapshot.NeedsYou}, {Status: snapshot.Done}}); got != "2 of 3 phases done" {
		t.Errorf("the phases done are %q", got)
	}
	if needSentence(0) != "Nothing needs you now." || needSentence(1) != "1 thing needs you." || needSentence(3) != "3 things need you." {
		t.Errorf("the sentences are %q, %q and %q", needSentence(0), needSentence(1), needSentence(3))
	}
}
