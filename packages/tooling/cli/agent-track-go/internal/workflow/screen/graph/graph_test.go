package graph

import (
	"reflect"
	"strings"
	"testing"
)

// room is the width a line of text may take inside a box.
const room = boxWidth - padX - padRight

// inside reports whether p lies strictly inside the box.
func inside(p Point, b Box) bool {
	return p.X > b.X && p.X < b.X+b.Width && p.Y > b.Y && p.Y < b.Y+b.Height
}

// holds checks what every layout keeps: each box is inside the drawing and
// apart from every other, each line fits its box, each edge has one route
// that starts at its upper box and ends at its lower box, and no point of a
// route lies inside a box.
func holds(t *testing.T, nodes []Node, edges []Edge, l Layout) {
	t.Helper()
	if len(l.Boxes) != len(nodes) || len(l.Routes) != len(edges) {
		t.Fatalf("%d boxes for %d nodes and %d routes for %d edges", len(l.Boxes), len(nodes), len(l.Routes), len(edges))
	}
	for i, b := range l.Boxes {
		if b.X < margin || b.Y < margin || b.X+b.Width > l.Width-margin || b.Y+b.Height > l.Height-margin {
			t.Errorf("box %d %+v leaves the drawing %dx%d", i, b, l.Width, l.Height)
		}
		for j := i + 1; j < len(l.Boxes); j++ {
			o := l.Boxes[j]
			if b.X < o.X+o.Width && o.X < b.X+b.Width && b.Y < o.Y+o.Height && o.Y < b.Y+b.Height {
				t.Errorf("box %d overlaps box %d", i, j)
			}
		}
		for _, line := range append(append([]Line{}, b.Title...), b.Status...) {
			if line.At.X != b.X+padX || line.At.Y <= b.Y || line.At.Y >= b.Y+b.Height || width(line.Text, FontSize) > room {
				t.Errorf("box %d: line %+v does not fit", i, line)
			}
		}
		bare := func(s string) string { return strings.ReplaceAll(s, " ", "") }
		got := bare(strings.Join(texts(b.Title), ""))
		cut, clipped := strings.CutSuffix(got, ellipsis)
		if len(b.Title) > titleLines || got != bare(nodes[i].Title) && (!clipped || !strings.HasPrefix(bare(nodes[i].Title), cut)) {
			t.Errorf("box %d shows %q for %q", i, got, nodes[i].Title)
		}
	}
	for i, r := range l.Routes {
		e := edges[i]
		if e.From == e.To {
			continue
		}
		from, to := l.Boxes[e.From], l.Boxes[e.To]
		last := r.Curves[len(r.Curves)-1].End
		if r.Head[1] != last {
			t.Errorf("route %d: the arrowhead %v is not at its end %v", i, r.Head, last)
		}
		down := from.Y < to.Y
		if down && (r.Start.Y != from.Y+from.Height || last.Y != to.Y) || !down && (r.Start.Y != from.Y || last.Y != to.Y+to.Height) {
			t.Errorf("route %d from %+v to %+v starts at %v and ends at %v", i, from, to, r.Start, last)
		}
		if r.Start.X <= from.X || r.Start.X >= from.X+from.Width || last.X <= to.X || last.X >= to.X+to.Width {
			t.Errorf("route %d does not meet its boxes", i)
		}
		for _, c := range r.Curves {
			for _, b := range l.Boxes {
				if inside(c.End, b) || inside(c.C1, b) || inside(c.C2, b) {
					t.Errorf("route %d passes through box %+v", i, b)
				}
			}
		}
	}
}

func texts(lines []Line) []string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Text)
	}
	return out
}

func lay(t *testing.T, nodes []Node, edges []Edge) Layout {
	t.Helper()
	l := Lay(nodes, edges, Options{})
	holds(t, nodes, edges, l)
	if again := Lay(nodes, edges, Options{}); !reflect.DeepEqual(l, again) {
		t.Error("the same graph got two layouts")
	}
	return l
}

func named(names ...string) []Node {
	var out []Node
	for _, n := range names {
		out = append(out, Node{Title: n, Status: "ready"})
	}
	return out
}

func TestAGraphWithoutNodesHasAnEmptyDrawing(t *testing.T) {
	if l := Lay(nil, nil, Options{}); !reflect.DeepEqual(l, Layout{}) {
		t.Errorf("got %+v", l)
	}
}

func TestASingleNodeSitsAtTheMarginWithItsTitleAndStatus(t *testing.T) {
	l := lay(t, named("Refund API"), nil)
	b := l.Boxes[0]
	want := Box{X: margin, Y: margin, Width: boxWidth, Height: 2*padY + 2*lineHeight + statusGap,
		Title:  []Line{{"Refund API", Point{margin + padX, margin + padY + baseline}}},
		Status: []Line{{"ready", Point{margin + padX, margin + padY + lineHeight + statusGap + baseline}}}}
	if !reflect.DeepEqual(b, want) || l.Width != boxWidth+2*margin || l.Height != b.Height+2*margin {
		t.Errorf("got %+v in %dx%d", l.Boxes[0], l.Width, l.Height)
	}
}

func TestTheStatusOfANodeStartsAfterItsIndentAndWrapsInTheRoomThatIsLeft(t *testing.T) {
	status := "a status long enough to take two lines of the box"
	plain := Lay([]Node{{Title: "Short", Status: status}}, nil, Options{}).Boxes[0]
	indented := Lay([]Node{{Title: "Short", Status: status, Indent: 60}}, nil, Options{}).Boxes[0]
	if len(indented.Status) <= len(plain.Status) {
		t.Fatalf("the indented status has %d lines and the plain one %d", len(indented.Status), len(plain.Status))
	}
	for i, line := range indented.Status {
		if line.At.X != plain.Status[0].At.X+60 || line.At.X+width(line.Text, FontSize) > indented.X+indented.Width-padRight {
			t.Errorf("line %d is %+v", i, line)
		}
	}
}

func TestNodesWithoutEdgesShareOneRow(t *testing.T) {
	l := lay(t, named("a", "b", "c"), nil)
	for i, b := range l.Boxes {
		if b.Y != margin || b.X != margin+i*(boxWidth+columnGap) {
			t.Errorf("box %d at %d,%d", i, b.X, b.Y)
		}
	}
}

func TestADependentSitsBelowWhatItFollowsAndTheChainIsStraight(t *testing.T) {
	edges := []Edge{{0, 1}, {1, 2}}
	l := lay(t, named("first", "second", "third"), edges)
	for i, r := range l.Routes {
		if len(r.Curves) != 1 || r.Start.X != r.Curves[0].End.X {
			t.Errorf("route %d bends: %+v", i, r)
		}
		if want := [3]Point{{r.Start.X - headHalf, l.Boxes[i+1].Y - headLength}, {r.Start.X, l.Boxes[i+1].Y}, {r.Start.X + headHalf, l.Boxes[i+1].Y - headLength}}; r.Head != want {
			t.Errorf("route %d has head %v, want %v", i, r.Head, want)
		}
	}
	if l.Boxes[0].Y >= l.Boxes[1].Y || l.Boxes[1].Y >= l.Boxes[2].Y {
		t.Errorf("the chain is not top to bottom: %+v", l.Boxes)
	}
}

func TestALongEdgePassesBetweenTheBoxesOfTheLayersItCrosses(t *testing.T) {
	// 0 -> 1 -> 2 and 0 -> 2: the edge 0 -> 2 crosses the layer of 1.
	l := lay(t, named("top", "middle", "bottom"), []Edge{{0, 1}, {1, 2}, {0, 2}})
	if len(l.Routes[2].Curves) != 3 {
		t.Errorf("the long edge has %d segments: %+v", len(l.Routes[2].Curves), l.Routes[2])
	}
	if l.Routes[0].Start.X == l.Routes[2].Start.X {
		t.Error("two edges leave the top box at one point")
	}
}

func TestTheLayersAreOrderedToAvoidCrossings(t *testing.T) {
	// The first order puts c under a and d under b, so a -> d and b -> c cross.
	l := lay(t, named("a", "b", "c", "d"), []Edge{{0, 3}, {1, 2}})
	if l.Boxes[3].X > l.Boxes[2].X {
		t.Errorf("d stays right of c: %+v", l.Boxes)
	}
}

func TestEveryEdgeOfACycleIsDrawnAndOnePointsUp(t *testing.T) {
	edges := []Edge{{0, 1}, {1, 2}, {2, 0}}
	l := lay(t, named("a", "b", "c"), edges)
	r := l.Routes[2]
	if tip := r.Head[1]; tip.Y != l.Boxes[0].Y+l.Boxes[0].Height || r.Head[0].Y <= tip.Y {
		t.Errorf("the edge that closes the cycle does not point up into a: %+v", r)
	}
	if len(r.Curves) != 3 {
		t.Errorf("the edge c -> a spans %d segments", len(r.Curves))
	}
}

func TestASelfReferenceLoopsAtTheRightSideOfItsBox(t *testing.T) {
	l := lay(t, named("alone"), []Edge{{0, 0}})
	b, r := l.Boxes[0], l.Routes[0]
	right := b.X + b.Width
	if r.Start.X != right || r.Curves[0].End.X != right || r.Head[1] != r.Curves[0].End || r.Head[0].X != right+headLength {
		t.Errorf("the loop is %+v at %+v", r, b)
	}
	if l.Width != right+loopReach+margin {
		t.Errorf("the drawing is %d wide and cuts the loop", l.Width)
	}
}

func TestALongTitleWrapsToTwoLinesAndEndsWithAnEllipsis(t *testing.T) {
	nodes := []Node{
		{Title: "Typed bundle keys in the skills and both checkers and the parity cases of every rule", Status: "delivery prepared"},
		{Title: "Supercalifragilisticexpialidociousandmoreandmoreandmore", Status: "ready"},
		{Title: "Überprüfung der Abhängigkeiten zwischen Änderungen", Status: "waiting"},
		{Title: "", Status: "not found"},
		{Title: "Short", Status: "a status long enough to take two lines of the box"},
	}
	l := lay(t, nodes, []Edge{{0, 1}})
	if got := texts(l.Boxes[0].Title); len(got) != titleLines || !strings.HasSuffix(got[1], ellipsis) {
		t.Errorf("the long title is not cut after two lines: %q", got)
	}
	if joined := strings.Join(texts(l.Boxes[1].Title), ""); joined != nodes[1].Title {
		t.Errorf("the long word that fits two lines lost characters: %q", joined)
	}
	if len(l.Boxes[3].Title) != 0 || len(l.Boxes[3].Status) != 1 {
		t.Errorf("the box without a title is %+v", l.Boxes[3])
	}
	if len(l.Boxes[4].Status) != 2 || l.Boxes[4].Height <= l.Boxes[3].Height {
		t.Errorf("a long status does not wrap: %+v", l.Boxes[4])
	}
}

func TestAClippedLineDropsCharactersUntilTheEllipsisFits(t *testing.T) {
	if got := clip([]string{"a", "b"}, 2, 100, FontSize); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("clip of lines that fit: %q", got)
	}
	if got := clip([]string{"one", "mmmmm ", "three"}, 2, width("mmmm"+ellipsis, FontSize), FontSize); !reflect.DeepEqual(got, []string{"one", "mmmm" + ellipsis}) {
		t.Errorf("clip of a full line: %q", got)
	}
	if got := clip([]string{"one", "mmm", "three"}, 2, width("mm "+ellipsis, FontSize), FontSize); !reflect.DeepEqual(got, []string{"one", "mm" + ellipsis}) {
		t.Errorf("clip that cuts at a space: %q", got)
	}
	if got := clip([]string{"m", "m"}, 1, 1, FontSize); !reflect.DeepEqual(got, []string{ellipsis}) {
		t.Errorf("clip into no room: %q", got)
	}
}

func TestTheWidthOfATextCountsEachKindOfCharacter(t *testing.T) {
	for text, hundredths := range map[string]int{"": 0, "i": 30, "f": 40, "m": 88, "M": 96, "I": 32, "a": 60, "A": 74, "1": 64, "é": 100} {
		for _, size := range []int{FontSize, 12} {
			if got := width(text, size); got != (hundredths*size+99)/100 {
				t.Errorf("width(%q) at %d = %d", text, size, got)
			}
		}
	}
}

func TestAWordWiderThanALineBreaksAfterAHyphenBeforeItBreaksInsideAPart(t *testing.T) {
	for _, c := range []struct {
		text string
		room int
		want []string
	}{
		// A word that fits a line of its own stays whole.
		{"Notes of refund-api-k3ne", width("Notes of refund-", 12), []string{"Notes of", "refund-api-k3ne"}},
		{"Plain-directory records", width("Plain-directory", 12) - 1, []string{"Plain-", "directory", "records"}},
		{"Notes of refund-api-k3ne", width("refund-api-", 12), []string{"Notes of", "refund-api-", "k3ne"}},
		{"well- known", 200, []string{"well- known"}},
		{"a-mmmmmm", width("mmm", 12), []string{"a-", "mmm", "mmm"}},
		{"", 200, nil},
	} {
		if got := wrap(c.text, c.room, 12); !reflect.DeepEqual(got, c.want) {
			t.Errorf("wrap(%q, %d) = %q, want %q", c.text, c.room, got, c.want)
		}
	}
}

func TestWrapKeepsTheMostLinesAndCutsTheLastOne(t *testing.T) {
	room := width("Implementation", 12)
	if got := Wrap("Implementation notes 17", room, 2, 12); !reflect.DeepEqual(got, []string{"Implementation", "notes 17"}) {
		t.Errorf("a title of two lines: %q", got)
	}
	if got := Wrap("Implementation notes of the work items", room, 2, 12); len(got) != 2 || !strings.HasSuffix(got[1], ellipsis) || width(got[1], 12) > room {
		t.Errorf("a title of more than two lines: %q", got)
	}
}

// workflowView is the shape of the work items of the bundle
// plans/workflow-view: 13 items and 16 dependencies over ten layers.
var workflowView = struct {
	nodes []Node
	edges []Edge
}{
	nodes: []Node{
		{Title: "Change detection port", Status: "ready"},
		{Title: "Snapshot of a bundle in agent-cli", Status: "ready"},
		{Title: "Dependency graphs", Status: "ready"},
		{Title: "Key migration of the bundles in this repository", Status: "validated"},
		{Title: "Library derivations of the skills' rules", Status: "ready"},
		{Title: "Typed model and key contract", Status: "ready"},
		{Title: "Evaluation baselines of the changed skills", Status: "implemented"},
		{Title: "Tree check port with a git adapter", Status: "ready"},
		{Title: "Typed bundle keys in the skills and both checkers", Status: "ready"},
		{Title: "Typed family roadmap", Status: "ready"},
		{Title: "Version-control operations in the workflow skills", Status: "ready"},
		{Title: "Viewer pages", Status: "ready"},
		{Title: "The workflow serve command", Status: "ready"},
	},
	edges: []Edge{{1, 0}, {4, 1}, {11, 2}, {5, 4}, {8, 5}, {9, 5}, {3, 6}, {1, 7}, {10, 7}, {6, 8}, {6, 9}, {8, 10}, {12, 11}, {7, 11}, {1, 12}, {0, 12}},
}

func TestTheWorkItemsOfALargeBundleGetTenLayersWithoutACrossing(t *testing.T) {
	n, edges := len(workflowView.nodes), workflowView.edges
	l := lay(t, workflowView.nodes, edges)
	layer, _ := layers(n, edges, orient(n, edges, nil), nil)
	middles := map[int]int{}
	for i, b := range l.Boxes {
		// A box sits in the middle of its row, to the pixel.
		if m, seen := middles[layer[i]]; seen && (b.Y+b.Height/2-m > 1 || m-b.Y-b.Height/2 > 1) {
			t.Errorf("box %d leaves the middle of row %d", i, layer[i])
		}
		middles[layer[i]] = b.Y + b.Height/2
	}
	if len(middles) != 10 {
		t.Errorf("%d rows, want 10", len(middles))
	}
	v := verticesOf(layer, edges, make([]bool, len(edges)))
	rowsOf := order(v, nil)
	place := make([]int, len(v.layer))
	for _, row := range rowsOf {
		for i, x := range row {
			place[x] = i
		}
	}
	if n := crossings(v, rowsOf, place); n != 0 {
		t.Errorf("%d crossings", n)
	}
}

func TestARowKeepsItsGapsAndMovesAsNearAsItCanToTheWantedPlaces(t *testing.T) {
	for _, c := range []struct{ wanted, offsets, want []int }{
		{[]int{136, 136}, []int{0, 144}, []int{64, 208}},
		{[]int{0, 500}, []int{0, 144}, []int{0, 500}},
		{[]int{-3, -3}, []int{0, 4}, []int{-5, -1}},
	} {
		if got := fit(c.wanted, c.offsets); !reflect.DeepEqual(got, c.want) {
			t.Errorf("fit(%v, %v) = %v, want %v", c.wanted, c.offsets, got, c.want)
		}
	}
	for _, c := range [][3]int{{7, 2, 3}, {-7, 2, -4}, {-8, 2, -4}} {
		if got := floorDiv(c[0], c[1]); got != c[2] {
			t.Errorf("floorDiv(%d, %d) = %d", c[0], c[1], got)
		}
	}
}
