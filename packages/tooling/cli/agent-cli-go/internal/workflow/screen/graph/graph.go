// Package graph lays out a directed graph in layers, top to bottom or left to
// right, for the dependency graphs and the flow of the viewer. It draws
// nothing: it returns the boxes, the wrapped lines of text, the curves of the
// edges, the bands and the clusters in whole pixels, and the html package
// renders them. The layout is a pure function of the order of its input, so
// the same graph always gets the same picture.
package graph

import "cmp"

// Node is one node to draw: an eyebrow above the title, a title and a status
// below it, each wrapped to the width of a box. A node without an eyebrow has
// no line for it. Bar keeps a strip between the title and the status for a
// bar that the caller draws. Indent is the width in pixels that the caller
// draws on before the status, as the marks of a work item: the lines of the
// status start after it.
type Node struct {
	Eyebrow string
	Title   string
	Status  string
	Bar     bool
	Indent  int
}

// Edge leads from the node at index From to the node at index To of the list
// of nodes; the layout puts To in a later layer than From unless the edge
// closes a cycle or leads to an earlier band. Both indices name a node of the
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

// Box is the box of one node with its lines of text, or of one cluster with
// its title. Bar is the top left corner of the strip of a node with a bar,
// BarWidth wide and BarHeight high.
type Box struct {
	X        int
	Y        int
	Width    int
	Height   int
	Eyebrow  []Line
	Title    []Line
	Status   []Line
	Bar      Point
	BarWidth int
}

// Cubic is one cubic Bézier segment of a route, from the end of the segment
// before it.
type Cubic struct {
	C1  Point
	C2  Point
	End Point
}

// Route is the drawing of one edge: a curve that starts at Start, the three
// corners of the arrowhead at its end, and the point on the curve in its
// middle, where a label of the edge can sit: the middle of the lane of the
// middle dummy vertex when the edge crosses layers.
type Route struct {
	Start  Point
	Curves []Cubic
	Head   [3]Point
	Label  Point
}

// Direction is the way the layers follow each other.
type Direction int

const (
	// TopToBottom makes each layer a row, with the edges leaving the bottom of
	// a box and entering the top of the next.
	TopToBottom Direction = iota
	// LeftToRight makes each layer a column, with the edges leaving the right
	// side of a box and entering the left side of the next.
	LeftToRight
)

// Cluster is a set of nodes, by their indices, that stay next to each other
// in each layer and that the layout frames in one box with the title. A node
// belongs to one cluster at most.
type Cluster struct {
	Title   string
	Members []int
}

// Span is a stretch of the drawing in the direction of the layers: from Start
// for Size pixels, along x for LeftToRight and along y for TopToBottom.
type Span struct {
	Start int
	Size  int
}

// Options change the layout. Band gives the band of each node, a number from
// zero: the layers of a band follow those of every band with a lower number,
// a node takes the layer of the longest path to it over the edges inside its
// band, and an edge to an earlier band is laid out reversed. Without bands the
// layer of a node is the longest path over every edge. BoxWidth, LayerGap and
// NodeGap override the width of a box, the gap between two layers and the gap
// between two neighbors in a layer. Compact sets the text of the boxes in the
// small size, with less padding and one more line for the eyebrow and for the
// title. Fit is the width that a left to right drawing aims to stay within:
// the boxes take a width from MinBoxWidth to BoxWidth and the layers a gap
// from MinLayerGap to LayerGap, the largest that fit the number of layers.
// The zero Options lay out top to bottom with the default sizes.
type Options struct {
	Direction   Direction
	Band        []int
	Clusters    []Cluster
	BoxWidth    int
	LayerGap    int
	NodeGap     int
	Compact     bool
	Fit         int
	MinBoxWidth int
	MinLayerGap int
}

// Layout is the drawing of a graph: the size of the text that its lines
// assume, its size, one box for each node in the order of the nodes, one
// route for each edge in the order of the edges, one span for each band,
// which together cover the drawing, and one box for each cluster in the order
// of the clusters.
type Layout struct {
	FontSize int
	Width    int
	Height   int
	Boxes    []Box
	Routes   []Route
	Bands    []Span
	Clusters []Box
}

// The sizes of the drawing in pixels.
const (
	// FontSize is the size of the text that Line positions assume in a
	// drawing that is not compact.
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
	// clusterPad is the room between the frame of a cluster and its members,
	// and clusterHead the room for its title above them.
	clusterPad  = 8
	clusterHead = lineHeight + 2
	// ClusterTop is the height of the strip of a cluster frame above its
	// members, which holds the title.
	ClusterTop = clusterPad + clusterHead
	// BarHeight is the height of the strip of a node with a bar, and barGap
	// the room above and below it.
	BarHeight = 4
	barGap    = 3
)

// typeface is the sizes of the text of a box: the font size of the title and the
// status, that of the eyebrow, the most lines of the eyebrow and of the
// title, the height of a line, the distance from its top to its baseline, and
// the padding of the box around the text.
type typeface struct {
	size         int
	eyebrow      int
	eyebrowLines int
	titleLines   int
	line         int
	baseline     int
	padLeft      int
	padRight     int
	padY         int
	statusGap    int
}

// faceOf is the text of the default size, or of the compact size.
func faceOf(compact bool) typeface {
	if compact {
		return typeface{size: 12, eyebrow: 11, eyebrowLines: 2, titleLines: 3, line: 15, baseline: 11, padLeft: 8, padRight: 8, padY: 7, statusGap: 2}
	}
	return typeface{size: FontSize, eyebrow: FontSize, eyebrowLines: 1, titleLines: titleLines, line: lineHeight, baseline: baseline, padLeft: padX, padRight: padRight, padY: padY, statusGap: statusGap}
}

// fitted is the width of a box and the gap between two layers that keep a
// left to right drawing of that many layers within the width of Fit. The gap
// is a quarter of the room of one layer and the box takes the rest; when the
// box would be narrower than MinBoxWidth, the gap gives way first, down to
// MinLayerGap, and then the drawing is wider than Fit.
func fitted(layers int, o Options, width, gap int) (int, int) {
	if o.Fit == 0 || o.Direction != LeftToRight || layers < 2 {
		return width, gap
	}
	room := o.Fit - 2*margin
	gap = min(max(room/layers/4, o.MinLayerGap), gap)
	if (room-(layers-1)*gap)/layers < o.MinBoxWidth {
		gap = max((room-layers*o.MinBoxWidth)/(layers-1), o.MinLayerGap)
	}
	return min(max((room-(layers-1)*gap)/layers, o.MinBoxWidth), width), gap
}

// config is what the options resolve to.
type config struct {
	typeface
	lr       bool
	width    int
	layerGap int
	nodeGap  int
	clusters []Cluster
}

// Lay lays out the nodes in layers so that every edge that closes no cycle
// and leads to no earlier band points to a later layer, orders each layer to
// cross few edges with the members of each cluster together, and routes
// every edge, a self-reference included, as its own curve.
func Lay(nodes []Node, edges []Edge, o Options) Layout {
	if len(nodes) == 0 {
		return Layout{}
	}
	c := config{
		typeface: faceOf(o.Compact),
		lr:       o.Direction == LeftToRight,
		width:    cmp.Or(o.BoxWidth, boxWidth),
		layerGap: cmp.Or(o.LayerGap, rowGap),
		nodeGap:  cmp.Or(o.NodeGap, columnGap),
		clusters: o.Clusters,
	}
	up := orient(len(nodes), edges, o.Band)
	layer, starts := layers(len(nodes), edges, up, o.Band)
	v := verticesOf(layer, edges, up)
	group := groups(v, o.Clusters)
	rows := order(v, group)
	c.width, c.layerGap = fitted(len(rows), o, c.width, c.layerGap)
	return place(nodes, edges, up, v, rows, c, group, starts)
}

// groups gives each vertex the index of its cluster, or -1; nil when there is
// no cluster.
func groups(v vertices, clusters []Cluster) []int {
	if len(clusters) == 0 {
		return nil
	}
	out := make([]int, len(v.layer))
	for i := range out {
		out[i] = -1
	}
	for k, c := range clusters {
		for _, m := range c.Members {
			out[m] = k
		}
	}
	return out
}
