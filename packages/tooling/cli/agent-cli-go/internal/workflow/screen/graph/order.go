package graph

import (
	"cmp"
	"slices"
)

// sweeps is the number of passes of the barycenter heuristic, alternately
// down and up. The flow of the largest measured bundle, a hundred boxes with
// three hundred edges over twenty layers, settles in this fixed number too.
const sweeps = 12

// rank is where the barycenter heuristic moves a vertex: the mean place of its
// cluster, its cluster, then its own mean place, each mean a fraction.
type rank struct {
	sum, count       int
	cluster          int
	ownSum, ownCount int
}

func (a rank) compare(b rank) int {
	return cmp.Or(
		cmp.Compare(a.sum*b.count, b.sum*a.count),
		cmp.Compare(a.cluster, b.cluster),
		cmp.Compare(a.ownSum*b.ownCount, b.ownSum*a.ownCount),
	)
}

// order arranges the vertices of each layer from left to right. It starts
// from the order of the vertices, with the members of each cluster moved to
// the first of them, moves each vertex to the mean place of its neighbors in
// the layer above or below, or a member of a cluster to the mean place of the
// neighbors of every member in the layer, and keeps the first arrangement
// that crosses the fewest edges. Means compare as fractions of whole numbers,
// so no rounding of the machine can change the result. group is the cluster
// of each vertex, -1 for none, or nil without clusters.
func order(v vertices, group []int) [][]int {
	depth := 0
	for _, l := range v.layer {
		depth = max(depth, l+1)
	}
	rows := make([][]int, depth)
	for x, l := range v.layer {
		rows[l] = append(rows[l], x)
	}
	place := make([]int, len(v.layer))
	locate := func(row []int) {
		for i, x := range row {
			place[x] = i
		}
	}
	for _, row := range rows {
		locate(row)
		if group != nil {
			together(row, group, place)
			locate(row)
		}
	}
	best, fewest := clone(rows), crossings(v, rows, place)
	ranks := make([]rank, len(v.layer))
	for sweep := range sweeps {
		neighbors, from, to, step := v.above, 1, depth, 1
		if sweep%2 == 1 {
			neighbors, from, to, step = v.below, depth-2, -1, -1
		}
		for l := from; l != to; l += step {
			rankRow(rows[l], neighbors, place, group, ranks)
			slices.SortStableFunc(rows[l], func(a, b int) int { return ranks[a].compare(ranks[b]) })
			locate(rows[l])
		}
		if n := crossings(v, rows, place); n < fewest {
			best, fewest = clone(rows), n
		}
	}
	return best
}

// together moves the members of each cluster in a row to the place of the
// first of them, keeping every other order.
func together(row, group, place []int) {
	first := map[int]int{}
	key := make(map[int]int, len(row))
	for _, x := range row {
		key[x] = place[x]
		if k := group[x]; k >= 0 {
			if at, seen := first[k]; seen {
				key[x] = at
			} else {
				first[k] = place[x]
			}
		}
	}
	slices.SortStableFunc(row, func(a, b int) int { return cmp.Compare(key[a], key[b]) })
}

// rankRow sets the rank of each vertex of a row from the places of its
// neighbors; the members of a cluster share the mean of all their neighbors.
func rankRow(row []int, neighbors [][]int, place, group []int, ranks []rank) {
	pooled := map[int][2]int{}
	for _, x := range row {
		s, c := mean(neighbors[x], place, place[x])
		ranks[x] = rank{sum: s, count: c, cluster: -1, ownSum: s, ownCount: c}
		if group != nil && group[x] >= 0 {
			p := pooled[group[x]]
			pooled[group[x]] = [2]int{p[0] + s, p[1] + c}
		}
	}
	for _, x := range row {
		if group != nil && group[x] >= 0 {
			p := pooled[group[x]]
			ranks[x].sum, ranks[x].count, ranks[x].cluster = p[0], p[1], group[x]
		}
	}
}

// mean is the mean place of the neighbors as a fraction, or the vertex's own
// place when it has none, so it keeps its place.
func mean(neighbors, place []int, own int) (int, int) {
	if len(neighbors) == 0 {
		return own, 1
	}
	sum := 0
	for _, n := range neighbors {
		sum += place[n]
	}
	return sum, len(neighbors)
}

// crossings counts the pairs of edge segments between two adjacent layers
// that cross.
func crossings(v vertices, rows [][]int, place []int) int {
	n := 0
	for _, row := range rows {
		var top, bottom []int
		for _, x := range row {
			for _, y := range v.below[x] {
				top, bottom = append(top, place[x]), append(bottom, place[y])
			}
		}
		for i := range top {
			for j := i + 1; j < len(top); j++ {
				if (top[i]-top[j])*(bottom[i]-bottom[j]) < 0 {
					n++
				}
			}
		}
	}
	return n
}

func clone(rows [][]int) [][]int {
	out := make([][]int, len(rows))
	for i, row := range rows {
		out[i] = slices.Clone(row)
	}
	return out
}
