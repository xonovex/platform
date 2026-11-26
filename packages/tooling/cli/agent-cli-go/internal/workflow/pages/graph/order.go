package graph

import "slices"

// sweeps is the number of passes of the barycenter heuristic, alternately
// down and up; a bundle has a few dozen items at most, so a fixed number
// settles every layer.
const sweeps = 12

// order arranges the vertices of each layer from left to right. It starts
// from the order of the vertices, moves each vertex to the mean place of its
// neighbors in the layer above or below, and keeps the first arrangement that
// crosses the fewest edges. Means compare as fractions of whole numbers, so
// no rounding of the machine can change the result.
func order(v vertices) [][]int {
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
	}
	best, fewest := clone(rows), crossings(v, rows, place)
	for sweep := range sweeps {
		neighbors, from, to, step := v.above, 1, depth, 1
		if sweep%2 == 1 {
			neighbors, from, to, step = v.below, depth-2, -1, -1
		}
		for l := from; l != to; l += step {
			slices.SortStableFunc(rows[l], func(a, b int) int {
				sa, ca := mean(neighbors[a], place, place[a])
				sb, cb := mean(neighbors[b], place, place[b])
				return sa*cb - sb*ca
			})
			locate(rows[l])
		}
		if n := crossings(v, rows, place); n < fewest {
			best, fewest = clone(rows), n
		}
	}
	return best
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
