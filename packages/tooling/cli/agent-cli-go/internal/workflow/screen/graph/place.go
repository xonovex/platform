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

// place gives every vertex its point: each layer is a row, each box sits in
// the middle of the height of its row and a dummy vertex is a lane between
// two boxes. The ends of the edges at one side of a box spread evenly along
// it, in the order of where they lead.
func place(nodes []Node, edges []Edge, up []bool, v vertices, rows [][]int) Layout {
	boxes := make([]Box, len(nodes))
	for i, n := range nodes {
		boxes[i] = boxOf(n)
	}
	breadth := func(x int) int {
		if v.dummy(x) {
			return 0
		}
		return boxWidth
	}
	centre := centres(v, rows, breadth)
	right := 0
	tops, heights := make([]int, len(rows)), make([]int, len(rows))
	y := margin
	for l, row := range rows {
		for _, x := range row {
			if !v.dummy(x) {
				heights[l] = max(heights[l], boxes[x].Height)
			}
		}
		tops[l] = y
		for _, x := range row {
			right = max(right, centre[x]+breadth(x)/2)
			if !v.dummy(x) {
				boxes[x] = moved(boxes[x], centre[x]-boxWidth/2, y+(heights[l]-boxes[x].Height)/2)
			}
		}
		y += heights[l] + rowGap
	}
	out := Layout{Width: right + margin, Height: y - rowGap + margin, Boxes: boxes, Routes: make([]Route, len(edges))}
	upper, lower := ports(v, boxes, centre, len(edges))
	for i, e := range edges {
		if e.From == e.To {
			out.Routes[i] = loop(boxes[e.From])
			out.Width = max(out.Width, boxes[e.From].X+boxWidth+loopReach+margin)
			continue
		}
		chain := v.chains[i]
		points := []Point{upper[i]}
		for _, d := range chain[1 : len(chain)-1] {
			l := v.layer[d]
			points = append(points, Point{centre[d], tops[l]}, Point{centre[d], tops[l] + heights[l]})
		}
		points = append(points, lower[i])
		if up[i] {
			slices.Reverse(points)
		}
		out.Routes[i] = curve(points)
	}
	return out
}

// alignments is the number of passes that move the vertices of each row
// toward their neighbors, alternately in the row above and the row below,
// ending with the row above.
const alignments = 5

// centres gives each vertex the horizontal place of its centre. The rows
// start packed and centered under the widest; then each pass moves every
// vertex as near as it can to the mean place of its neighbors while the row
// keeps its order and its gaps, so a dependent sits under what it follows.
// The drawing then moves to start at the margin.
func centres(v vertices, rows [][]int, breadth func(int) int) []int {
	centre := make([]int, len(v.layer))
	offsets := make([][]int, len(rows))
	widest := 0
	for l, row := range rows {
		offsets[l] = make([]int, len(row))
		for i := 1; i < len(row); i++ {
			offsets[l][i] = offsets[l][i-1] + breadth(row[i-1])/2 + columnGap + breadth(row[i])/2
		}
		widest = max(widest, offsets[l][len(row)-1]+breadth(row[0])/2+breadth(row[len(row)-1])/2)
	}
	for l, row := range rows {
		span := offsets[l][len(row)-1] + breadth(row[0])/2 + breadth(row[len(row)-1])/2
		for i, x := range row {
			centre[x] = (widest-span)/2 + breadth(row[0])/2 + offsets[l][i]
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
	left := centre[0] - breadth(0)/2
	for x, c := range centre {
		left = min(left, c-breadth(x)/2)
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

// boxOf sizes the box of a node at the origin: its title, then its status.
func boxOf(n Node) Box {
	room := boxWidth - padX - padRight
	b := Box{Width: boxWidth}
	y := padY
	lines := func(wrapped []string) []Line {
		var out []Line
		for _, s := range wrapped {
			out = append(out, Line{Text: s, At: Point{padX, y + baseline}})
			y += lineHeight
		}
		return out
	}
	b.Title = lines(clip(wrap(n.Title, room), titleLines, room))
	y += statusGap
	b.Status = lines(wrap(n.Status, room))
	b.Height = y + padY
	return b
}

// moved moves a box at the origin and its lines to x and y.
func moved(b Box, x, y int) Box {
	shift := func(lines []Line) []Line {
		out := make([]Line, len(lines))
		for i, l := range lines {
			out[i] = Line{Text: l.Text, At: Point{l.At.X + x, l.At.Y + y}}
		}
		return out
	}
	b.X, b.Y, b.Title, b.Status = x, y, shift(b.Title), shift(b.Status)
	return b
}

// end is one end of an edge at a side of a box, with the horizontal place of
// the vertex the edge leads to from there.
type end struct {
	edge   int
	toward int
}

// ports gives the point where each edge leaves its upper box, at the bottom
// of it, and where it enters its lower box, at the top of it.
func ports(v vertices, boxes []Box, centre []int, count int) ([]Point, []Point) {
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
	spread := func(ends []end, b Box, y int, at []Point) {
		slices.SortStableFunc(ends, func(p, q end) int { return cmp.Compare(p.toward, q.toward) })
		for k, e := range ends {
			at[e.edge] = Point{b.X + b.Width*(k+1)/(len(ends)+1), y}
		}
	}
	for i, b := range boxes {
		spread(bottoms[i], b, b.Y+b.Height, upper)
		spread(tops[i], b, b.Y, lower)
	}
	return upper, lower
}

// curve joins the points with segments that leave and reach each point
// vertically, and puts the arrowhead at the last point.
func curve(points []Point) Route {
	r := Route{Start: points[0]}
	for j := 1; j < len(points); j++ {
		p, q := points[j-1], points[j]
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
	return Route{Start: Point{right, low}, Curves: []Cubic{c}, Head: head(c.End, c.C2)}
}

// head is the arrowhead at the tip of a route that arrives from the point
// from, which lies straight above, below or beside it.
func head(tip, from Point) [3]Point {
	dx, dy := cmp.Compare(tip.X, from.X), cmp.Compare(tip.Y, from.Y)
	base := Point{tip.X - dx*headLength, tip.Y - dy*headLength}
	return [3]Point{{base.X - dy*headHalf, base.Y + dx*headHalf}, tip, {base.X + dy*headHalf, base.Y - dx*headHalf}}
}
