package route

import (
	"reflect"
	"testing"
)

func TestEveryParameterOfAFlowViewGivesBackItsView(t *testing.T) {
	for _, tc := range []struct {
		query string
		view  FlowView
	}{
		{"", FlowView{}},
		{"phases=decisions,work", FlowView{Phases: []string{"decisions", "work"}}},
		{"phases=", FlowView{Phases: []string{}}},
		{"links=chain,feeds", FlowView{Links: []LinkFamily{ChainLinks, FeedLinks}}},
		{"links=", FlowView{Links: []LinkFamily{}}},
		{"links=applies,chain,feeds,order,revisions", FlowView{Links: []LinkFamily{ApplyLinks, ChainLinks, FeedLinks, OrderLinks, RevisionLinks}}},
		{"old=show", FlowView{Old: true}},
		{"fold=all", FlowView{Fold: FoldAll}},
		{"fold=none", FlowView{Fold: FoldNone}},
		{"open=decisions:settled,work:work/rollout-k3ne", FlowView{Open: []string{"decisions:settled", "work:work/rollout-k3ne"}}},
		{"closed=work:none", FlowView{Closed: []string{"work:none"}}},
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
		{"phases=work,decisions,work", "phases=decisions,work"},
		{"links=order,feeds,chain,applies", ""},
		{"focus=work/api-k3ne&phases=work", "phases=work&focus=work/api-k3ne"},
		{"focus=work%2Fapi-k3ne", "focus=work/api-k3ne"},
		{"around=up&steps=2&rest=dim", ""},
		{"focus=work/api-k3ne&steps=1", "focus=work/api-k3ne"},
		{"focus=work/api-k3ne&steps=01", "focus=work/api-k3ne"},
		{"focus=work/api-k3ne&inner=draw", "focus=work/api-k3ne"},
		{"inner=count", ""},
		{"fold=all&closed=work:none", "fold=all"},
		{"fold=none&open=work:none", "fold=none"},
		{"open=work:none&closed=work:none,decisions:settled", "closed=decisions:settled"},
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

func TestAnUnknownNameOrABadValueIsNoView(t *testing.T) {
	for _, query := range []string{
		"color=blue",
		"phases",
		"phases=work&phases=plan",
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
