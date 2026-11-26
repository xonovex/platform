package graph

// orient reports for each edge whether the layout draws it upward. A depth
// first walk in the order of the nodes and of the edges finds the edges that
// close a cycle; turning those around leaves a graph without one, so every
// node gets a layer. A self-reference keeps its direction, since it has no
// layer to span.
func orient(n int, edges []Edge) []bool {
	out := make([][]int, n)
	for i, e := range edges {
		if e.From != e.To {
			out[e.From] = append(out[e.From], i)
		}
	}
	const (
		unseen = iota
		open
		closed
	)
	state := make([]int, n)
	up := make([]bool, len(edges))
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

// ends returns the upper and the lower node of an edge as the layout draws it.
func ends(e Edge, up bool) (int, int) {
	if up {
		return e.To, e.From
	}
	return e.From, e.To
}

// layers gives each node the length of the longest path that leads down to
// it, so a node sits one layer below the lowest node it follows.
func layers(n int, edges []Edge, up []bool) []int {
	above := make([][]int, n)
	for i, e := range edges {
		if e.From != e.To {
			top, bottom := ends(e, up[i])
			above[bottom] = append(above[bottom], top)
		}
	}
	layer := make([]int, n)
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
	return layer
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
