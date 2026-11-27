// Package graph lays out a directed graph in layers, top to bottom, for the
// dependency graphs of the viewer. It draws nothing: it returns the boxes, the
// wrapped lines of text and the curves of the edges in whole pixels, and the
// html package renders them. The layout is a pure function of the order of its
// input, so the same graph always gets the same picture.
package graph

// Node is one node to draw: a title and a status, each wrapped to the width of
// a box.
type Node struct {
	Title  string
	Status string
}

// Edge leads from the node at index From to the node at index To of the list
// of nodes; the layout puts To below From. Both indices name a node of the
// list.
type Edge struct {
	From int
	To   int
}

// Point is a point in pixels from the top left corner of the drawing.
type Point struct {
	X int
	Y int
}

// Line is one line of text with the point where its baseline starts.
type Line struct {
	Text string
	At   Point
}

// Box is the box of one node with its lines of text.
type Box struct {
	X      int
	Y      int
	Width  int
	Height int
	Title  []Line
	Status []Line
}

// Cubic is one cubic Bézier segment of a route, from the end of the segment
// before it.
type Cubic struct {
	C1  Point
	C2  Point
	End Point
}

// Route is the drawing of one edge: a curve that starts at Start, and the
// three corners of the arrowhead at its end.
type Route struct {
	Start  Point
	Curves []Cubic
	Head   [3]Point
}

// Layout is the drawing of a graph: its size, one box for each node in the
// order of the nodes and one route for each edge in the order of the edges.
type Layout struct {
	Width  int
	Height int
	Boxes  []Box
	Routes []Route
}

// The sizes of the drawing in pixels.
const (
	// FontSize is the size of the text that Line positions assume.
	FontSize   = 14
	lineHeight = 18
	// titleLines is the most lines of a title that a box shows; the node
	// keeps the full title for the reader.
	titleLines = 2
	// boxWidth is the width of every box; a long title wraps to more lines.
	boxWidth   = 240
	padX       = 14
	padY       = 10
	statusGap  = 4
	margin     = 16
	columnGap  = 24
	rowGap     = 48
	headLength = 9
	headHalf   = 5
	loopReach  = 32
)

// Lay lays out the nodes in layers so that every edge that closes no cycle
// points down, orders each layer to cross few edges, and routes every edge,
// a self-reference included, as its own curve.
func Lay(nodes []Node, edges []Edge) Layout {
	if len(nodes) == 0 {
		return Layout{}
	}
	up := orient(len(nodes), edges)
	layer := layers(len(nodes), edges, up)
	v := verticesOf(layer, edges, up)
	rows := order(v)
	return place(nodes, edges, up, v, rows)
}
