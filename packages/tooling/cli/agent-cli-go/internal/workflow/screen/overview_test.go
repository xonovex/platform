package screen

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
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

func TestThePhasesOfAnOverviewAreStepsWithTheMarkTheWordAndTheFigureOfEach(t *testing.T) {
	steps := build(t, refunds(t), "/").Body.(Overview).Phases.Steps
	for i, want := range []PipelineStep{
		{Name: link("Research", "/research/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "1 of 2", Unit: "questions"},
		{Name: link("Decisions", "/decisions/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "2 of 3", Unit: "decisions"},
		{Name: link("Plan", "/plan"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "2 of 5", Unit: "notes and corrections"},
		{Name: link("Critique", "/critiques/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "1 of 2", Unit: "findings"},
		{Name: link("Work", "/work/"), Mark: MarkInProgress, Status: word("in progress", Neutral), Figure: "3 of 4", Unit: "work items"},
		{Name: link("Validation", "/verdicts/"), Mark: MarkDue, Status: word("needs you", Attention), Figure: "0 of 4", Unit: "work items"},
		{Name: link("Delivery", "/deliveries/"), Mark: MarkInProgress, Status: word("in progress", Neutral), Figure: "1 of 4", Unit: "work items"},
		{Name: link("Close-out", "/close-out"), Mark: MarkDone, Status: word("done", Positive), Figure: "1 of 2", Unit: "criteria"},
	} {
		if steps[i] != want {
			t.Errorf("the step is %+v, want %+v", steps[i], want)
		}
	}
}

func TestAStepThatCountsNothingHasNoFigureAndAStepWithoutAPageNoLink(t *testing.T) {
	o := build(t, shop(t), "/checkout-ui/").Body.(Overview)
	steps := o.Phases.Steps
	if got := steps[0]; got != (PipelineStep{Name: link("Research", "/checkout-ui/research/"), Mark: MarkPending, Status: word("not started", Neutral)}) {
		t.Errorf("the research step is %+v", got)
	}
	if got := steps[1]; got.Figure != "0 of 1" || got.Unit != "decision" {
		t.Errorf("the decisions step is %+v", got)
	}
	if got := steps[7]; got != (PipelineStep{Name: text("Close-out"), Mark: MarkPending, Status: word("not started", Neutral)}) {
		t.Errorf("the close-out step is %+v", got)
	}
	if !reflect.DeepEqual(o.Counts, []PhaseCount{{Phase: "Decisions", Fact: "0 of 1 decision settled"}}) {
		t.Errorf("the counts are %+v", o.Counts)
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
		if lead := "settle " + count(n, "decision", "decisions"); page.Head.Lead[1].Text != lead {
			t.Errorf("%d decisions: the lead is %q", n, page.Head.Lead[1].Text)
		}
		if got := page.Body.(Overview).Needing; got != n+6 {
			t.Errorf("%d decisions: %d things need the reader", n, got)
		}
	}
}

func TestTheOutlineOfAnOverviewNamesTheNeedsOnlyWhenSomethingNeedsTheReader(t *testing.T) {
	needing := build(t, refunds(t), "/")
	if got := entryTexts(needing.Frame.Outline); !reflect.DeepEqual(got, []string{"Needs you", "Phases", "Work", "Latest activity"}) {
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
