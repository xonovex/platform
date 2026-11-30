package screen

import (
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// shownWord says whether a phase, a family or a kind of document is shown.
func shownWord(shown bool) string {
	if shown {
		return "shown"
	}
	return "hidden"
}

// toggle is a control that shows or hides one thing of the view.
func toggle(title string, shown bool, href string) Control {
	action := "Show "
	if shown {
		action = "Hide "
	}
	return Control{Text: title, Name: title + ": " + shownWord(shown) + ". " + action + title + ".", Href: href, Current: shown}
}

// controls are the rows of links that change the view: the phases, the link
// families, the old documents and the links inside a phase, and the folding.
func (f flowBuilder) controls() []ControlRow {
	s := f.sel
	phases := ControlRow{Label: "Phases"}
	defaults := f.defaultColumns()
	focus, focused := s.focusColumn()
	for _, c := range snapshot.Columns {
		shown := slices.Contains(s.columns, c)
		if !shown && !slices.Contains(defaults, c) && !f.hasColumn(c) {
			continue
		}
		next := slices.DeleteFunc(slices.Clone(s.columns), func(x snapshot.Column) bool { return x == c })
		if !shown {
			next = append(next, c)
		}
		v := s.view
		v.Phases = []string{}
		for _, x := range next {
			v.Phases = append(v.Phases, string(x))
		}
		if sameColumns(next, defaults) {
			v.Phases = nil
		}
		if focused && c == focus {
			// The focused document keeps its column, so hiding the column
			// clears the focus.
			ctl := toggle(columnTitles[c], shown, f.b.controlURL(withoutFocus(v)))
			ctl.Name = columnTitles[c] + ": shown. Hide " + columnTitles[c] + " and clear the focus."
			phases.Options = append(phases.Options, ctl)
			continue
		}
		phases.Options = append(phases.Options, toggle(columnTitles[c], shown, f.b.controlURL(v)))
	}
	families := ControlRow{Label: "Links"}
	for _, family := range route.LinkFamilies {
		shown := slices.Contains(s.view.Families(), family)
		v := s.view
		v.Links = slices.DeleteFunc(slices.Clone(s.view.Families()), func(x route.LinkFamily) bool { return x == family })
		if !shown {
			v.Links = append(v.Links, family)
		}
		ctl := toggle(familyNames[family].name, shown, f.b.controlURL(v))
		ctl.Family = family
		families.Options = append(families.Options, ctl)
	}
	old := 0
	for _, it := range s.items {
		if it.doc.Old && !it.missing {
			old++
		}
	}
	withOld := s.view
	withOld.Old = !s.view.Old
	inner := s.view
	inner.Inner, inner.Focus = route.InnerDraw, s.view.Focus
	innerWord, innerAction := "counted", "Draw them."
	if s.view.DrawsInner() {
		inner.Inner, innerWord, innerAction = route.InnerCount, "drawn", "Count them."
	}
	show := ControlRow{Label: "Show"}
	// A bundle without old documents has nothing for the toggle to show,
	// unless the view names it.
	if old > 0 || s.view.Old {
		oldText := "Deprecated and corrected documents (" + itoa(old) + ")"
		show.Options = append(show.Options, Control{Text: oldText, Name: oldText + ": " + shownWord(s.view.Old) + ". " + map[bool]string{true: "Hide", false: "Show"}[s.view.Old] + " " + count(old, "deprecated or corrected document", "deprecated and corrected documents") + ".", Href: f.b.controlURL(withOld), Current: s.view.Old})
	}
	show.Options = append(show.Options, Control{Text: "Links inside a phase", Name: "Links inside a phase: " + innerWord + ". " + innerAction, Href: f.b.controlURL(inner), Current: s.view.DrawsInner()})
	byRule, unfolded, folded := s.view, s.view, s.view
	byRule.Fold, byRule.Open, byRule.Closed = route.FoldByRule, nil, nil
	unfolded.Fold, unfolded.Open, unfolded.Closed = route.FoldNone, nil, nil
	folded.Fold, folded.Open, folded.Closed = route.FoldAll, nil, nil
	all, _ := selectView(f.b, unfolded)
	sizes := count(len(all.boxes), "box", "boxes") + ", " + count(len(all.drawnLines()), "line", "lines")
	folding := ControlRow{Label: "Folding", Choice: true, Note: "Unfold all draws " + sizes + ".", Options: []Control{
		{Text: "Default", Name: "Fold by the default rule", Href: f.b.controlURL(byRule), Current: s.view.Fold == route.FoldByRule && s.view.Open == nil && s.view.Closed == nil},
		{Text: "Unfold all", Name: "Unfold all: " + sizes + ". Unfold every group.", Href: f.b.controlURL(unfolded), Current: s.view.Fold == route.FoldNone && s.view.Closed == nil},
		{Text: "Fold all", Name: "Fold all groups", Href: f.b.controlURL(folded), Current: s.view.Fold == route.FoldAll && s.view.Open == nil},
	}}
	return []ControlRow{phases, families, show, folding}
}

// changes says how the view differs from the default view, one phrase for
// each thing that the controls changed, with the link back to the default
// view. For the default view it names what the controls change and has no
// link.
func (f flowBuilder) changes() (string, *Value) {
	s := f.sel
	var out []string
	defaults := f.defaultColumns()
	hidden, added := 0, 0
	for _, c := range snapshot.Columns {
		switch shown, usual := slices.Contains(s.columns, c), slices.Contains(defaults, c); {
		case usual && !shown:
			hidden++
		case shown && !usual:
			added++
		}
	}
	if hidden > 0 {
		out = append(out, count(hidden, "phase hidden", "phases hidden"))
	}
	if added > 0 {
		out = append(out, count(added, "phase added", "phases added"))
	}
	for _, family := range route.LinkFamilies {
		shown := slices.Contains(s.view.Families(), family)
		if shown != slices.Contains(route.DefaultLinks, family) {
			out = append(out, familyNames[family].name+" "+shownWord(shown))
		}
	}
	if s.view.Old {
		out = append(out, "deprecated and corrected documents shown")
	}
	if s.view.Inner != route.InnerByFocus {
		out = append(out, "links inside a phase "+map[bool]string{true: "drawn", false: "counted"}[s.view.DrawsInner()])
	}
	switch {
	case s.view.Fold == route.FoldAll:
		out = append(out, "every group folded")
	case s.view.Fold == route.FoldNone:
		out = append(out, "every group unfolded")
	case len(s.view.Open) > 0 || len(s.view.Closed) > 0:
		out = append(out, "folding changed")
	}
	if len(out) == 0 {
		return "Phases, links, documents and folding", nil
	}
	sentence := strings.Join(out, ", ")
	reset := link("Reset the view", f.b.flowURL(route.FlowView{}, ""))
	return strings.ToUpper(sentence[:1]) + sentence[1:], &reset
}

// defaultColumns are the columns that the view shows without its phases.
func (f flowBuilder) defaultColumns() []snapshot.Column {
	s := *f.sel
	s.view.Phases = nil
	return s.shownColumns()
}

// hasColumn reports whether the flow has a document or a seed in the column.
func (f flowBuilder) hasColumn(c snapshot.Column) bool {
	return slices.ContainsFunc(f.sel.items, func(it flowItem) bool { return it.doc.Column == c })
}

// sameColumns reports whether two lists hold the same columns.
func sameColumns(a, b []snapshot.Column) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(c snapshot.Column) bool { return !slices.Contains(b, c) })
}

// focus is the panel of a focus view.
func (f flowBuilder) focus() *FlowFocus {
	s := f.sel
	key := string(s.view.Focus)
	box := f.boxes[s.boxOf[key]]
	var parts []string
	if s.view.Around != route.AroundDown {
		parts = append(parts, itoa(len(s.upstream))+" upstream")
	}
	if s.view.Around != route.AroundUp {
		parts = append(parts, itoa(len(s.downstream))+" downstream")
	}
	off := len(s.visible) - len(s.path)
	if s.view.DimRest {
		parts = append(parts, itoa(off)+" dimmed")
	} else {
		parts = append(parts, itoa(off)+" hidden")
	}
	out := &FlowFocus{Box: box, Page: link("Open the document", box.Href), Counts: strings.Join(parts, ", ")}
	for _, side := range []struct {
		title string
		keys  map[string]bool
	}{{"Leads to it", s.upstream}, {"Follows from it", s.downstream}} {
		var boxes []FlowBox
		for i, b := range s.boxes {
			if side.keys[b.key] {
				boxes = append(boxes, f.boxes[i])
			}
		}
		if len(boxes) > 0 {
			out.Sides = append(out.Sides, FlowSide{Title: side.title, Boxes: boxes})
		}
	}
	around, steps, rest := ControlRow{Label: "Around", Choice: true}, ControlRow{Label: "Steps", Choice: true}, ControlRow{Label: "Rest", Choice: true}
	for _, a := range []struct {
		around route.Around
		text   string
	}{{route.AroundBoth, "Both ways"}, {route.AroundUp, "Upstream"}, {route.AroundDown, "Downstream"}} {
		v := s.view
		v.Around = a.around
		around.Options = append(around.Options, Control{Text: a.text, Href: f.b.flowURL(v, key), Current: s.view.Around == a.around})
	}
	for _, n := range []struct {
		steps int
		text  string
	}{{1, "1 step"}, {2, "2 steps"}, {route.AllSteps, "All steps"}} {
		v := s.view
		v.Steps = n.steps
		steps.Options = append(steps.Options, Control{Text: n.text, Href: f.b.flowURL(v, key), Current: s.view.StepCount() == n.steps})
	}
	for _, r := range []struct {
		dim  bool
		text string
	}{{false, "Hidden"}, {true, "Dimmed"}} {
		v := s.view
		v.DimRest = r.dim
		rest.Options = append(rest.Options, Control{Text: r.text, Href: f.b.flowURL(v, key), Current: s.view.DimRest == r.dim})
	}
	out.Options = []ControlRow{around, steps, rest}
	out.Clear = link("Clear the focus", f.b.flowURL(withoutFocus(s.view), key))
	return out
}

// hidden says what the view hides, with a link that shows each part: the old
// documents, the phases with documents that the view leaves out, and the
// documents off the path of a focus.
func (f flowBuilder) hidden() []Value {
	s := f.sel
	var things []string
	var actions []Value
	single := false
	if s.hiddenOld > 0 {
		v := s.view
		v.Old = true
		things = append(things, count(s.hiddenOld, "deprecated or corrected document", "deprecated and corrected documents"))
		single = s.hiddenOld == 1
		actions = append(actions, link("Show the deprecated and corrected documents.", f.b.controlURL(v)))
	}
	for _, c := range f.defaultColumns() {
		if slices.Contains(s.columns, c) {
			continue
		}
		v := s.view
		v.Phases = append(slices.Clone(s.view.Phases), string(c))
		things = append(things, "the "+columnTitles[c]+" phase")
		single = true
		actions = append(actions, link("Show "+columnTitles[c]+".", f.b.controlURL(v)))
	}
	if s.view.Focus != "" && !s.view.DimRest {
		if off := len(s.visible) - len(s.path); off > 0 {
			v := s.view
			v.DimRest = true
			things = append(things, count(off, "document off the path", "documents off the path"))
			single = off == 1
			actions = append(actions, link("Show the rest dimmed.", f.b.flowURL(v, string(s.view.Focus))))
		}
	}
	if s.view.Focus != "" && s.view.StepCount() != route.AllSteps {
		v := s.view
		v.Steps = s.view.StepCount() + 1
		actions = append(actions, link("Show "+itoa(v.Steps)+" steps.", f.b.flowURL(v, string(s.view.Focus))))
	}
	if len(things) == 0 {
		return nil
	}
	verb := " are hidden."
	if len(things) == 1 && single {
		verb = " is hidden."
	}
	sentence := joinAnd(things) + verb
	out := []Value{text(strings.ToUpper(sentence[:1]) + sentence[1:])}
	for _, a := range actions {
		out = append(out, text(" "), a)
	}
	return out
}
