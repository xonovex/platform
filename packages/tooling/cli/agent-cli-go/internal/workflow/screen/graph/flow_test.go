package graph

import (
	"reflect"
	"slices"
	"testing"
)

// flow are the options of the flow page.
var flow = Options{Direction: LeftToRight, Compact: true, Fit: 1212, BoxWidth: 176, MinBoxWidth: 96, LayerGap: 56, MinLayerGap: 24, NodeGap: 16}

func with(o Options, band []int, clusters ...Cluster) Options {
	o.Band, o.Clusters = band, clusters
	return o
}

// sideways checks what every left to right layout keeps: each box is inside
// the drawing and apart from every other, the boxes have one width within
// the least and the most of the options, each line fits its box, each edge
// leaves the right side of the box in the earlier layer and enters the left
// side of the box in the later layer with its arrowhead at its target, and
// the bands cover the drawing in order.
func sideways(t *testing.T, nodes []Node, edges []Edge, o Options) Layout {
	t.Helper()
	l := Lay(nodes, edges, o)
	if again := Lay(nodes, edges, o); !reflect.DeepEqual(l, again) {
		t.Error("the same graph got two layouts")
	}
	if len(l.Boxes) != len(nodes) || len(l.Routes) != len(edges) {
		t.Fatalf("%d boxes for %d nodes and %d routes for %d edges", len(l.Boxes), len(nodes), len(l.Routes), len(edges))
	}
	face := faceOf(o.Compact)
	if l.FontSize != face.size {
		t.Errorf("the drawing assumes the font size %d, want %d", l.FontSize, face.size)
	}
	for i, b := range l.Boxes {
		if b.X < margin || b.Y < margin || b.X+b.Width > l.Width-margin || b.Y+b.Height > l.Height-margin {
			t.Errorf("box %d %+v leaves the drawing %dx%d", i, b, l.Width, l.Height)
		}
		if b.Width != l.Boxes[0].Width || b.Width > o.BoxWidth || b.Width < o.MinBoxWidth {
			t.Errorf("box %d is %d wide beside a box of %d, for %d to %d", i, b.Width, l.Boxes[0].Width, o.MinBoxWidth, o.BoxWidth)
		}
		room := b.Width - face.padLeft - face.padRight
		for j := i + 1; j < len(l.Boxes); j++ {
			q := l.Boxes[j]
			if b.X < q.X+q.Width && q.X < b.X+b.Width && b.Y < q.Y+q.Height && q.Y < b.Y+b.Height {
				t.Errorf("box %d overlaps box %d", i, j)
			}
		}
		for _, line := range slices.Concat(b.Eyebrow, b.Title, b.Status) {
			if line.At.X != b.X+face.padLeft || line.At.Y <= b.Y || line.At.Y >= b.Y+b.Height || width(line.Text, face.size) > room {
				t.Errorf("box %d: line %+v does not fit", i, line)
			}
		}
		if nodes[i].Bar != (b.BarWidth == room) || nodes[i].Bar && (b.Bar.X != b.X+face.padLeft || b.Bar.Y <= b.Title[len(b.Title)-1].At.Y || b.Bar.Y+BarHeight >= b.Status[0].At.Y-face.baseline+1) {
			t.Errorf("box %d: the strip of the bar is %+v, %d wide, in %+v", i, b.Bar, b.BarWidth, b)
		}
	}
	for i, r := range l.Routes {
		e := edges[i]
		from, to := l.Boxes[e.From], l.Boxes[e.To]
		last := r.Curves[len(r.Curves)-1].End
		if r.Head[1] != last {
			t.Errorf("route %d: the arrowhead %v is not at its end %v", i, r.Head, last)
		}
		forward := from.X < to.X
		if forward && (r.Start.X != from.X+from.Width || last.X != to.X) || !forward && (r.Start.X != from.X || last.X != to.X+to.Width) {
			t.Errorf("route %d from %+v to %+v starts at %v and ends at %v", i, from, to, r.Start, last)
		}
		if r.Start.Y <= from.Y || r.Start.Y >= from.Y+from.Height || last.Y <= to.Y || last.Y >= to.Y+to.Height {
			t.Errorf("route %d does not meet its boxes", i)
		}
		for _, c := range r.Curves {
			for _, b := range l.Boxes {
				if inside(c.End, b) {
					t.Errorf("route %d passes through box %+v", i, b)
				}
			}
		}
	}
	at := 0
	for b, s := range l.Bands {
		if s.Start != at || s.Size <= 0 {
			t.Errorf("band %d %+v does not follow at %d", b, s, at)
		}
		at = s.Start + s.Size
		for i, band := range o.Band {
			if box := l.Boxes[i]; band == b && (box.X < s.Start || box.X+box.Width > at) {
				t.Errorf("box %d of band %d lies outside %+v", i, b, s)
			}
		}
	}
	if o.Band != nil && at != l.Width {
		t.Errorf("the bands end at %d of %d", at, l.Width)
	}
	return l
}

func TestEachBandIsAColumnLeftToRight(t *testing.T) {
	nodes := named("Research", "Decision one", "Decision two", "Plan")
	edges := []Edge{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {0, 3}}
	l := sideways(t, nodes, edges, with(flow, []int{0, 1, 1, 2}))
	if len(l.Bands) != 3 || l.Boxes[1].X != l.Boxes[2].X || l.Boxes[1].Y >= l.Boxes[2].Y {
		t.Errorf("bands %+v, decisions %+v and %+v", l.Bands, l.Boxes[1], l.Boxes[2])
	}
	if got := l.Boxes[1].X - (l.Boxes[0].X + l.Boxes[0].Width); got != flow.LayerGap {
		t.Errorf("the gap between two columns is %d", got)
	}
	if got := l.Boxes[2].Y - (l.Boxes[1].Y + l.Boxes[1].Height); got != 16 {
		t.Errorf("the gap between two boxes of a column is %d", got)
	}
	if start := l.Routes[0].Start; start.X != l.Boxes[0].X+flow.BoxWidth {
		t.Errorf("a route leaves the right side of its box at %v", start)
	}
	if c := l.Routes[0].Curves[0]; c.C1.Y != l.Routes[0].Start.Y || c.C2.Y != c.End.Y {
		t.Errorf("a route leaves and reaches its boxes horizontally: %+v", c)
	}
}

func TestTheEdgesInsideABandGiveItLayers(t *testing.T) {
	nodes := named("Research", "First decision", "Second decision", "Third decision", "Plan")
	edges := []Edge{{0, 1}, {1, 2}, {2, 3}, {3, 1}, {1, 4}, {3, 4}}
	o := with(flow, []int{0, 1, 1, 1, 2})
	l := sideways(t, nodes, edges, o)
	if l.Boxes[1].X >= l.Boxes[2].X || l.Boxes[2].X >= l.Boxes[3].X || l.Bands[1].Size < 3*200 {
		t.Errorf("the decisions band %+v holds %+v, %+v, %+v", l.Bands[1], l.Boxes[1], l.Boxes[2], l.Boxes[3])
	}
	layer, starts := layers(len(nodes), edges, orient(len(nodes), edges, o.Band), o.Band)
	if !reflect.DeepEqual(layer, []int{0, 1, 2, 3, 4}) || !reflect.DeepEqual(starts, []int{0, 1, 4, 5}) {
		t.Errorf("layers %v, starts %v", layer, starts)
	}
}

func TestAnEdgeToAnEarlierBandIsReversedWithItsHeadAtItsTarget(t *testing.T) {
	nodes := named("Decision", "Plan", "Critique")
	edges := []Edge{{0, 1}, {1, 2}, {2, 0}}
	l := sideways(t, nodes, edges, with(flow, []int{0, 1, 2}))
	back, decision := l.Routes[2], l.Boxes[0]
	if back.Head[1] != (Point{decision.X + decision.Width, back.Head[1].Y}) || back.Head[0].X <= back.Head[1].X {
		t.Errorf("the reversed route ends at %v with the head %v at the right side of %+v", back.Curves[len(back.Curves)-1].End, back.Head, decision)
	}
	if got := orient(3, edges, []int{0, 1, 2}); !reflect.DeepEqual(got, []bool{false, false, true}) {
		t.Errorf("orient = %v", got)
	}
}

func TestAnEmptyBandKeepsItsPlace(t *testing.T) {
	for _, edges := range [][]Edge{{{0, 1}}, nil} {
		l := sideways(t, named("Plan", "Close-out"), edges, with(flow, []int{0, 2}))
		if len(l.Bands) != 3 || l.Bands[1].Size != flow.LayerGap {
			t.Errorf("bands %+v with the edges %v", l.Bands, edges)
		}
	}
}

func TestTheMembersOfAClusterStayTogetherInsideTheirFrame(t *testing.T) {
	nodes := named("Decision one", "Decision two", "Decision three", "Item of the package", "Item alone", "Other item of the package")
	edges := []Edge{{0, 3}, {1, 4}, {2, 5}, {0, 5}, {2, 3}}
	o := with(flow, []int{0, 0, 0, 1, 1, 1}, Cluster{Title: "Refund package with a long title that is clipped", Members: []int{3, 5}}, Cluster{Title: "Empty"})
	l := sideways(t, nodes, edges, o)
	frame, alone := l.Clusters[0], l.Boxes[4]
	for _, m := range []int{3, 5} {
		b := l.Boxes[m]
		if b.X-frame.X != clusterPad || b.Y < frame.Y+clusterPad+clusterHead || b.Y+b.Height > frame.Y+frame.Height-clusterPad {
			t.Errorf("member %d %+v is not inside the frame %+v", m, b, frame)
		}
	}
	if alone.Y < frame.Y+frame.Height && alone.Y+alone.Height > frame.Y {
		t.Errorf("the item alone %+v overlaps the frame %+v", alone, frame)
	}
	if len(frame.Title) != 1 || frame.Title[0].At != (Point{frame.X + clusterPad, frame.Y + clusterPad + baseline}) || width(frame.Title[0].Text, l.FontSize) > frame.Width-2*clusterPad {
		t.Errorf("the title of the frame is %+v", frame.Title)
	}
	if !reflect.DeepEqual(l.Clusters[1], Box{}) {
		t.Errorf("a cluster without members has the frame %+v", l.Clusters[1])
	}
}

func TestAClusterInTheFirstLayerMovesTheDrawingToKeepTheMargin(t *testing.T) {
	nodes := named("Item of the package", "Notes")
	edges := []Edge{{0, 1}}
	plain := sideways(t, nodes, edges, with(flow, []int{0, 1}))
	l := sideways(t, nodes, edges, with(flow, []int{0, 1}, Cluster{Title: "Package", Members: []int{0}}))
	frame := l.Clusters[0]
	if frame.X != margin || frame.Y != margin || l.Boxes[0].X != plain.Boxes[0].X+clusterPad || l.Width != plain.Width+clusterPad {
		t.Errorf("the frame %+v and the box %+v in a drawing %dx%d", frame, l.Boxes[0], l.Width, l.Height)
	}
	if l.Routes[0].Start.X != plain.Routes[0].Start.X+clusterPad || l.Routes[0].Label.X != plain.Routes[0].Label.X+clusterPad {
		t.Errorf("the route %+v did not move with the boxes", l.Routes[0])
	}
}

func TestAClusterTopToBottomKeepsItsTitleAboveItsMembers(t *testing.T) {
	nodes := named("Package item", "Other package item", "Item alone")
	edges := []Edge{{2, 0}, {2, 1}}
	l := Lay(nodes, edges, Options{Clusters: []Cluster{{Title: "Package", Members: []int{0, 1}}}})
	holds(t, nodes, edges, l)
	frame := l.Clusters[0]
	for _, m := range []int{0, 1} {
		if b := l.Boxes[m]; b.Y-frame.Y != clusterPad+clusterHead || b.X < frame.X+clusterPad {
			t.Errorf("member %d %+v is not inside the frame %+v", m, b, frame)
		}
	}
}

func TestTheLabelOfARouteLiesOnItsCurve(t *testing.T) {
	nodes := named("Research", "Plan", "Close-out")
	edges := []Edge{{0, 1}, {0, 2}, {1, 1}}
	l := Lay(nodes, edges, with(flow, []int{0, 1, 2}))
	short := l.Routes[0]
	if c := short.Curves[0]; short.Label != (Point{(short.Start.X + c.End.X) / 2, (short.Start.Y + c.End.Y) / 2}) {
		t.Errorf("the label of a route of one segment is %v", short.Label)
	}
	long := l.Routes[1]
	lane := long.Curves[1]
	if long.Label.Y != lane.End.Y || long.Label.X <= long.Curves[0].End.X || long.Label.X >= lane.End.X {
		t.Errorf("the label %v of a long route is not on the lane %v to %v", long.Label, long.Curves[0].End, lane.End)
	}
	loop := l.Routes[2]
	if c := loop.Curves[0]; loop.Label != (Point{loop.Start.X + loopReach*3/4, (loop.Start.Y + c.End.Y) / 2}) {
		t.Errorf("the label of a loop is %v", loop.Label)
	}
}

func TestAnEyebrowAndABarAddTheirRoomToABox(t *testing.T) {
	node := Node{Eyebrow: "Pull request description of a work item with a long title", Title: "Refunds", Status: "settled"}
	plain := boxOf(Node{Title: node.Title, Status: node.Status}, 200, faceOf(false))
	b := boxOf(node, 200, faceOf(false))
	if len(b.Eyebrow) != 1 || len(b.Title) != 1 || len(b.Status) != 1 || b.Height != plain.Height+lineHeight || b.BarWidth != 0 {
		t.Errorf("box %+v", b)
	}
	if b.Eyebrow[0].At.Y >= b.Title[0].At.Y || b.Title[0].At.Y >= b.Status[0].At.Y {
		t.Errorf("the lines are out of order: %+v", b)
	}
	face := faceOf(true)
	node.Bar = true
	small := boxOf(node, 96, face)
	if len(small.Eyebrow) != face.eyebrowLines || len(small.Title) != 1 || small.Height != 2*face.padY+4*face.line+face.statusGap+BarHeight+2*barGap {
		t.Errorf("compact box %+v", small)
	}
	if want := (Point{face.padLeft, face.padY + 3*face.line + face.statusGap + barGap}); small.Bar != want || small.BarWidth != 96-face.padLeft-face.padRight {
		t.Errorf("the strip of the bar is at %+v, %d wide, want %+v", small.Bar, small.BarWidth, want)
	}
	if at := moved(small, 10, 20); at.Bar != (Point{small.Bar.X + 10, small.Bar.Y + 20}) || moved(plain, 10, 20).Bar != (Point{}) {
		t.Errorf("the strip did not move with its box: %+v", at.Bar)
	}
}

func TestTheBoxesAndTheGapsShrinkToFitTheLayers(t *testing.T) {
	for _, c := range []struct {
		layers, width, gap int
	}{{1, 176, 56}, {4, 176, 56}, {7, 132, 42}, {9, 102, 32}, {10, 96, 24}, {24, 96, 24}} {
		if width, gap := fitted(c.layers, flow, flow.BoxWidth, flow.LayerGap); width != c.width || gap != c.gap {
			t.Errorf("%d layers get boxes of %d and gaps of %d, want %d and %d", c.layers, width, gap, c.width, c.gap)
		}
	}
	free := flow
	free.Fit = 0
	down := flow
	down.Direction = TopToBottom
	for _, o := range []Options{free, down} {
		if width, gap := fitted(12, o, 200, 64); width != 200 || gap != 64 {
			t.Errorf("without a fit the boxes are %d and the gaps %d", width, gap)
		}
	}
}

func TestADrawingOfNinePhasesStaysWithinItsFit(t *testing.T) {
	nodes := named("One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine")
	nodes[4].Bar = true
	var edges []Edge
	band := make([]int, len(nodes))
	for i := range nodes {
		band[i] = i
		if i > 0 {
			edges = append(edges, Edge{i - 1, i})
		}
	}
	l := sideways(t, nodes, edges, with(flow, band))
	if l.Width > flow.Fit || l.Boxes[0].Width != 102 || l.Boxes[1].X-l.Boxes[0].X-l.Boxes[0].Width != 32 {
		t.Errorf("a drawing %d wide with boxes of %d", l.Width, l.Boxes[0].Width)
	}
	wide := with(flow, band)
	wide.Compact, wide.Fit = false, 0
	if l := sideways(t, nodes, edges, wide); l.Width <= flow.Fit || l.Boxes[0].Width != flow.BoxWidth {
		t.Errorf("without a fit the drawing is %d wide with boxes of %d", l.Width, l.Boxes[0].Width)
	}
}

// large is the shape of the flow of plans/workflow-view unfolded with the
// links inside a column drawn: 99 boxes in nine columns, 204 edges between
// columns, 26 of them to an earlier column, and 75 inside a column, which
// give the decisions six layers and the work items eleven.
func large() ([]Node, []Edge, []int) {
	sizes := []int{1, 39, 1, 2, 17, 17, 17, 1, 4}
	var nodes []Node
	var band []int
	first := make([]int, len(sizes))
	for b, n := range sizes {
		first[b] = len(nodes)
		for range n {
			nodes = append(nodes, Node{Eyebrow: "Document", Title: "A document of the flow with a title", Status: "settled", Bar: n > 8})
			band = append(band, b)
		}
	}
	at := func(b, i int) int { return first[b] + i%sizes[b] }
	var edges []Edge
	seen := map[Edge]bool{}
	add := func(e Edge) {
		if !seen[e] && e.From != e.To {
			seen[e] = true
			edges = append(edges, e)
		}
	}
	for i := range 23 {
		add(Edge{at(0, 0), at(1, i)})
	}
	add(Edge{at(0, 0), at(2, 0)})
	for i := 0; len(edges) < 24+84; i++ {
		add(Edge{at(1, i*7), at(4, i)})
	}
	for i := 0; len(edges) < 108+29; i++ {
		add(Edge{at(1, i*5+3), at(5, i)})
	}
	add(Edge{at(2, 0), at(3, 0)})
	add(Edge{at(2, 0), at(3, 1)})
	add(Edge{at(2, 0), at(7, 0)})
	for i := 0; len(edges) < 140+26; i++ {
		add(Edge{at(3, i), at(1, i*3+20)})
	}
	for i := range 17 {
		add(Edge{at(4, i), at(5, i)})
		add(Edge{at(4, i), at(6, i)})
	}
	for i := range 4 {
		add(Edge{at(7, 0), at(8, i)})
	}
	chains := func(b, levels, count int) {
		want := len(edges) + count
		for step := 1; len(edges) < want; step++ {
			for from := 0; from < sizes[b] && len(edges) < want; from++ {
				if to := from + step; to < sizes[b] && from%levels < to%levels {
					add(Edge{at(b, from), at(b, to)})
				}
			}
		}
	}
	chains(1, 6, 48)
	chains(4, 11, 26)
	add(Edge{at(3, 0), at(3, 1)})
	return nodes, edges, band
}

func TestTheFlowOfTheLargestBundleKeepsEveryBoxInItsColumn(t *testing.T) {
	nodes, edges, band := large()
	if len(nodes) != 99 || len(edges) != 279 {
		t.Fatalf("%d nodes and %d edges", len(nodes), len(edges))
	}
	o := with(flow, band, Cluster{Title: "Work items without a package", Members: []int{44, 45, 46}})
	l := sideways(t, nodes, edges, o)
	if l.Width <= flow.Fit || l.Boxes[0].Width != flow.MinBoxWidth || len(l.Bands) != 9 {
		t.Errorf("a drawing of %dx%d with %d bands", l.Width, l.Height, len(l.Bands))
	}
	_, starts := layers(len(nodes), edges, orient(len(nodes), edges, band), band)
	if decisions, work := starts[2]-starts[1], starts[5]-starts[4]; decisions != 6 || work != 11 {
		t.Errorf("the decisions take %d layers and the work items %d", decisions, work)
	}
}

func BenchmarkLayFlow(b *testing.B) {
	nodes, edges, band := large()
	o := with(flow, band)
	for b.Loop() {
		Lay(nodes, edges, o)
	}
}
