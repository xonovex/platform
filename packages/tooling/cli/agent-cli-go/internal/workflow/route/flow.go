package route

import (
	"cmp"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// LinkFamily is a set of link kinds that the flow draws in one line style.
type LinkFamily string

// The link families, in the order of the controls.
const (
	FeedLinks     LinkFamily = "feeds"
	ApplyLinks    LinkFamily = "applies"
	ChainLinks    LinkFamily = "chain"
	OrderLinks    LinkFamily = "order"
	RevisionLinks LinkFamily = "revisions"
)

// LinkFamilies lists every link family in the order of the controls.
var LinkFamilies = []LinkFamily{FeedLinks, ApplyLinks, ChainLinks, OrderLinks, RevisionLinks}

// DefaultLinks are the families that a view without the links parameter
// shows: every family but the revisions.
var DefaultLinks = []LinkFamily{ApplyLinks, ChainLinks, FeedLinks, OrderLinks}

// Fold is the folding of every group of a view.
type Fold int

const (
	// FoldByRule folds the groups of a column with many documents.
	FoldByRule Fold = iota
	// FoldAll folds every group.
	FoldAll
	// FoldNone unfolds every group.
	FoldNone
)

// Inner is how a view shows the links between documents of one column.
type Inner int

const (
	// InnerByFocus counts them in a view without a focus and draws them in a
	// view with one.
	InnerByFocus Inner = iota
	// InnerCount counts them on their boxes.
	InnerCount
	// InnerDraw draws them.
	InnerDraw
)

// Around is the direction of the path of a focus view.
type Around int

const (
	// AroundBoth reaches upstream and downstream.
	AroundBoth Around = iota
	// AroundUp reaches upstream only.
	AroundUp
	// AroundDown reaches downstream only.
	AroundDown
)

// AllSteps is the Steps of a path without a limit.
const AllSteps = -1

// FlowView is one view of the flow page. Phases names the columns to show,
// nil for every column with a shown document; Links names the link families,
// nil for DefaultLinks. Open and Closed hold group keys, column:group, that
// unfold or fold against the folding rule. Steps is the number of links from
// the focused document: zero is the default of one step, and AllSteps every
// step. Around, Steps and DimRest apply only to a view with a Focus.
type FlowView struct {
	Phases  []string
	Links   []LinkFamily
	Old     bool
	Fold    Fold
	Open    []string
	Closed  []string
	Inner   Inner
	Focus   workflow.ConceptID
	Around  Around
	Steps   int
	DimRest bool
}

// The values of the parameters that are not lists or IDs.
var (
	folds   = map[string]Fold{"all": FoldAll, "none": FoldNone}
	inners  = map[string]Inner{"count": InnerCount, "draw": InnerDraw}
	arounds = map[string]Around{"up": AroundUp, "down": AroundDown}
)

// Canonical returns the view in its canonical form: each list sorted and
// without repeats, a group key in both Open and Closed in neither, and every
// parameter that has its default or no effect at its zero value. Whether a
// group key repeats what the folding rule gives depends on the bundle, so the
// form keeps it.
func (v FlowView) Canonical() FlowView {
	out := v
	out.Phases = set(v.Phases)
	out.Links = set(v.Links)
	if slices.Equal(out.Links, DefaultLinks) {
		out.Links = nil
	}
	open, closed := set(v.Open), set(v.Closed)
	out.Open = without(open, closed)
	out.Closed = without(closed, open)
	switch v.Fold {
	case FoldAll:
		out.Closed = nil
	case FoldNone:
		out.Open = nil
	}
	if v.Focus == "" {
		out.Around, out.Steps, out.DimRest = AroundBoth, 0, false
	}
	if out.Steps == 1 || out.Steps < AllSteps {
		out.Steps = 0
	}
	if v.Inner == InnerCount && v.Focus == "" || v.Inner == InnerDraw && v.Focus != "" {
		out.Inner = InnerByFocus
	}
	return out
}

// DrawsInner reports whether the view draws the links inside a column.
func (v FlowView) DrawsInner() bool {
	return v.Inner == InnerDraw || v.Inner == InnerByFocus && v.Focus != ""
}

// Families returns the link families of the view.
func (v FlowView) Families() []LinkFamily {
	if v.Links == nil {
		return DefaultLinks
	}
	return v.Links
}

// StepCount returns the number of steps of the path, or AllSteps.
func (v FlowView) StepCount() int { return cmp.Or(v.Steps, 1) }

// set sorts a list and drops its repeats. An empty list stays empty and nil
// stays nil, because an empty list of phases or families is a view of its own.
func set[T ~string](list []T) []T {
	if list == nil {
		return nil
	}
	out := slices.Clone(list)
	slices.Sort(out)
	return slices.Compact(out)
}

// without returns the keys of a that b does not hold, or nil for none.
func without(a, b []string) []string {
	var out []string
	for _, k := range a {
		if !slices.Contains(b, k) {
			out = append(out, k)
		}
	}
	return out
}

// query is the query of the canonical form of the view, without the question
// mark, with its parameters in a fixed order. A list repeats its parameter
// once for each item, so no item depends on how a separator is encoded; the
// empty list is the parameter with the empty value.
func (v FlowView) query() string {
	v = v.Canonical()
	var parts []string
	add := func(name, value string) { parts = append(parts, name+"="+value) }
	if v.Phases != nil {
		addList(add, "phases", v.Phases)
	}
	if v.Links != nil {
		addList(add, "links", v.Links)
	}
	if v.Old {
		add("old", "show")
	}
	for name, f := range folds {
		if f == v.Fold {
			add("fold", name)
		}
	}
	if v.Open != nil {
		addList(add, "open", v.Open)
	}
	if v.Closed != nil {
		addList(add, "closed", v.Closed)
	}
	for name, i := range inners {
		if i == v.Inner {
			add("inner", name)
		}
	}
	if v.Focus != "" {
		add("focus", escapeValue(string(v.Focus)))
	}
	for name, a := range arounds {
		if a == v.Around {
			add("around", name)
		}
	}
	switch {
	case v.Steps == AllSteps:
		add("steps", "all")
	case v.Steps > 1:
		add("steps", strconv.Itoa(v.Steps))
	}
	if v.DimRest {
		add("rest", "dim")
	}
	return strings.Join(parts, "&")
}

// addList adds one parameter for each item of a list, or the parameter with
// the empty value for the empty list.
func addList[T ~string](add func(name, value string), name string, values []T) {
	if len(values) == 0 {
		add(name, "")
	}
	for _, v := range values {
		add(name, escapeValue(string(v)))
	}
}

// escapeValue escapes one value of a query, keeping the slashes and colons of
// concept IDs and group keys readable.
func escapeValue(v string) string { return escape(v, "/:") }

// ParseFlow parses the raw query of a flow page. canonical is false when the
// query is valid but not in the canonical form of its view; ok is false for an
// unknown name, a repeated name that is no list, or a value of the wrong
// syntax. Whether a phase, a group or the focused document exists is for the
// page to say. The form compares decoded values and ignores the order of the
// names, as a proxy may encode the query again or sort it: a query that names
// the canonical values in another encoding or order is canonical, so the
// redirect to the canonical URL never loops behind such a proxy.
func ParseFlow(raw string) (view FlowView, canonical, ok bool) {
	given, err := url.ParseQuery(raw)
	if err != nil {
		return FlowView{}, false, false
	}
	for name, values := range given {
		if !view.set(name, values) {
			return FlowView{}, false, false
		}
	}
	built, _ := url.ParseQuery(view.query())
	return view, maps.EqualFunc(given, built, slices.Equal), true
}

// set parses the decoded values of one parameter into the view: every item
// of a list, or the one value of any other parameter.
func (v *FlowView) set(name string, values []string) bool {
	var ok bool
	switch name {
	case "phases":
		v.Phases, ok = names[string](values, isName)
		return ok
	case "links":
		v.Links, ok = names[LinkFamily](values, func(f string) bool { return slices.Contains(LinkFamilies, LinkFamily(f)) })
		return ok
	case "open":
		v.Open, ok = names[string](values, isGroupKey)
		return ok
	case "closed":
		v.Closed, ok = names[string](values, isGroupKey)
		return ok
	}
	if len(values) != 1 {
		return false
	}
	value := values[0]
	switch name {
	case "old":
		v.Old, ok = true, value == "show"
	case "fold":
		v.Fold, ok = folds[value]
	case "inner":
		v.Inner, ok = inners[value]
	case "focus":
		v.Focus, ok = workflow.ConceptID(value), value != ""
	case "around":
		v.Around, ok = arounds[value]
	case "steps":
		v.Steps, ok = steps(value)
	case "rest":
		v.DimRest, ok = true, value == "dim"
	}
	return ok
}

// names parses the items of a list, each valid, or the one empty value of the
// empty list.
func names[T ~string](values []string, valid func(string) bool) ([]T, bool) {
	out := []T{}
	if len(values) == 1 && values[0] == "" {
		return out, true
	}
	for _, name := range values {
		if !valid(name) {
			return nil, false
		}
		out = append(out, T(name))
	}
	return out, true
}

// isName reports a name of lower case letters, digits and hyphens.
func isName(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

// isGroupKey reports a group key: the name of a column, a colon and the
// group, which may be the concept ID of a work package.
func isGroupKey(s string) bool {
	column, group, found := strings.Cut(s, ":")
	return found && isName(column) && group != ""
}

// steps parses "all" or a positive number.
func steps(value string) (int, bool) {
	if value == "all" {
		return AllSteps, true
	}
	n, err := strconv.Atoi(value)
	return n, err == nil && n > 0
}

// FlowAnchor is the element ID of the box of a document, a group or a seed
// in the drawing of the flow, which the fragment of a control link names.
func FlowAnchor(key string) string { return "flow-" + escapeValue(key) }

// FlowTwin is the element ID of the same box, or of the head of a column, in
// the drawing that the flow lays out for a wider window. No fragment names
// it: a link to the box names its FlowAnchor.
func FlowTwin(key string, width int) string {
	return "flow" + strconv.Itoa(width) + "-" + escapeValue(key)
}
