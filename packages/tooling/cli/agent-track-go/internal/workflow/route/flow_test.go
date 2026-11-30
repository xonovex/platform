package route

import (
	"net/url"
	"reflect"
	"testing"
)

func TestEveryParameterOfAFlowViewGivesBackItsView(t *testing.T) {
	for _, tc := range []struct {
		query string
		view  FlowView
	}{
		{"", FlowView{}},
		{"phases=decisions&phases=work", FlowView{Phases: []string{"decisions", "work"}}},
		{"phases=", FlowView{Phases: []string{}}},
		{"links=chain&links=feeds", FlowView{Links: []LinkFamily{ChainLinks, FeedLinks}}},
		{"links=", FlowView{Links: []LinkFamily{}}},
		{"links=applies&links=chain&links=feeds&links=order&links=revisions", FlowView{Links: []LinkFamily{ApplyLinks, ChainLinks, FeedLinks, OrderLinks, RevisionLinks}}},
		{"old=show", FlowView{Old: true}},
		{"fold=all", FlowView{Fold: FoldAll}},
		{"fold=none", FlowView{Fold: FoldNone}},
		{"open=decisions:settled&open=work:work/rollout-k3ne", FlowView{Open: []string{"decisions:settled", "work:work/rollout-k3ne"}}},
		{"closed=work:none", FlowView{Closed: []string{"work:none"}}},
		{"closed=work:work/a%2Cb-k3ne", FlowView{Closed: []string{"work:work/a,b-k3ne"}}},
		{"inner=draw", FlowView{Inner: InnerDraw}},
		{"focus=work/api-k3ne", FlowView{Focus: "work/api-k3ne"}},
		{"inner=count&focus=work/api-k3ne&around=up&steps=2&rest=dim", FlowView{Inner: InnerCount, Focus: "work/api-k3ne", Around: AroundUp, Steps: 2, DimRest: true}},
		{"focus=work/api-k3ne&around=down&steps=all", FlowView{Focus: "work/api-k3ne", Around: AroundDown, Steps: AllSteps}},
		{"focus=decisions/a%20b%2Cc-k3ne", FlowView{Focus: "decisions/a b,c-k3ne"}},
	} {
		got, canonical, ok := ParseFlow(tc.query)
		if !ok || !canonical || !reflect.DeepEqual(got, tc.view) {
			t.Errorf("ParseFlow(%q) = %+v, canonical %v, ok %v; want %+v", tc.query, got, canonical, ok, tc.view)
		}
		if built := tc.view.query(); built != tc.query {
			t.Errorf("the query of %+v is %q, want %q", tc.view, built, tc.query)
		}
	}
}

func TestAQueryOutsideTheCanonicalFormNamesItsCanonicalView(t *testing.T) {
	for _, tc := range []struct {
		query, canonical string
	}{
		{"phases=work&phases=decisions&phases=work", "phases=decisions&phases=work"},
		{"links=order&links=feeds&links=chain&links=applies", ""},
		{"around=up&steps=2&rest=dim", ""},
		{"focus=work/api-k3ne&steps=1", "focus=work/api-k3ne"},
		{"focus=work/api-k3ne&steps=01", "focus=work/api-k3ne"},
		{"focus=work/api-k3ne&inner=draw", "focus=work/api-k3ne"},
		{"inner=count", ""},
		{"fold=all&closed=work:none", "fold=all"},
		{"fold=none&open=work:none", "fold=none"},
		{"open=work:none&closed=work:none&closed=decisions:settled", "closed=decisions:settled"},
		{"open=", ""},
	} {
		view, canonical, ok := ParseFlow(tc.query)
		if !ok || canonical {
			t.Errorf("ParseFlow(%q): canonical %v, ok %v; want a valid query outside the canonical form", tc.query, canonical, ok)
		}
		if got := view.query(); got != tc.canonical {
			t.Errorf("the canonical query of %q is %q, want %q", tc.query, got, tc.canonical)
		}
	}
}

// A reverse proxy may decode the query and encode it again with its names in
// sorted order, as url.Values.Encode does: the view and its canonical form
// stay, so the redirect to the canonical URL never loops behind it.
func TestAQueryInAnotherEncodingOrOrderKeepsItsCanonicalView(t *testing.T) {
	for _, query := range []string{
		"phases=decisions&phases=work",
		"links=applies&links=chain&links=order",
		"open=decisions:settled&open=work:work/rollout-k3ne",
		"closed=work:work/a%2Cb-k3ne",
		"phases=work&inner=count&focus=work/api-k3ne&around=up&steps=2&rest=dim",
		"focus=decisions/a%20b%2Cc-k3ne",
	} {
		want, _, _ := ParseFlow(query)
		values, err := url.ParseQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		again := values.Encode()
		got, canonical, ok := ParseFlow(again)
		if !ok || !canonical || !reflect.DeepEqual(got, want) {
			t.Errorf("ParseFlow(%q), the query %q encoded again, = %+v, canonical %v, ok %v; want %+v", again, query, got, canonical, ok, want)
		}
	}
}

func TestAnUnknownNameOrABadValueIsNoView(t *testing.T) {
	for _, query := range []string{
		"color=blue",
		"fold=all&fold=none",
		"phases=work&phases=",
		"phases=work;plan",
		"phases=Work",
		"phases=work,,plan",
		"phases=%zz",
		"links=lines",
		"old=yes",
		"fold=some",
		"open=work",
		"open=:none",
		"closed=work:",
		"inner=hide",
		"focus=",
		"focus=%zz",
		"around=left",
		"steps=0",
		"steps=-2",
		"steps=many",
		"rest=hide",
	} {
		if view, _, ok := ParseFlow(query); ok {
			t.Errorf("ParseFlow(%q) = %+v, want no view", query, view)
		}
	}
}

func TestTheDefaultsOfAFlowViewDependOnItsFocus(t *testing.T) {
	plain, focused := FlowView{}, FlowView{Focus: "plan"}
	if plain.DrawsInner() || !focused.DrawsInner() || !(FlowView{Inner: InnerDraw}).DrawsInner() || (FlowView{Focus: "plan", Inner: InnerCount}).DrawsInner() {
		t.Error("the links inside a column are drawn in a focus view only, unless the view says otherwise")
	}
	if plain.StepCount() != 1 || (FlowView{Steps: AllSteps}).StepCount() != AllSteps {
		t.Error("a view reaches one step by default")
	}
	if !reflect.DeepEqual(plain.Families(), DefaultLinks) || len((FlowView{Links: []LinkFamily{}}).Families()) != 0 {
		t.Error("a view shows the default families unless it names its own")
	}
	if got := (FlowView{Focus: "plan", Steps: -5}).Canonical().Steps; got != 0 {
		t.Errorf("a negative number of steps is the default, not %d", got)
	}
}

func TestTheAnchorOfABoxEscapesItsKey(t *testing.T) {
	for key, want := range map[string]string{
		"work/api-k3ne":     "flow-work/api-k3ne",
		"decisions:settled": "flow-decisions:settled",
		"a b#c":             "flow-a%20b%23c",
	} {
		if got := FlowAnchor(key); got != want {
			t.Errorf("FlowAnchor(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestTheTwinOfABoxOfTheFlowHasAnElementIDOfItsOwnForEachWidth(t *testing.T) {
	for key, want := range map[string]string{
		"work/alpha-a1b2": "flow1520-work/alpha-a1b2",
		"column:research": "flow1520-column:research",
		"a b#c":           "flow1520-a%20b%23c",
	} {
		if got := FlowTwin(key, 1520); got != want || got == FlowAnchor(key) {
			t.Errorf("FlowTwin(%q, 1520) = %q, want %q", key, got, want)
		}
	}
	if FlowTwin("work/alpha-a1b2", 1520) == FlowTwin("work/alpha-a1b2", 1840) {
		t.Error("the twins of a box for two widths have one element ID")
	}
}
