package screen

import (
	"cmp"
	"reflect"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// groupTitles name the groups of the columns that have fixed groups.
var groupTitles = map[string]string{
	"research:" + snapshot.GroupCurrent:     "Current research",
	"research:" + snapshot.GroupCorrected:   "Corrected research",
	"research:" + snapshot.GroupDeprecated:  "Deprecated research",
	"decisions:" + snapshot.GroupSettled:    "Settled decisions",
	"decisions:" + snapshot.GroupNeedsYou:   "Decisions that need you",
	"decisions:" + snapshot.GroupPaused:     "Paused decisions",
	"decisions:" + snapshot.GroupDeprecated: "Deprecated decisions",
	"critiques:" + snapshot.GroupOpen:       "Critiques with open findings",
	"critiques:" + snapshot.GroupSettled:    "Settled critiques",
	"critiques:" + snapshot.GroupDeprecated: "Deprecated critiques",
	"work:" + snapshot.GroupNone:            "Work items without a package",
	"work:" + snapshot.GroupDeprecated:      "Deprecated work items",
}

// chainTitles name the documents of a column of the work chain in the title
// of a group.
var chainTitles = map[snapshot.Column]string{
	snapshot.ImplementationColumn: "Notes",
	snapshot.VerdictsColumn:       "Verdicts",
	snapshot.DeliveriesColumn:     "Deliveries",
}

// columnKinds are the kinds of documents that the title of a column gives,
// so a box of that column shows no eyebrow for them.
var columnKinds = map[snapshot.Column]string{
	snapshot.ResearchColumn:       "Research",
	snapshot.DecisionsColumn:      "Decision",
	snapshot.PlanColumn:           "Plan",
	snapshot.CritiquesColumn:      "Critique",
	snapshot.WorkColumn:           "Work item",
	snapshot.ImplementationColumn: "Implementation notes",
	snapshot.VerdictsColumn:       "Verdict",
	snapshot.CloseOutColumn:       "Close-out record",
	snapshot.SeedsColumn:          "Follow-up seed",
}

// box builds the box at an index of the selection.
func (f flowBuilder) box(i int) FlowBox {
	sb := f.sel.boxes[i]
	out := FlowBox{Key: sb.key, Anchor: route.FlowAnchor(sb.key), Kind: GroupBox, Focus: sb.role}
	action := ""
	if sb.group == "" {
		it := f.item(sb.key)
		out.Eyebrow, out.Title, out.Href, out.State = f.content(it)
		if out.Eyebrow != columnKinds[sb.column] {
			out.Label = out.Eyebrow
		}
		out.Old = it.doc.Old || it.missing
		switch {
		case it.missing:
			out.Kind = MissingBox
		case it.seed > 0:
			out.Kind = SeedBox
			out.Action, action = out.Href, " Open the close-out record."
		case sb.role == FocusSelf:
			out.Kind = DocumentBox
			out.Action, action = out.Href, " Open the document."
		default:
			out.Kind = DocumentBox
			at := f.sel.view
			at.Focus = workflow.ConceptID(sb.key)
			out.FocusAt = f.b.flowURL(at, sb.key)
			out.Action, out.Stays, action = out.FocusAt, true, " Focus on the document."
		}
		if sb.role == FocusSelf {
			out.Eyebrow = "Focus: " + out.Eyebrow
			out.Label = "Focus"
		}
	} else {
		out.Eyebrow, out.Label, out.Title, out.State, out.Shares, out.Old = f.group(sb)
		out.Href = f.b.flowURL(f.sel.toggled(f.sel.view, sb.column, sb.group, true), sb.items[0])
		out.Action, out.Stays, action = out.Href, true, " Unfold the group."
	}
	out.Tone = urgent(out.State)
	out.Name = out.Eyebrow + ": " + out.Title + ". " + stateText(out.State) + "."
	if note := innerWords(sb.inner); note != "" {
		out.Name += " " + note + "."
	}
	out.Name += action
	return out
}

// group is the eyebrow, the label that the drawing shows for it, the title,
// the counts by word, the shares of the bar and the old flag of a folded
// group: old when every document of it is.
func (f flowBuilder) group(sb selBox) (eyebrow, label, title string, state []Value, shares []FlowShare, old bool) {
	tally := map[string]int{}
	var words []Value
	work := map[workflow.ConceptID]bool{}
	old = true
	// The file of a work package names the group and is not one of its
	// work items, so it is left out of the counts.
	pack := false
	members := 0
	for _, key := range sb.items {
		it := f.item(key)
		if sb.column == snapshot.WorkColumn && string(it.doc.ID) == sb.group {
			pack = true
			old = old && it.doc.Old
			continue
		}
		members++
		_, _, _, st := f.content(it)
		if tally[st[0].Text] == 0 {
			words = append(words, st[0])
		}
		tally[st[0].Text]++
		work[it.doc.Work] = true
		old = old && it.doc.Old
	}
	slices.SortStableFunc(words, func(a, b Value) int { return toneRank[a.Tone] - toneRank[b.Tone] })
	for _, w := range words {
		state = append(state, word(itoa(tally[w.Text])+" "+w.Text, w.Tone))
		shares = append(shares, FlowShare{Tone: w.Tone, Count: tally[w.Text]})
	}
	noun, found := groupNouns[sb.column]
	if !found {
		noun = [2]string{"document", "documents"}
	}
	label = count(members, noun[0], noun[1])
	eyebrow = "Group of " + label
	if pack {
		eyebrow, label = "Work package", "Work package"
	}
	title, fixed := groupTitles[groupKey(sb.column, sb.group)]
	switch {
	case chainColumns[sb.column]:
		title = chainTitles[sb.column] + " of " + count(len(work), "work item", "work items")
	case !fixed:
		title = f.b.documents[workflow.ConceptID(sb.group)].meta.Header.Title
	}
	return eyebrow, label, title, state, shares, old
}

// urgent is the most urgent tone of the words, neutral for none.
func urgent(words []Value) Tone {
	var out Tone
	for _, w := range words {
		if w.Tone != "" && (out == "" || toneRank[w.Tone] < toneRank[out]) {
			out = w.Tone
		}
	}
	return cmp.Or(out, Neutral)
}

// stateText joins the words of a box into one line.
func stateText(words []Value) string {
	texts := make([]string, len(words))
	for i, w := range words {
		texts[i] = w.Text
	}
	return strings.Join(texts, ", ")
}

// innerWords count the links inside a column that a box stands for.
func innerWords(n int) string {
	if n == 0 {
		return ""
	}
	return count(n, "link in this phase", "links in this phase")
}

// bands are the columns of the view that hold a box, in the order of the
// flow.
func (f flowBuilder) bands() []snapshot.Column {
	var out []snapshot.Column
	for _, c := range f.sel.columns {
		for _, b := range f.sel.boxes {
			if b.column == c {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// graph lays out the boxes and the drawn lines of the view in bands, one for
// each column, with the unfolded work packages as clusters: one compact sheet
// for each width of flowWidths, and one sheet for the widths that give the
// same layout.
func (f flowBuilder) graph() FlowGraph {
	out := FlowGraph{Caption: "Flow of the documents", Head: flowHead, MarkRadius: flowMark}
	if len(f.boxes) == 0 {
		return out
	}
	s := f.sel
	columns := f.bands()
	nodes := make([]graph.Node, len(f.boxes))
	band := make([]int, len(f.boxes))
	for i, b := range f.boxes {
		nodes[i] = graph.Node{Eyebrow: b.Label, Title: b.Title, Status: stateText(b.State), Bar: len(b.Shares) > 0}
		band[i] = slices.Index(columns, s.boxes[i].column)
	}
	drawn := s.drawnLines()
	edges := make([]graph.Edge, len(drawn))
	for i, at := range drawn {
		edges[i] = graph.Edge{From: s.lines[at].from, To: s.lines[at].to}
	}
	clusters, folds := f.clusters()
	var last graph.Layout
	for _, width := range flowWidths {
		lay := graph.Lay(nodes, edges, graph.Options{Direction: graph.LeftToRight, Band: band, Clusters: clusters, Compact: true, Fit: width, BoxWidth: flowBoxWidth, MinBoxWidth: flowMinBoxWidth, LayerGap: flowLayerGap, MinLayerGap: flowMinLayerGap, NodeGap: flowNodeGap})
		fits := lay.Width <= width
		if n := len(out.Sheets); n > 0 && out.Sheets[n-1].Fits == fits && reflect.DeepEqual(lay, last) {
			out.Sheets[n-1].Widths = append(out.Sheets[n-1].Widths, width)
			continue
		}
		last = lay
		out.Sheets = append(out.Sheets, f.sheet(lay, width, fits, columns, folds))
	}
	return out
}

// sheet is the drawing in one layout, for the least of the widths that show
// it. The boxes and the column heads of the sheet of the least width have
// the element IDs that the links of the pages name; those of every other
// sheet have IDs of their own.
func (f flowBuilder) sheet(lay graph.Layout, width int, fits bool, columns []snapshot.Column, folds []Control) FlowSheet {
	s := f.sel
	anchor := route.FlowAnchor
	if width != flowWidths[0] {
		anchor = func(key string) string { return route.FlowTwin(key, width) }
	}
	out := FlowSheet{Widths: []int{width}, Fits: fits, FontSize: lay.FontSize, Width: lay.Width, Height: lay.Height}
	for i, c := range columns {
		n := 0
		for _, b := range s.boxes {
			if b.column == c {
				n += len(b.items)
			}
		}
		head := f.band(c, n, lay.Bands[i], lay.FontSize, i%2 == 1)
		head.Anchor = anchor("column:" + string(c))
		out.Bands = append(out.Bands, head)
	}
	for i, frame := range lay.Clusters {
		out.Clusters = append(out.Clusters, FlowCluster{Title: folds[i].Text, Fold: folds[i], Box: frame, Target: graph.Box{X: frame.X, Y: frame.Y, Width: frame.Width, Height: graph.ClusterTop}})
	}
	out.Boxes = slices.Clone(f.boxes)
	for i := range out.Boxes {
		b := &out.Boxes[i]
		b.Layout = lay.Boxes[i]
		if b.Anchor = anchor(b.Key); b.Anchor != f.boxes[i].Anchor {
			b.Twin = f.boxes[i].Anchor
		}
		if b.Kind == GroupBox {
			*b = stacked(*b)
		}
	}
	for i, at := range s.drawnLines() {
		l := s.lines[at]
		line := f.line(l)
		line.FromAt, line.ToAt = out.Boxes[l.from].Anchor, out.Boxes[l.to].Anchor
		line.Route = lay.Routes[i]
		out.Lines = append(out.Lines, line)
	}
	return out
}

// band is one column of the drawing over the span of its band, with the
// number of its documents: the title wraps beside the fold link, in the font
// size of the drawing.
func (f flowBuilder) band(c snapshot.Column, documents int, span graph.Span, size int, alternate bool) FlowBand {
	out := FlowBand{Column: c, Title: columnTitles[c], Count: documents, X: span.Start, Width: span.Size, Alternate: alternate}
	room := span.Size - 2*flowTitleInset
	if out.Fold, out.Unfolds = f.columnFold(c); out.Fold != nil {
		room -= flowTarget
		out.Target = graph.Box{X: span.Start + span.Size - flowTarget - flowTargetInset, Y: flowTargetInset, Width: flowTarget, Height: flowTarget}
		out.FoldAt = graph.Point{X: out.Target.X + flowTarget/2, Y: out.Target.Y + flowTarget/2}
	}
	for i, line := range bandTitle(out.Title, itoa(documents), room, size) {
		out.Lines = append(out.Lines, graph.Line{Text: line, At: graph.Point{X: span.Start + flowTitleInset, Y: flowTitleLine + i*flowTitleStep}})
	}
	return out
}

// bandTitle is the lines of the title of a column, two at most, without the
// count that follows the last one. A count that does not fit after a title
// of two words or more takes the last word down with it, so that it does not
// stand alone on its line.
func bandTitle(title, count string, room, size int) []string {
	lines := graph.Wrap(title+" "+count, room, 2, size)
	last := len(lines) - 1
	if at := strings.LastIndex(title, " "); at >= 0 && lines[last] == count {
		return []string{title[:at], title[at+1:]}
	}
	lines[last] = strings.TrimSuffix(strings.TrimSuffix(lines[last], count), " ")
	return lines
}

// stacked gives a group box the places of what marks it as a group, from its
// layout: the second edge behind it, the unfold mark on its top right corner
// and the shares of its bar.
func stacked(b FlowBox) FlowBox {
	l := b.Layout
	b.Stack = graph.Box{X: l.X + flowStack, Y: l.Y - flowStack, Width: l.Width - 2*flowStack, Height: l.Height}
	b.Mark = graph.Point{X: l.X + l.Width - flowStack - flowMark, Y: l.Y - flowStack/2}
	b.Shares = spread(b.Shares, l.Bar, l.BarWidth)
	return b
}

// spread places the shares of a bar in a strip from at that is width wide,
// with a gap between two of them. Each share is as wide as its part of the
// documents and no narrower than the least width; the largest share takes
// what the rounding leaves over or gives up what the least widths add.
func spread(shares []FlowShare, at graph.Point, width int) []FlowShare {
	out := slices.Clone(shares)
	room := width - flowShareGap*(len(out)-1)
	total, largest := 0, 0
	for i, s := range out {
		total += s.Count
		if s.Count > out[largest].Count {
			largest = i
		}
	}
	spare := room
	for i := range out {
		out[i].Width = max(room*out[i].Count/total, flowShareMin)
		spare -= out[i].Width
	}
	for i := range out {
		if i == largest {
			out[i].Width += spare
		}
		out[i].X, out[i].Y, out[i].Height = at.X, at.Y, graph.BarHeight
		at.X += out[i].Width + flowShareGap
	}
	return out
}

// clusters are the unfolded work packages with two boxes or more in the work
// column, each with the link that folds it.
func (f flowBuilder) clusters() ([]graph.Cluster, []Control) {
	var out []graph.Cluster
	var folds []Control
	at := map[string]int{}
	for i, b := range f.sel.boxes {
		if b.column != snapshot.WorkColumn || b.group != "" {
			continue
		}
		group := f.item(b.key).doc.Group
		if group == snapshot.GroupNone || group == snapshot.GroupDeprecated {
			continue
		}
		j, seen := at[group]
		if !seen {
			j = len(out)
			at[group] = j
			title := f.b.documents[workflow.ConceptID(group)].meta.Header.Title
			out = append(out, graph.Cluster{Title: title + " (package)"})
			folds = append(folds, Control{Text: title + " (package)", Name: title + " (package). Fold the package.", Href: f.b.flowURL(f.sel.toggled(f.sel.view, snapshot.WorkColumn, group, false), groupKey(snapshot.WorkColumn, group))})
		}
		out[j].Members = append(out[j].Members, i)
	}
	var kept []graph.Cluster
	var keptFolds []Control
	for i, c := range out {
		if len(c.Members) > 1 {
			kept, keptFolds = append(kept, c), append(keptFolds, folds[i])
		}
	}
	return kept, keptFolds
}

// columnFold is the link that unfolds every folded group of a column with
// groups, or folds every group of it with two documents or more off the path
// of the focus, and whether it unfolds; nil for a column without such a
// group.
func (f flowBuilder) columnFold(c snapshot.Column) (fold *Control, unfolds bool) {
	if !groupedColumns[c] {
		return nil, false
	}
	s := f.sel
	var folded, open []string
	members := map[string]int{}
	for _, b := range s.boxes {
		switch {
		case b.column != c:
		case b.group != "":
			folded = append(folded, b.group)
		case b.role != FocusSelf && b.role != FocusPath:
			members[f.item(b.key).doc.Group]++
		}
	}
	for _, b := range s.boxes {
		group := f.item(b.items[0]).doc.Group
		if b.column == c && b.group == "" && members[group] > 1 && !slices.Contains(open, group) {
			open = append(open, group)
		}
	}
	title := columnTitles[c]
	switch {
	case len(folded) > 0:
		v := s.view
		for _, g := range folded {
			v = s.toggled(v, c, g, true)
		}
		return &Control{Text: "Unfold", Name: "Unfold " + title, Href: f.b.flowURL(v, s.boxes[s.boxOf[groupKey(c, folded[0])]].items[0])}, true
	case len(open) > 0:
		v := s.view
		for _, g := range open {
			v = s.toggled(v, c, g, false)
		}
		return &Control{Text: "Fold", Name: "Fold " + title, Href: f.b.flowURL(v, groupKey(c, open[0]))}, false
	}
	return nil, false
}

// line is one line of the view in the words of the drawing.
func (f flowBuilder) line(l selLine) FlowLine {
	kinds, _, words := f.summary(l)
	from, to := f.boxes[l.from], f.boxes[l.to]
	out := FlowLine{From: from.Key, To: to.Key, Family: l.family, Kinds: kinds, Count: len(l.links), OnPath: l.onPath, Rest: l.rest}
	out.Title = from.Title + " leads to " + to.Title + ": " + words
	if out.Count > 1 {
		out.Label = itoa(out.Count)
	}
	return out
}

// summary is the kinds and the details of the links of a line, and the words
// that sum them up: the kind of a single link, the count and the kind of
// links of one kind, or the count and the family with the kinds.
func (f flowBuilder) summary(l selLine) (kinds, details []string, words string) {
	for _, link := range l.links {
		kind := linkKinds[link.Kind]
		if !slices.Contains(kinds, kind) {
			kinds = append(kinds, kind)
		}
		if d := f.detail(link); d != "" && !slices.Contains(details, d) {
			details = append(details, d)
		}
	}
	slices.Sort(kinds)
	n := len(l.links)
	switch {
	case len(kinds) > 1:
		words = itoa(n) + " " + strings.ToLower(familyNames[l.family].name) + " (" + strings.Join(kinds, ", ") + ")"
	case n > 1:
		words = itoa(n) + " " + kinds[0]
	default:
		words = kinds[0]
	}
	return kinds, details, words
}

// detail is what one link names, with the standing of an acceptance and
// whether a pull request matches the verdict it cites.
func (f flowBuilder) detail(l trace.Link) string {
	parts := slices.Clone(l.Detail)
	switch l.Kind {
	case trace.Accepts:
		if d, found := f.b.View.Model.Decision(l.From); found {
			if standing := progress.StandingOf(d); standing == progress.InForce {
				parts = append(parts, "in force")
			} else {
				parts = append(parts, "withdrawn: "+spoken(standing))
			}
		}
	case trace.CitesVerdict:
		if pr, found := f.b.documents[l.To].typed.(workflow.PullRequest); found {
			parts = append(parts, map[bool]string{true: "matches", false: "does not match"}[pr.VerdictMatches])
		}
	}
	return strings.Join(parts, ", ")
}

// list is the list of the view: for each column, each box with its words and
// every line that leaves it, drawn or counted.
func (f flowBuilder) list() []FlowColumnList {
	var out []FlowColumnList
	for _, c := range f.bands() {
		part := FlowColumnList{Title: columnTitles[c]}
		for i, b := range f.sel.boxes {
			if b.column != c {
				continue
			}
			entry := FlowEntry{Box: f.boxes[i], Inner: innerWords(b.inner)}
			for _, l := range f.sel.lines {
				if l.from == i {
					entry.LeadsTo = append(entry.LeadsTo, f.leads(l))
				}
			}
			part.Entries = append(part.Entries, entry)
		}
		out = append(out, part)
	}
	return out
}

// leads is one line in the words of the list. A line from or to a group
// gives no details: the unfolded group gives each link with its own.
func (f flowBuilder) leads(l selLine) FlowLeads {
	kinds, details, words := f.summary(l)
	to := f.boxes[l.to]
	if to.Kind == GroupBox || f.boxes[l.from].Kind == GroupBox {
		details = nil
	}
	name := to.Title
	if to.Kind == GroupBox {
		name += " (group)"
	}
	return FlowLeads{To: to.Key, Target: Value{Text: name, URL: to.Href}, Kinds: kinds, Detail: details, Count: len(l.links), Words: words, Inside: l.inside}
}

// legend is the key of the drawing: a sample of each line style that the
// drawing draws and of each role that a box of the view has, and the
// sentences that say how to read them, the groups, the frame of a package
// when the drawing has one, and the path of a focus.
func (f flowBuilder) legend() FlowLegend {
	var out FlowLegend
	s := f.sel
	clusters, _ := f.clusters()
	drawn := map[route.LinkFamily]bool{}
	for _, at := range s.drawnLines() {
		drawn[s.lines[at].family] = true
	}
	for _, family := range route.LinkFamilies {
		if drawn[family] {
			n := familyNames[family]
			out.Lines = append(out.Lines, LegendLine{Family: family, Name: n.name})
			out.Help = append(out.Help, n.style+": "+n.name+" ("+n.meaning+").")
		}
	}
	has := func(match func(FlowBox) bool) bool { return slices.ContainsFunc(f.boxes, match) }
	role := func(name string, b LegendBox, match func(FlowBox) bool) {
		if has(match) {
			out.Boxes = append(out.Boxes, b)
			out.Help = append(out.Help, name+": "+b.Meaning)
		}
	}
	toned := func(t Tone) func(FlowBox) bool {
		return func(b FlowBox) bool { return b.Tone == t && !b.Old && b.Focus != FocusRest }
	}
	role("Blue box", LegendBox{Tone: Attention, Meaning: "An action is due."}, toned(Attention))
	role("Red box with a dashed border", LegendBox{Tone: Risk, Meaning: "Failing."}, toned(Risk))
	role("Green box", LegendBox{Tone: Positive, Meaning: "Done, or in force."}, toned(Positive))
	role("Plain box", LegendBox{Tone: Neutral, Meaning: "Waiting, or nothing to do."}, toned(Neutral))
	role("Grey box", LegendBox{Tone: Neutral, Old: true, Meaning: "Deprecated, corrected, or not in the bundle."}, func(b FlowBox) bool { return b.Old && b.Focus != FocusRest })
	role("Thick border", LegendBox{Tone: Neutral, Focus: FocusSelf, Meaning: "The focused document."}, func(b FlowBox) bool { return b.Focus == FocusSelf })
	role("Dimmed box", LegendBox{Tone: Neutral, Focus: FocusRest, Meaning: "Off the path of the focus."}, func(b FlowBox) bool { return b.Focus == FocusRest })
	note := func(sentence string, applies bool) {
		if applies {
			out.Help = append(out.Help, sentence)
		}
	}
	focused := has(func(b FlowBox) bool { return b.Focus == FocusSelf })
	note("A thick line lies on the path of the focus.", focused)
	note("The work chain of each work item on the path comes with it.", focused && slices.Contains(s.view.Families(), route.ChainLinks))
	note("Select a document to focus on it: the drawing then shows the path of that document.", has(func(b FlowBox) bool { return b.FocusAt != "" }))
	note("A box with a second edge and a plus mark is a folded group: select it to unfold it. Its bar shows the share of each state, and it has the tone of its most urgent document.", has(func(b FlowBox) bool { return b.Kind == GroupBox }))
	note("Groups with more than "+itoa(foldAbove)+" documents are folded.", s.byRule)
	note("A dotted frame holds the work items of one package.", len(clusters) > 0)
	note("A box names its kind only when the title of its phase does not give it.", true)
	note("A number on a line: the line stands for that many links.", true)
	note("An arrowhead marks the downstream document, also on a line that leads back to an earlier phase.", true)
	return out
}
