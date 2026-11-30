package screen

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// entryTexts are the texts of the entries of a list of the navigation.
func entryTexts(entries []NavEntry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Text)
	}
	return out
}

func TestTheNavigationListsTheViewsOfTheChangeApartFromItsEightPhases(t *testing.T) {
	f := build(t, refunds(t), "/").Frame
	if got := entryTexts(f.Nav); !reflect.DeepEqual(got, []string{"Overview", "Flow", "Log", "Diagrams"}) {
		t.Errorf("the views are %v", got)
	}
	if got := entryTexts(f.Phases); !reflect.DeepEqual(got, []string{"Research", "Decisions", "Plan", "Critique", "Work", "Validation", "Delivery", "Close-out"}) {
		t.Errorf("the phases are %v", got)
	}
	if f.Nav[1].Count != "23" || !reflect.DeepEqual(f.Nav[2], NavEntry{Text: "Log", URL: "/log/", Count: "9"}) || !f.Nav[0].Current {
		t.Errorf("the views are %+v", f.Nav)
	}
	if f.Progress != "1 of 8 done" {
		t.Errorf("the progress is %q", f.Progress)
	}
}

func TestEachPhaseOfTheNavigationHasTheMarkAndTheWordOfItsStatusItsCountAndItsNote(t *testing.T) {
	phases := build(t, refunds(t), "/").Frame.Phases
	for i, want := range []NavEntry{
		{Text: "Research", URL: "/research/", Count: "3", Note: word("3 open", Attention), Mark: MarkDue, Status: "needs you"},
		{Text: "Decisions", URL: "/decisions/", Count: "4", Note: word("1 open", Attention), Mark: MarkDue, Status: "needs you"},
		{Text: "Plan", URL: "/plan", Note: word("1 open", Attention), Mark: MarkDue, Status: "needs you"},
		{Text: "Critique", URL: "/critiques/", Count: "1", Note: word("1 open", Attention), Mark: MarkDue, Status: "needs you"},
		{Text: "Work", URL: "/work/", Count: "4", Note: word("1 failing", Risk), Mark: MarkInProgress, Status: "in progress"},
		{Text: "Validation", URL: "/verdicts/", Count: "3", Mark: MarkDue, Status: "needs you"},
		{Text: "Delivery", URL: "/deliveries/", Count: "5", Mark: MarkInProgress, Status: "in progress"},
		{Text: "Close-out", URL: "/close-out", Mark: MarkDone, Status: "done"},
	} {
		if !reflect.DeepEqual(phases[i], want) {
			t.Errorf("the phase is %+v, want %+v", phases[i], want)
		}
	}
}

func TestEveryStatusOfAPhaseHasItsMark(t *testing.T) {
	for status, want := range map[snapshot.PhaseStatus]Mark{
		snapshot.Done:       MarkDone,
		snapshot.NeedsYou:   MarkDue,
		snapshot.InProgress: MarkInProgress,
		snapshot.NotStarted: MarkPending,
	} {
		if got := phaseMark(status); got != want {
			t.Errorf("the mark of %s is %s", status, got)
		}
	}
}

func TestAPhaseWithoutAPageKeepsItsEntryWithoutAURL(t *testing.T) {
	phases := build(t, shop(t), "/checkout-ui/").Frame.Phases
	if len(phases) != 8 {
		t.Fatalf("%d phases", len(phases))
	}
	if got := phases[7]; !reflect.DeepEqual(got, NavEntry{Text: "Close-out", Mark: MarkPending, Status: "not started"}) {
		t.Errorf("the close-out is %+v", got)
	}
	if got := phases[2]; got.URL != "/checkout-ui/plan" || got.Count != "" {
		t.Errorf("the plan is %+v", got)
	}
}

func TestTheNavigationMarksThePageShownAndTheSectionOfTheDocumentShown(t *testing.T) {
	s := refunds(t)
	type marked struct {
		text            string
		current, within bool
	}
	for path, want := range map[string]marked{
		"/":      {"Overview", true, false},
		"/flow/": {"Flow", true, false},
		"/log/":  {"Log", true, false},
		"/log/2026-11-15-validating-work-item-66cz": {"Log", false, true},
		"/plan":                 {"Plan", true, false},
		"/close-out":            {"Close-out", true, false},
		"/work/":                {"Work", true, false},
		"/work/refund-api-k3ne": {"Work", false, true},
	} {
		f := build(t, s, path).Frame
		var got []marked
		for _, e := range append(append([]NavEntry{}, f.Nav...), f.Phases...) {
			if e.Current || e.Within {
				got = append(got, marked{e.Text, e.Current, e.Within})
			}
		}
		if !reflect.DeepEqual(got, []marked{want}) {
			t.Errorf("%s marks %+v, want %+v", path, got, want)
		}
	}
}

func TestTheBreadcrumbLeadsToThePagesAboveAndLeavesOutThePageItself(t *testing.T) {
	alone, family, packaged := refunds(t), shop(t), loyalty(t)
	for name, c := range map[string]struct {
		s    snapshot.Snapshot
		path string
		want []Value
	}{
		"the overview of a lone change":     {alone, "/", nil},
		"a section":                         {alone, "/work/", []Value{link("Overview", "/")}},
		"the flow":                          {alone, "/flow/", []Value{link("Overview", "/")}},
		"a document of a section":           {alone, "/work/refund-api-k3ne", []Value{link("Overview", "/"), link("Work", "/work/")}},
		"a document without a section":      {alone, "/plan", []Value{link("Overview", "/")}},
		"a work item of a package":          {packaged, "/work/points-api-r2xk", []Value{link("Overview", "/"), link("Work", "/work/"), link("Points rollout", "/work/points-rollout-h4nb")}},
		"the family":                        {family, "/", nil},
		"the overview of a member":          {family, "/checkout-ui/", []Value{link("Shop", "/")}},
		"a document of a member":            {family, "/payments-api/work/charge-k3ne", []Value{link("Shop", "/"), link("Payments API", "/payments-api/"), link("Work", "/payments-api/work/")}},
		"a member without a valid read":     {neverValid(t), "/payments-api/", []Value{link("Shop", "/")}},
		"the findings of a lone change":     {alone, "/findings/", []Value{link("Overview", "/")}},
		"the findings of an invalid member": {neverValid(t), "/payments-api/findings/", []Value{link("Shop", "/")}},
	} {
		if got := build(t, c.s, c.path).Frame.Crumbs; !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: the breadcrumb is %+v, want %+v", name, got, c.want)
		}
	}
}

func TestABundleWithoutAValidReadHasOnlyItsFindingsAndNoPhases(t *testing.T) {
	f := build(t, neverValid(t), "/payments-api/").Frame
	if !reflect.DeepEqual(f.Nav, []NavEntry{{Text: "Findings", URL: "/payments-api/findings/", Count: "2", Current: true}}) || f.Phases != nil || f.Progress != "" {
		t.Errorf("the navigation is %+v with %+v and %q", f.Nav, f.Phases, f.Progress)
	}
}

func TestTheViewsListTheFindingsWhileTheLatestReadHasSomeOrThePageShowsThem(t *testing.T) {
	late := build(t, outOfDate(t), "/payments-api/").Frame
	if got := late.Nav[len(late.Nav)-1]; !reflect.DeepEqual(got, NavEntry{Text: "Findings", URL: "/payments-api/findings/", Count: "1"}) || len(late.Phases) != 8 {
		t.Errorf("the views of an out-of-date bundle end with %+v", got)
	}
	shown := build(t, refunds(t), "/findings/").Frame
	if got := shown.Nav[len(shown.Nav)-1]; !reflect.DeepEqual(got, NavEntry{Text: "Findings", URL: "/findings/", Count: "0", Current: true}) {
		t.Errorf("the views of the findings page end with %+v", got)
	}
	if got := entryTexts(build(t, refunds(t), "/").Frame.Nav); got[len(got)-1] != "Diagrams" {
		t.Errorf("the views of a valid bundle are %v", got)
	}
}
