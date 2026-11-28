package screen

import (
	"cmp"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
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

// box builds the box at an index of the selection.
func (f flowBuilder) box(i int) FlowBox {
	sb := f.sel.boxes[i]
	out := FlowBox{Key: sb.key, Anchor: route.FlowAnchor(sb.key), Kind: GroupBox, Inner: sb.inner, Focus: sb.role}
	if sb.group == "" {
		it := f.item(sb.key)
		out.Eyebrow, out.Title, out.Href, out.State = f.content(it)
		out.Old = it.doc.Old || it.missing
		switch {
		case it.missing:
			out.Kind = MissingBox
		case it.seed > 0:
			out.Kind = SeedBox
		case sb.role == FocusSelf:
			out.Kind = DocumentBox
		default:
			out.Kind = DocumentBox
			at := f.sel.view
			at.Focus = workflow.ConceptID(sb.key)
			out.FocusAt = f.b.flowURL(at, sb.key)
		}
		if sb.role == FocusSelf {
			out.Eyebrow = "Focus: " + out.Eyebrow
		}
	} else {
		out.Eyebrow, out.Title, out.State, out.Old = f.group(sb)
		out.Href = f.b.flowURL(f.sel.toggled(f.sel.view, sb.column, sb.group, true), sb.items[0])
	}
	out.Tone = urgent(out.State)
	out.Name = out.Eyebrow + ": " + out.Title + ". " + stateText(out.State) + "."
	if note := innerWords(out.Inner); note != "" {
		out.Name += " " + note + "."
	}
	if out.Kind == GroupBox {
		out.Name += " Unfold the group."
	}
	return out
}

// group is the eyebrow, the title, the counts by word and the old flag of a
// folded group: old when every document of it is.
func (f flowBuilder) group(sb selBox) (eyebrow, title string, state []Value, old bool) {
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
	}
	noun, found := groupNouns[sb.column]
	if !found {
		noun = [2]string{"document", "documents"}
	}
	eyebrow = "Group of " + count(members, noun[0], noun[1])
	if pack {
		eyebrow = "Work package"
	}
	title, fixed := groupTitles[groupKey(sb.column, sb.group)]
	switch {
	case chainColumns[sb.column]:
		title = chainTitles[sb.column] + " of " + count(len(work), "work item", "work items")
	case !fixed:
		title = f.b.documents[workflow.ConceptID(sb.group)].meta.Header.Title
	}
	return eyebrow, title, state, old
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
// each column, with the unfolded work packages as clusters.
func (f flowBuilder) graph() FlowGraph {
	s := f.sel
	columns := f.bands()
	nodes := make([]graph.Node, len(f.boxes))
	band := make([]int, len(f.boxes))
	for i, b := range f.boxes {
		var notes []string
		if n := innerWords(b.Inner); n != "" {
			notes = append(notes, n)
		}
		if b.Kind == GroupBox {
			notes = append(notes, "Unfold")
		}
		nodes[i] = graph.Node{Eyebrow: b.Eyebrow, Title: b.Title, Status: stateText(b.State), Notes: notes}
		band[i] = slices.Index(columns, s.boxes[i].column)
	}
	drawn := s.drawnLines()
	edges := make([]graph.Edge, len(drawn))
	for i, at := range drawn {
		edges[i] = graph.Edge{From: s.lines[at].from, To: s.lines[at].to}
	}
	clusters, folds := f.clusters()
	lay := graph.Lay(nodes, edges, graph.Options{Direction: graph.LeftToRight, Band: band, Clusters: clusters, BoxWidth: flowBoxWidth, LayerGap: flowLayerGap, NodeGap: flowNodeGap})
	out := FlowGraph{Caption: "Flow of the documents", Width: lay.Width, Height: lay.Height + flowHead, Head: flowHead}
	for i, c := range columns {
		n := 0
		for _, b := range s.boxes {
			if b.column == c {
				n += len(b.items)
			}
		}
		out.Bands = append(out.Bands, FlowBand{Column: c, Title: columnTitles[c], Count: n, Fold: f.columnFold(c), X: lay.Bands[i].Start, Width: lay.Bands[i].Size, TitleAt: graph.Point{X: lay.Bands[i].Start + flowTitleInset, Y: flowTitleLine}, FoldAt: graph.Point{X: lay.Bands[i].Start + flowTitleInset, Y: flowFoldLine}, Target: graph.Box{X: lay.Bands[i].Start, Y: flowHead - flowTarget, Width: lay.Bands[i].Size, Height: flowTarget}, Alternate: i%2 == 1})
	}
	for i, c := range clusters {
		frame := lay.Clusters[i]
		out.Clusters = append(out.Clusters, FlowCluster{Title: c.Title, Fold: folds[i], Box: frame, Target: graph.Box{X: frame.X, Y: frame.Y, Width: frame.Width, Height: graph.ClusterTop}})
	}
	for i := range f.boxes {
		f.boxes[i].Layout = lay.Boxes[i]
	}
	out.Boxes = f.boxes
	for i, at := range drawn {
		line := f.line(s.lines[at])
		line.Route = lay.Routes[i]
		out.Lines = append(out.Lines, line)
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
// of the focus; nil for a column without such a group.
func (f flowBuilder) columnFold(c snapshot.Column) *Control {
	if !groupedColumns[c] {
		return nil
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
		return &Control{Text: "Unfold", Name: "Unfold " + title, Href: f.b.flowURL(v, s.boxes[s.boxOf[groupKey(c, folded[0])]].items[0])}
	case len(open) > 0:
		v := s.view
		for _, g := range open {
			v = s.toggled(v, c, g, false)
		}
		return &Control{Text: "Fold", Name: "Fold " + title, Href: f.b.flowURL(v, groupKey(c, open[0]))}
	}
	return nil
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

// legend explains the line styles of the families of the view, the roles of
// the boxes and the frame of a package when the drawing has one.
func (f flowBuilder) legend(clusters bool) FlowLegend {
	var out FlowLegend
	for _, family := range route.LinkFamilies {
		if slices.Contains(f.sel.view.Families(), family) {
			n := familyNames[family]
			out.Lines = append(out.Lines, LegendLine{Family: family, Name: n.style, Meaning: n.name + " (" + n.meaning + ")."})
		}
	}
	out.Boxes = []LegendBox{
		{Tone: Attention, Name: "Blue box", Meaning: "An action is due."},
		{Tone: Risk, Name: "Red box with a dashed border", Meaning: "Failing."},
		{Tone: Positive, Name: "Green box", Meaning: "Done, or in force."},
		{Tone: Neutral, Name: "Plain box", Meaning: "Waiting, or nothing to do."},
		{Tone: Neutral, Old: true, Name: "Grey box", Meaning: "Deprecated, corrected, or not in the bundle."},
	}
	if f.sel.view.Focus != "" {
		out.Boxes = append(out.Boxes, LegendBox{Tone: Neutral, Focus: FocusSelf, Name: "Thick border", Meaning: "The focused document."})
		if f.sel.view.DimRest {
			out.Boxes = append(out.Boxes, LegendBox{Tone: Neutral, Focus: FocusRest, Name: "Dimmed box", Meaning: "Off the path of the focus."})
		}
		out.Notes = append(out.Notes, "A thick line lies on the path of the focus.")
	}
	if clusters {
		out.Notes = append(out.Notes, "A dotted frame holds the work items of one package.")
	}
	out.Notes = append(out.Notes, "A number on a line: the line stands for that many links.", "A group has the tone of its most urgent document.", "An arrowhead marks the downstream document, also on a line that leads back to an earlier phase.")
	return out
}
