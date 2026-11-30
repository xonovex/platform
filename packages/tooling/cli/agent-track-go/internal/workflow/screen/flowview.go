package screen

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// foldAbove is the most documents that a column shows one by one before it
// folds its groups: about one screen height of boxes.
const foldAbove = 8

// linkFamily gives each kind of link its family. A part-of link has none: it
// forms the cluster of the work package.
var linkFamily = map[trace.LinkKind]route.LinkFamily{
	trace.Cites:        route.FeedLinks,
	trace.Corrects:     route.FeedLinks,
	trace.Answers:      route.FeedLinks,
	trace.Reviews:      route.FeedLinks,
	trace.ClosesOut:    route.FeedLinks,
	trace.Seeds:        route.FeedLinks,
	trace.Applies:      route.ApplyLinks,
	trace.WaitsOn:      route.ApplyLinks,
	trace.Accepts:      route.ApplyLinks,
	trace.UsedInCode:   route.ApplyLinks,
	trace.Explains:     route.ApplyLinks,
	trace.Implements:   route.ChainLinks,
	trace.Validates:    route.ChainLinks,
	trace.Delivers:     route.ChainLinks,
	trace.CitesVerdict: route.ChainLinks,
	trace.DependsOn:    route.OrderLinks,
	trace.Supersedes:   route.OrderLinks,
	trace.Revises:      route.RevisionLinks,
}

// groupedColumns are the columns whose documents fold into groups by their
// own count. The notes, verdicts and deliveries follow the group of their
// work item.
var groupedColumns = map[snapshot.Column]bool{
	snapshot.ResearchColumn:  true,
	snapshot.DecisionsColumn: true,
	snapshot.CritiquesColumn: true,
	snapshot.WorkColumn:      true,
}

// chainColumns are the columns of the work chain of a work item.
var chainColumns = map[snapshot.Column]bool{
	snapshot.ImplementationColumn: true,
	snapshot.VerdictsColumn:       true,
	snapshot.DeliveriesColumn:     true,
}

// flowItem is one document, follow-up seed or missing document of the flow,
// named by its key: the concept ID, or seeds:<number> for a seed.
type flowItem struct {
	key     string
	doc     snapshot.FlowDocument
	seed    int
	missing bool
}

// FocusRole is the place of a box in a focus view: the focused document, a
// document on its path, or the rest; empty in a view without a focus.
type FocusRole string

// The roles of a box in a focus view.
const (
	FocusNone FocusRole = ""
	FocusSelf FocusRole = "self"
	FocusPath FocusRole = "path"
	FocusRest FocusRole = "rest"
)

// selBox is one box of a view: a document, a seed, a missing document or a
// folded group, with the keys of the items it holds.
type selBox struct {
	key    string
	column snapshot.Column
	group  string
	items  []string
	role   FocusRole
	inner  int
}

// selLine is one line of a view: the links that lead from one box to another
// in one family. inside marks the links between two boxes of one column that
// the view counts on the upstream box instead of drawing them.
type selLine struct {
	from, to int
	family   route.LinkFamily
	links    []trace.Link
	onPath   bool
	rest     bool
	inside   bool
}

// selection is what one view of the flow shows: the view with the focus that
// applies, the shown columns, the items, the boxes and the lines, and what the
// page says about them.
type selection struct {
	view       route.FlowView
	items      []flowItem
	byKey      map[string]int
	columns    []snapshot.Column
	visible    map[string]bool
	path       map[string]bool
	upstream   map[string]bool
	downstream map[string]bool
	boxes      []selBox
	boxOf      map[string]int
	lines      []selLine
	counts     map[snapshot.Column]int
	byRule     bool
	unknown    workflow.ConceptID
	notFlow    bool
	hiddenOld  int
}

// itemsOf lists the documents of the flow, then the seeds, then a missing
// document for each end of a link that names no document of the bundle.
func itemsOf(v *snapshot.View, known map[workflow.ConceptID]bool) []flowItem {
	var out []flowItem
	seen := map[string]bool{}
	for _, d := range v.Flow.Documents {
		out = append(out, flowItem{key: string(d.ID), doc: d})
		seen[string(d.ID)] = true
	}
	for i := range v.Flow.Seeds {
		key := seedKey(i)
		out = append(out, flowItem{key: key, doc: snapshot.FlowDocument{Column: snapshot.SeedsColumn}, seed: i + 1})
		seen[key] = true
	}
	for _, l := range v.Trace.Links {
		for _, id := range []workflow.ConceptID{l.From, l.To} {
			column, inFlow := columnOfID(id)
			if id == "" || known[id] || seen[string(id)] || !inFlow {
				continue
			}
			out = append(out, flowItem{key: string(id), doc: snapshot.FlowDocument{ID: id, Column: column}, missing: true})
			seen[string(id)] = true
		}
	}
	return out
}

func seedKey(i int) string { return "seeds:" + strconv.Itoa(i+1) }

// columnOfID is the column of a document that the bundle does not hold, by
// the directory of its concept ID. No link names a close-out that the bundle
// lacks, since only the close-out itself records its links.
func columnOfID(id workflow.ConceptID) (snapshot.Column, bool) {
	if id == "plan" {
		return snapshot.PlanColumn, true
	}
	top, _, _ := strings.Cut(string(id), "/")
	c := snapshot.Column(top)
	return c, groupedColumns[c] || chainColumns[c]
}

// linkEnds are the keys of the items a link leads from and to.
func linkEnds(l trace.Link) (string, string) {
	if l.Kind == trace.Seeds {
		return string(l.From), seedKey(l.Seed)
	}
	return string(l.From), string(l.To)
}

// selectView applies a view to the flow of a bundle. ok is false for a phase
// or a group key whose column the flow does not have.
func selectView(b *bundle, view route.FlowView) (selection, bool) {
	v := b.View
	known := map[workflow.ConceptID]bool{}
	for id := range b.documents {
		known[id] = true
	}
	s := selection{view: view, items: itemsOf(v, known), byKey: map[string]int{}, visible: map[string]bool{}, boxOf: map[string]int{}}
	for i, it := range s.items {
		s.byKey[it.key] = i
	}
	for _, p := range view.Phases {
		if !slices.Contains(snapshot.Columns, snapshot.Column(p)) {
			return selection{}, false
		}
	}
	for _, key := range slices.Concat(view.Open, view.Closed) {
		column, _, _ := strings.Cut(key, ":")
		if !groupedColumns[snapshot.Column(column)] {
			return selection{}, false
		}
	}
	if f := view.Focus; f != "" {
		if _, inFlow := s.byKey[string(f)]; !inFlow || s.items[s.byKey[string(f)]].missing {
			s.unknown, s.notFlow = f, known[f]
			s.view.Focus = ""
		}
	}
	s.columns = s.shownColumns()
	shown := map[snapshot.Column]bool{}
	for _, c := range s.columns {
		shown[c] = true
	}
	for _, it := range s.items {
		switch {
		case !shown[it.doc.Column]:
		case it.doc.Old && !s.view.Old && it.key != string(s.view.Focus):
			s.hiddenOld++
		default:
			s.visible[it.key] = true
		}
	}
	drawn := s.visible
	if s.view.Focus != "" {
		s.reach(v.Trace.Links)
		if !s.view.DimRest {
			drawn = s.path
		}
	}
	s.place(drawn)
	s.connect(v.Trace.Links)
	return s, true
}

// shownColumns are the columns that the view names, or every column with a
// document that the view shows, in the order of the flow. The column of the
// focused document is always shown.
func (s *selection) shownColumns() []snapshot.Column {
	var out []snapshot.Column
	focus, focused := s.focusColumn()
	for _, c := range snapshot.Columns {
		if s.view.Phases != nil {
			if slices.Contains(s.view.Phases, string(c)) || focused && c == focus {
				out = append(out, c)
			}
			continue
		}
		for _, it := range s.items {
			if it.doc.Column == c && (!it.doc.Old || s.view.Old || it.key == string(s.view.Focus)) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// focusColumn is the column of the focused document, if the view has one.
func (s *selection) focusColumn() (snapshot.Column, bool) {
	if s.view.Focus == "" {
		return "", false
	}
	return s.items[s.byKey[string(s.view.Focus)]].doc.Column, true
}

// withoutFocus is the view without its focus and the options of the path.
func withoutFocus(v route.FlowView) route.FlowView {
	v.Focus, v.Around, v.Steps, v.DimRest = "", route.AroundBoth, 0, false
	return v
}

// chainKinds are the links of the work chain, which a focus path takes
// without counting a step.
var chainKinds = map[trace.LinkKind]bool{trace.Implements: true, trace.Validates: true, trace.Delivers: true, trace.CitesVerdict: true}

// reach finds the path of the focused document: the documents upstream,
// downstream or both within the steps of the view over the links of the
// shown families, each work item on it with its work chain.
func (s *selection) reach(links []trace.Link) {
	families := s.view.Families()
	type arc struct {
		to   string
		free bool
	}
	up, down := map[string][]arc{}, map[string][]arc{}
	for _, l := range links {
		from, to := linkEnds(l)
		family, drawn := linkFamily[l.Kind]
		if !drawn || !slices.Contains(families, family) || !s.visible[from] || !s.visible[to] {
			continue
		}
		down[from] = append(down[from], arc{to, chainKinds[l.Kind]})
		up[to] = append(up[to], arc{from, chainKinds[l.Kind]})
	}
	focus := string(s.view.Focus)
	limit := s.view.StepCount()
	search := func(arcs map[string][]arc) map[string]bool {
		dist := map[string]int{focus: 0}
		queue := []string{focus}
		for len(queue) > 0 {
			at := queue[0]
			queue = queue[1:]
			for _, a := range arcs[at] {
				d := dist[at]
				if !a.free {
					d++
				}
				if seen, found := dist[a.to]; found && seen <= d || limit != route.AllSteps && d > limit {
					continue
				}
				dist[a.to] = d
				if a.free {
					queue = append([]string{a.to}, queue...)
				} else {
					queue = append(queue, a.to)
				}
			}
		}
		delete(dist, focus)
		out := map[string]bool{}
		for k := range dist {
			out[k] = true
		}
		return out
	}
	ups, downs := map[string]bool{}, map[string]bool{}
	if s.view.Around != route.AroundDown {
		ups = search(up)
	}
	if s.view.Around != route.AroundUp {
		downs = search(down)
	}
	for k := range downs {
		if ups[k] {
			delete(downs, k)
		}
	}
	// The work chain of a work item counts on the side of its work item.
	if slices.Contains(families, route.ChainLinks) {
		for _, it := range s.items {
			work := string(it.doc.Work)
			switch {
			case !chainColumns[it.doc.Column] || !s.visible[it.key] || ups[it.key] || downs[it.key] || it.key == focus:
			case ups[work]:
				ups[it.key] = true
			case downs[work] || work == focus:
				downs[it.key] = true
			}
		}
	}
	s.path = map[string]bool{focus: true}
	for k := range ups {
		s.path[k] = true
	}
	for k := range downs {
		s.path[k] = true
	}
	s.upstream, s.downstream = ups, downs
}

// groupKey is the key of a group of a column.
func groupKey(c snapshot.Column, group string) string { return string(c) + ":" + group }

// foldKey is the group key that folds and unfolds a group: that of the group
// of the work items for the notes, verdicts and deliveries, which fold with
// their work items.
func foldKey(c snapshot.Column, group string) string {
	if chainColumns[c] {
		c = snapshot.WorkColumn
	}
	return groupKey(c, group)
}

// folds reports whether a view folds the group of a column, given the number
// of documents that each column draws and the columns it shows. Only the
// columns with groups have a group name.
func folds(view route.FlowView, c snapshot.Column, group string, counts map[snapshot.Column]int, columns []snapshot.Column) bool {
	if group == "" {
		return false
	}
	key := foldKey(c, group)
	switch {
	case slices.Contains(view.Open, key):
		return false
	case slices.Contains(view.Closed, key):
		return true
	case view.Fold == route.FoldAll:
		return true
	case view.Fold == route.FoldNone:
		return false
	}
	return ruleFolds(c, counts, columns)
}

// ruleFolds reports whether the folding rule folds the groups of a column:
// those of the work column for the notes, verdicts and deliveries while the
// view shows the work column.
func ruleFolds(c snapshot.Column, counts map[snapshot.Column]int, columns []snapshot.Column) bool {
	n := counts[c]
	if chainColumns[c] && slices.Contains(columns, snapshot.WorkColumn) {
		n = counts[snapshot.WorkColumn]
	}
	return n > foldAbove
}

// toggled is a view with a group folded or unfolded, with a key in Open or
// Closed only where the view does not give the fold without it.
func (s *selection) toggled(v route.FlowView, c snapshot.Column, group string, open bool) route.FlowView {
	key := foldKey(c, group)
	v.Open, v.Closed = without(v.Open, key), without(v.Closed, key)
	if folds(v, c, group, s.counts, s.columns) == open {
		if open {
			v.Open = append(v.Open, key)
		} else {
			v.Closed = append(v.Closed, key)
		}
	}
	return v
}

// without returns the keys of the list but one.
func without(list []string, key string) []string {
	var out []string
	for _, k := range list {
		if k != key {
			out = append(out, k)
		}
	}
	return out
}

// place gives each drawn item its box: its own, or the box of its folded
// group of two documents or more. A document on the path of a focus keeps
// its own box. The boxes follow the order of the columns, and inside the work
// column each package with its file first.
func (s *selection) place(drawn map[string]bool) {
	counts := map[snapshot.Column]int{}
	var order []int
	for i, it := range s.items {
		if drawn[it.key] {
			counts[it.doc.Column]++
			order = append(order, i)
		}
	}
	s.counts = counts
	rank := map[string]int{}
	for _, i := range order {
		it := s.items[i]
		if _, seen := rank[it.doc.Group]; !seen && it.doc.Column == snapshot.WorkColumn {
			rank[it.doc.Group] = len(rank)
		}
	}
	// Each work package comes together with its file first; every other
	// column keeps the order of the flow.
	slices.SortStableFunc(order, func(a, b int) int {
		x, y := s.items[a], s.items[b]
		by := cmp.Compare(slices.Index(snapshot.Columns, x.doc.Column), slices.Index(snapshot.Columns, y.doc.Column))
		if by != 0 || x.doc.Column != snapshot.WorkColumn {
			return by
		}
		return cmp.Or(cmp.Compare(rank[x.doc.Group], rank[y.doc.Group]), cmp.Compare(boolRank(x.key != x.doc.Group), boolRank(y.key != y.doc.Group)))
	})
	members := map[string]int{}
	for _, i := range order {
		it := s.items[i]
		if !s.path[it.key] {
			members[groupKey(it.doc.Column, it.doc.Group)]++
		}
	}
	for _, i := range order {
		it := s.items[i]
		key, group := it.key, ""
		g := groupKey(it.doc.Column, it.doc.Group)
		if !s.path[it.key] && folds(s.view, it.doc.Column, it.doc.Group, counts, s.columns) && members[g] > 1 {
			key, group = g, it.doc.Group
			s.byRule = s.byRule || s.view.Fold == route.FoldByRule && !slices.Contains(s.view.Closed, foldKey(it.doc.Column, it.doc.Group)) && ruleFolds(it.doc.Column, counts, s.columns)
		}
		at, exists := s.boxOf[key]
		if !exists {
			at = len(s.boxes)
			s.boxes = append(s.boxes, selBox{key: key, column: it.doc.Column, group: group, role: s.role(it.key, group != "")})
			s.boxOf[key] = at
		}
		s.boxes[at].items = append(s.boxes[at].items, it.key)
		s.boxOf[it.key] = at
	}
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// role is the role of the box of an item in a focus view; a group box holds
// the rest only.
func (s *selection) role(key string, group bool) FocusRole {
	switch {
	case s.view.Focus == "":
		return FocusNone
	case group || !s.path[key]:
		return FocusRest
	case key == string(s.view.Focus):
		return FocusSelf
	}
	return FocusPath
}

// connect turns the links of the shown families between drawn items into the
// lines of the view: a link inside one box counts on it, a link between two
// boxes of one column counts on its upstream box unless the view draws the
// links inside a column, and every other link joins the line of its two
// boxes and its family.
func (s *selection) connect(links []trace.Link) {
	families := s.view.Families()
	draw := s.view.DrawsInner()
	type lineKey struct {
		from, to int
		family   route.LinkFamily
	}
	index := map[lineKey]int{}
	for _, l := range links {
		from, to := linkEnds(l)
		family, drawn := linkFamily[l.Kind]
		fb, fromDrawn := s.boxOf[from]
		tb, toDrawn := s.boxOf[to]
		if !drawn || !slices.Contains(families, family) || !fromDrawn || !toDrawn {
			continue
		}
		if fb == tb {
			s.boxes[fb].inner++
			continue
		}
		inside := s.boxes[fb].column == s.boxes[tb].column && !draw
		if inside {
			s.boxes[fb].inner++
		}
		k := lineKey{fb, tb, family}
		at, seen := index[k]
		if !seen {
			at = len(s.lines)
			index[k] = at
			s.lines = append(s.lines, selLine{from: fb, to: tb, family: family, inside: inside, onPath: true})
		}
		line := &s.lines[at]
		line.links = append(line.links, l)
		line.onPath = line.onPath && s.view.Focus != "" && s.path[from] && s.path[to]
		line.rest = s.view.Focus != "" && !line.onPath
	}
	slices.SortFunc(s.lines, func(a, b selLine) int {
		return cmp.Or(cmp.Compare(a.from, b.from), cmp.Compare(a.to, b.to), cmp.Compare(slices.Index(route.LinkFamilies, a.family), slices.Index(route.LinkFamilies, b.family)))
	})
}

// drawnLines are the lines that the drawing shows.
func (s *selection) drawnLines() []int {
	var out []int
	for i, l := range s.lines {
		if !l.inside {
			out = append(out, i)
		}
	}
	return out
}
