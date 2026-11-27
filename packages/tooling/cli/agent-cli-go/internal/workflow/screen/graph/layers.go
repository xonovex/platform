package graph

// orient reports for each edge whether the layout draws it against the order
// of the layers. An edge between two bands points against it when it leads to
// an earlier band. Inside a band, a depth first walk in the order of the nodes
// and of the edges finds the edges that close a cycle; turning those around
// leaves a graph without one, so every node gets a layer. A self-reference
// keeps its direction, since it has no layer to span.
func orient(n int, edges []Edge, band []int) []bool {
	up := make([]bool, len(edges))
	out := make([][]int, n)
	for i, e := range edges {
		switch {
		case e.From == e.To:
		case inBand(e, band):
			out[e.From] = append(out[e.From], i)
		default:
			up[i] = band[e.From] > band[e.To]
		}
	}
	const (
		unseen = iota
		open
		closed
	)
	state := make([]int, n)
	var visit func(v int)
	visit = func(v int) {
		state[v] = open
		for _, i := range out[v] {
			switch w := edges[i].To; state[w] {
			case unseen:
				visit(w)
			case open:
				up[i] = true
			}
		}
		state[v] = closed
	}
	for v := range n {
		if state[v] == unseen {
			visit(v)
		}
	}
	return up
}

// inBand reports whether an edge stays in one band; without bands every edge
// does.
func inBand(e Edge, band []int) bool { return band == nil || band[e.From] == band[e.To] }

// ends returns the upper and the lower node of an edge as the layout draws it.
func ends(e Edge, up bool) (int, int) {
	if up {
		return e.To, e.From
	}
	return e.From, e.To
}

// layers gives each node the length of the longest path that leads down to
// it over the edges inside its band, so a node sits one layer below the lowest
// node of its band that it follows. With bands, the layers of a band follow
// those of the bands before it, a band holds one layer more than its longest
// path, and starts holds the first layer of each band and then the number of
// layers; starts is nil without bands.
func layers(n int, edges []Edge, up []bool, band []int) (layer, starts []int) {
	above := make([][]int, n)
	for i, e := range edges {
		if e.From != e.To && inBand(e, band) {
			top, bottom := ends(e, up[i])
			above[bottom] = append(above[bottom], top)
		}
	}
	layer = make([]int, n)
	known := make([]bool, n)
	var of func(v int) int
	of = func(v int) int {
		if !known[v] {
			l := 0
			for _, u := range above[v] {
				l = max(l, of(u)+1)
			}
			layer[v], known[v] = l, true
		}
		return layer[v]
	}
	for v := range n {
		of(v)
	}
	if band == nil {
		return layer, nil
	}
	count := 0
	for _, b := range band {
		count = max(count, b+1)
	}
	size := make([]int, count)
	for v, b := range band {
		size[b] = max(size[b], layer[v])
	}
	starts = make([]int, count+1)
	for b := range count {
		starts[b+1] = starts[b] + size[b] + 1
	}
	for v, b := range band {
		layer[v] += starts[b]
	}
	return layer, starts
}

// vertices are the nodes of the graph followed by one dummy vertex for each
// layer that an edge crosses between its ends, which keeps a long edge out of
// the boxes it passes. nodes is the number of nodes, layer the layer of each
// vertex, chains the vertices of each edge from top to bottom, empty for a
// self-reference, and above and below the neighbors of each vertex.
type vertices struct {
	nodes  int
	layer  []int
	chains [][]int
	above  [][]int
	below  [][]int
}

func verticesOf(layer []int, edges []Edge, up []bool) vertices {
	v := vertices{nodes: len(layer), layer: append([]int{}, layer...), chains: make([][]int, len(edges))}
	for i, e := range edges {
		if e.From == e.To {
			continue
		}
		top, bottom := ends(e, up[i])
		chain := []int{top}
		for l := layer[top] + 1; l < layer[bottom]; l++ {
			chain = append(chain, len(v.layer))
			v.layer = append(v.layer, l)
		}
		v.chains[i] = append(chain, bottom)
	}
	v.above = make([][]int, len(v.layer))
	v.below = make([][]int, len(v.layer))
	for _, chain := range v.chains {
		for j := 1; j < len(chain); j++ {
			v.below[chain[j-1]] = append(v.below[chain[j-1]], chain[j])
			v.above[chain[j]] = append(v.above[chain[j]], chain[j-1])
		}
	}
	return v
}

// dummy reports whether a vertex is a dummy and not a node.
func (v vertices) dummy(x int) bool { return x >= v.nodes }
