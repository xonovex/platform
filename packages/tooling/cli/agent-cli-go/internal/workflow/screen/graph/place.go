package graph

import (
	"cmp"
	"slices"
)

const (
	padRight = 10
	// baseline is the distance from the top of a line to its baseline.
	baseline = 13
)

// place gives every vertex its point: each layer is a row, or a column left
// to right, each box sits in the middle of the thickness of its layer and a
// dummy vertex is a lane between two boxes. The ends of the edges at one side
// of a box spread evenly along it, in the order of where they lead.
func place(nodes []Node, edges []Edge, up []bool, v vertices, rows [][]int, c config, group, starts []int) Layout {
	boxes := make([]Box, len(nodes))
	for i, n := range nodes {
		boxes[i] = boxOf(n, c.width, c.typeface)
	}
	breadth := func(x int) int {
		switch {
		case v.dummy(x):
			return 0
		case c.lr:
			return boxes[x].Height
		}
		return c.width
	}
	s := spacing{gap: c.nodeGap, group: group}
	if c.lr {
		s.head = clusterHead
	}
	centre := centres(v, rows, breadth, s)
	far := 0
	pos, thick := make([]int, len(rows)), make([]int, len(rows))
	at := margin
	for l, row := range rows {
		for _, x := range row {
			if !v.dummy(x) {
				thick[l] = max(thick[l], c.across(boxes[x]))
			}
		}
		pos[l] = at
		for _, x := range row {
			far = max(far, centre[x]+breadth(x)/2+s.trail(x))
			switch {
			case v.dummy(x):
			case c.lr:
				boxes[x] = moved(boxes[x], at+(thick[l]-boxes[x].Width)/2, centre[x]-boxes[x].Height/2)
			default:
				boxes[x] = moved(boxes[x], centre[x]-c.width/2, at+(thick[l]-boxes[x].Height)/2)
			}
		}
		at += thick[l] + c.layerGap
	}
	out := Layout{FontSize: c.size, Boxes: boxes, Routes: make([]Route, len(edges))}
	out.Width, out.Height = far+margin, at-c.layerGap+margin
	if c.lr {
		out.Width, out.Height = out.Height, out.Width
	}
	upper, lower := ports(v, boxes, centre, len(edges), c.lr)
	for i, e := range edges {
		if e.From == e.To {
			out.Routes[i] = loop(boxes[e.From])
			out.Width = max(out.Width, boxes[e.From].X+boxes[e.From].Width+loopReach+margin)
			continue
		}
		chain := v.chains[i]
		lanes := chain[1 : len(chain)-1]
		points := []Point{upper[i]}
		for _, d := range lanes {
			l := v.layer[d]
			points = append(points, c.point(centre[d], pos[l]), c.point(centre[d], pos[l]+thick[l]))
		}
		points = append(points, lower[i])
		label := Point{(upper[i].X + lower[i].X) / 2, (upper[i].Y + lower[i].Y) / 2}
		if len(lanes) > 0 {
			d := lanes[len(lanes)/2]
			label = c.point(centre[d], pos[v.layer[d]]+thick[v.layer[d]]/2)
		}
		if up[i] {
			slices.Reverse(points)
		}
		out.Routes[i] = curve(points, c.lr)
		out.Routes[i].Label = label
	}
	dx, dy := framed(&out, c.clusters, c.size)
	if starts != nil {
		delta, end := dy, out.Height
		if c.lr {
			delta, end = dx, out.Width
		}
		out.Bands = spans(starts, pos, thick, delta, end)
	}
	return out
}

// spacing is the room between neighbors in a layer: the gap, and around the
// members of a cluster the room of its frame, with the room of its title
// before them when the title takes room in the layer.
type spacing struct {
	gap   int
	group []int
	head  int
}

func (s spacing) of(x int) int {
	if s.group == nil {
		return -1
	}
	return s.group[x]
}

// between is the room from the vertex a to its next neighbor b.
func (s spacing) between(a, b int) int {
	room := s.gap
	if k := s.of(a); k >= 0 && k != s.of(b) {
		room += clusterPad
	}
	if k := s.of(b); k >= 0 && k != s.of(a) {
		room += clusterPad + s.head
	}
	return room
}

// lead and trail are the room of the frame before and after a member.
func (s spacing) lead(x int) int {
	if s.of(x) < 0 {
		return 0
	}
	return clusterPad + s.head
}

func (s spacing) trail(x int) int {
	if s.of(x) < 0 {
		return 0
	}
	return clusterPad
}

// across is the thickness of a box in the direction of the layers.
func (c config) across(b Box) int {
	if c.lr {
		return b.Width
	}
	return b.Height
}

// point is the point at a place along a layer and a place across the layers.
func (c config) point(along, across int) Point {
	if c.lr {
		return Point{across, along}
	}
	return Point{along, across}
}

// framed adds the frame of each cluster around its members, with its title
// in a font size clipped to one line, and moves the drawing by dx and dy so
// that every frame keeps the margin.
func framed(l *Layout, clusters []Cluster, size int) (dx, dy int) {
	if len(clusters) == 0 {
		return 0, 0
	}
	for _, c := range clusters {
		if len(c.Members) == 0 {
			l.Clusters = append(l.Clusters, Box{})
			continue
		}
		first := l.Boxes[c.Members[0]]
		left, top, right, bottom := first.X, first.Y, first.X+first.Width, first.Y+first.Height
		for _, m := range c.Members {
			b := l.Boxes[m]
			left, top = min(left, b.X), min(top, b.Y)
			right, bottom = max(right, b.X+b.Width), max(bottom, b.Y+b.Height)
		}
		f := Box{X: left - clusterPad, Y: top - clusterPad - clusterHead, Width: right - left + 2*clusterPad, Height: bottom - top + 2*clusterPad + clusterHead}
		room := f.Width - 2*clusterPad
		for _, s := range Wrap(c.Title, room, 1, size) {
			f.Title = append(f.Title, Line{Text: s, At: Point{f.X + clusterPad, f.Y + clusterPad + baseline}})
		}
		l.Clusters = append(l.Clusters, f)
		dx, dy = max(dx, margin-f.X), max(dy, margin-f.Y)
	}
	shift(l, dx, dy)
	for _, f := range l.Clusters {
		if f.Width > 0 {
			l.Width, l.Height = max(l.Width, f.X+f.Width+margin), max(l.Height, f.Y+f.Height+margin)
		}
	}
	return dx, dy
}

// shift moves everything in the drawing by dx and dy and grows it to match.
func shift(l *Layout, dx, dy int) {
	if dx == 0 && dy == 0 {
		return
	}
	p := func(q Point) Point { return Point{q.X + dx, q.Y + dy} }
	for i := range l.Boxes {
		l.Boxes[i] = moved(l.Boxes[i], dx, dy)
	}
	for i := range l.Clusters {
		if l.Clusters[i].Width > 0 {
			l.Clusters[i] = moved(l.Clusters[i], dx, dy)
		}
	}
	for i, r := range l.Routes {
		r.Start, r.Label = p(r.Start), p(r.Label)
		curves := make([]Cubic, len(r.Curves))
		for j, c := range r.Curves {
			curves[j] = Cubic{p(c.C1), p(c.C2), p(c.End)}
		}
		r.Curves = curves
		r.Head = [3]Point{p(r.Head[0]), p(r.Head[1]), p(r.Head[2])}
		l.Routes[i] = r
	}
	l.Width += dx
	l.Height += dy
}

// spans gives each band the stretch of the drawing from the middle of the gap
// before its first layer to the middle of the gap after its last, the first
// from the start of the drawing and the last to its end. delta is how far the
// drawing moved after the layers got their places.
func spans(starts, pos, thick []int, delta, end int) []Span {
	out := make([]Span, len(starts)-1)
	begin := 0
	for b := range out {
		stop := end
		if b+2 < len(starts) {
			last := starts[b+1] - 1
			stop = (pos[last]+thick[last]+pos[last+1])/2 + delta
		}
		out[b] = Span{Start: begin, Size: stop - begin}
		begin = stop
	}
	return out
}

// alignments is the number of passes that move the vertices of each row
// toward their neighbors, alternately in the row above and the row below,
// ending with the row above.
const alignments = 5

// centres gives each vertex the place of its centre along its layer. The
// layers start packed and centered on the widest; then each pass moves every
// vertex as near as it can to the mean place of its neighbors while the layer
// keeps its order and its gaps, so a dependent sits in line with what it
// follows. The drawing then moves to start at the margin.
func centres(v vertices, rows [][]int, breadth func(int) int, s spacing) []int {
	centre := make([]int, len(v.layer))
	offsets := make([][]int, len(rows))
	extent := func(l int) int {
		row := rows[l]
		first, last := row[0], row[len(row)-1]
		return s.lead(first) + offsets[l][len(row)-1] + breadth(first)/2 + breadth(last)/2 + s.trail(last)
	}
	widest := 0
	for l, row := range rows {
		offsets[l] = make([]int, len(row))
		for i := 1; i < len(row); i++ {
			offsets[l][i] = offsets[l][i-1] + breadth(row[i-1])/2 + s.between(row[i-1], row[i]) + breadth(row[i])/2
		}
		if len(row) > 0 {
			widest = max(widest, extent(l))
		}
	}
	for l, row := range rows {
		if len(row) == 0 {
			continue
		}
		span := extent(l)
		for i, x := range row {
			centre[x] = (widest-span)/2 + s.lead(row[0]) + breadth(row[0])/2 + offsets[l][i]
		}
	}
	for pass := range alignments {
		neighbors, from, to, step := v.above, 1, len(rows), 1
		if pass%2 == 1 {
			neighbors, from, to, step = v.below, len(rows)-2, -1, -1
		}
		for l := from; l != to; l += step {
			wanted := make([]int, len(rows[l]))
			for i, x := range rows[l] {
				wanted[i] = centre[x]
				if len(neighbors[x]) > 0 {
					sum := 0
					for _, n := range neighbors[x] {
						sum += centre[n]
					}
					wanted[i] = floorDiv(sum, len(neighbors[x]))
				}
			}
			for i, c := range fit(wanted, offsets[l]) {
				centre[rows[l][i]] = c
			}
		}
	}
	left := centre[0] - breadth(0)/2 - s.lead(0)
	for x, c := range centre {
		left = min(left, c-breadth(x)/2-s.lead(x))
	}
	for x := range centre {
		centre[x] += margin - left
	}
	return centre
}

// fit returns the places nearest to the wanted ones, in the least squares,
// that keep each place at least its offset from the first place: the pool
// adjacent violators algorithm over the wanted places less their offsets.
func fit(wanted, offsets []int) []int {
	type pool struct{ sum, count int }
	var pools []pool
	for i, w := range wanted {
		p := pool{w - offsets[i], 1}
		for len(pools) > 0 && pools[len(pools)-1].sum*p.count > p.sum*pools[len(pools)-1].count {
			last := pools[len(pools)-1]
			pools, p = pools[:len(pools)-1], pool{last.sum + p.sum, last.count + p.count}
		}
		pools = append(pools, p)
	}
	out := make([]int, 0, len(wanted))
	for _, p := range pools {
		for range p.count {
			out = append(out, floorDiv(p.sum, p.count)+offsets[len(out)])
		}
	}
	return out
}

// floorDiv divides and rounds down, also below zero.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}

// boxOf sizes the box of a node at the origin: its eyebrow, its title, the
// strip of its bar, then its status.
func boxOf(n Node, boxWidth int, f typeface) Box {
	room := boxWidth - f.padLeft - f.padRight
	b := Box{Width: boxWidth}
	y := f.padY
	lines := func(wrapped []string) []Line {
		var out []Line
		for _, s := range wrapped {
			out = append(out, Line{Text: s, At: Point{f.padLeft, y + f.baseline}})
			y += f.line
		}
		return out
	}
	b.Eyebrow = lines(Wrap(n.Eyebrow, room, f.eyebrowLines, f.eyebrow))
	b.Title = lines(Wrap(n.Title, room, f.titleLines, f.size))
	y += f.statusGap
	if n.Bar {
		b.Bar, b.BarWidth = Point{f.padLeft, y + barGap}, room
		y += BarHeight + 2*barGap
	}
	b.Status = lines(wrap(n.Status, room-n.Indent, f.size))
	for i := range b.Status {
		b.Status[i].At.X += n.Indent
	}
	b.Height = y + f.padY
	return b
}

// moved moves a box and its lines by x and y.
func moved(b Box, x, y int) Box {
	shift := func(lines []Line) []Line {
		if lines == nil {
			return nil
		}
		out := make([]Line, len(lines))
		for i, l := range lines {
			out[i] = Line{Text: l.Text, At: Point{l.At.X + x, l.At.Y + y}}
		}
		return out
	}
	b.X, b.Y = b.X+x, b.Y+y
	if b.BarWidth > 0 {
		b.Bar = Point{b.Bar.X + x, b.Bar.Y + y}
	}
	b.Eyebrow, b.Title, b.Status = shift(b.Eyebrow), shift(b.Title), shift(b.Status)
	return b
}

// end is one end of an edge at a side of a box, with the horizontal place of
// the vertex the edge leads to from there.
type end struct {
	edge   int
	toward int
}

// ports gives the point where each edge leaves its upper box, at the bottom
// of it or at its right side, and where it enters its lower box, at the top of
// it or at its left side.
func ports(v vertices, boxes []Box, centre []int, count int, lr bool) ([]Point, []Point) {
	bottoms, tops := make([][]end, len(boxes)), make([][]end, len(boxes))
	for i, chain := range v.chains {
		if len(chain) == 0 {
			continue
		}
		first, last := chain[0], chain[len(chain)-1]
		bottoms[first] = append(bottoms[first], end{i, centre[chain[1]]})
		tops[last] = append(tops[last], end{i, centre[chain[len(chain)-2]]})
	}
	upper, lower := make([]Point, count), make([]Point, count)
	spread := func(ends []end, b Box, side int, at []Point) {
		slices.SortStableFunc(ends, func(p, q end) int { return cmp.Compare(p.toward, q.toward) })
		for k, e := range ends {
			if lr {
				at[e.edge] = Point{side, b.Y + b.Height*(k+1)/(len(ends)+1)}
			} else {
				at[e.edge] = Point{b.X + b.Width*(k+1)/(len(ends)+1), side}
			}
		}
	}
	for i, b := range boxes {
		if lr {
			spread(bottoms[i], b, b.X+b.Width, upper)
			spread(tops[i], b, b.X, lower)
			continue
		}
		spread(bottoms[i], b, b.Y+b.Height, upper)
		spread(tops[i], b, b.Y, lower)
	}
	return upper, lower
}

// curve joins the points with segments that leave and reach each point
// vertically, or horizontally left to right, and puts the arrowhead at the
// last point.
func curve(points []Point, lr bool) Route {
	r := Route{Start: points[0]}
	for j := 1; j < len(points); j++ {
		p, q := points[j-1], points[j]
		if lr {
			mid := (p.X + q.X) / 2
			r.Curves = append(r.Curves, Cubic{C1: Point{mid, p.Y}, C2: Point{mid, q.Y}, End: q})
			continue
		}
		mid := (p.Y + q.Y) / 2
		r.Curves = append(r.Curves, Cubic{C1: Point{p.X, mid}, C2: Point{q.X, mid}, End: q})
	}
	last := r.Curves[len(r.Curves)-1]
	r.Head = head(last.End, last.C2)
	return r
}

// loop is the route of a self-reference: out of the right side of its box and
// back into it higher up.
func loop(b Box) Route {
	right := b.X + b.Width
	low, high := b.Y+b.Height*3/4, b.Y+b.Height/4
	c := Cubic{C1: Point{right + loopReach, low}, C2: Point{right + loopReach, high}, End: Point{right, high}}
	return Route{Start: Point{right, low}, Curves: []Cubic{c}, Head: head(c.End, c.C2), Label: Point{right + loopReach*3/4, (low + high) / 2}}
}

// head is the arrowhead at the tip of a route that arrives from the point
// from, which lies straight above, below or beside it.
func head(tip, from Point) [3]Point {
	dx, dy := cmp.Compare(tip.X, from.X), cmp.Compare(tip.Y, from.Y)
	base := Point{tip.X - dx*headLength, tip.Y - dy*headLength}
	return [3]Point{{base.X - dy*headHalf, base.Y + dx*headHalf}, tip, {base.X + dy*headHalf, base.Y - dx*headHalf}}
}
