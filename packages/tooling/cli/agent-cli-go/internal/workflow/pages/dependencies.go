package pages

import (
	"slices"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/pages/graph"
)

// dependencies collects the dependency graph of a page: each node once, in
// the order it is first named, and each edge once. The drawing and the text
// list are both made from it, so they always show the same graph.
type dependencies struct {
	id     string
	noun   string
	plural string
	index  map[string]int
	nodes  []dependencyNode
	edges  []graph.Edge
}

// dependencyNode is one node: the value that names it, a link where it has a
// page, and its status word.
type dependencyNode struct {
	name   value
	status value
}

func newDependencies(id, noun, plural string) *dependencies {
	return &dependencies{id: id, noun: noun, plural: plural, index: map[string]int{}}
}

// node returns the index of the node of key, and adds it with its name and
// status when the graph does not have it yet.
func (d *dependencies) node(key string, name, status value) int {
	if i, found := d.index[key]; found {
		return i
	}
	d.index[key] = len(d.nodes)
	d.nodes = append(d.nodes, dependencyNode{name: name, status: status})
	return len(d.nodes) - 1
}

// depend records once that the node dependent depends on the node
// prerequisite. The edge leads from the prerequisite, so the drawing puts
// what comes first above what waits on it.
func (d *dependencies) depend(dependent, prerequisite int) {
	if e := (graph.Edge{From: prerequisite, To: dependent}); !slices.Contains(d.edges, e) {
		d.edges = append(d.edges, e)
	}
}

// graphView is a dependency graph as the "dependencies" template shows it: an
// inline SVG drawing and the same nodes and edges as a list.
type graphView struct {
	ID       string
	Caption  string
	Heading  string
	None     string
	FontSize int
	Width    int
	Height   int
	Edges    []edgeView
	Nodes    []nodeView
	List     []entryView
}

// edgeView is the path data of one edge and the points of its arrowhead.
type edgeView struct {
	Path string
	Head string
}

// nodeView is the box of one node with its band, its lines of text and the
// tone of its status.
type nodeView struct {
	Box  graph.Box
	Bar  int
	Tone tone
}

// entryView is one node of the text list with the nodes it depends on.
type entryView struct {
	Name      value
	Status    value
	DependsOn []value
}

// view lays out the graph, or returns nil for a graph without nodes.
func (d *dependencies) view() *graphView {
	if len(d.nodes) == 0 {
		return nil
	}
	nodes := make([]graph.Node, len(d.nodes))
	for i, n := range d.nodes {
		nodes[i] = graph.Node{Title: n.name.Text, Status: n.status.Text}
	}
	layout := graph.Lay(nodes, d.edges)
	v := &graphView{
		ID:       d.id,
		Caption:  "Dependency graph of " + count(len(d.nodes), d.noun, d.plural) + " and " + count(len(d.edges), "dependency", "dependencies") + ". An arrow leads from a " + d.noun + " to each " + d.noun + " that depends on it.",
		Heading:  "The dependency graph as text",
		None:     "depends on no other " + d.noun,
		FontSize: graph.FontSize,
		Width:    layout.Width,
		Height:   layout.Height,
	}
	for _, r := range layout.Routes {
		v.Edges = append(v.Edges, edgeView{Path: pathData(r), Head: pointList(r.Head[:])})
	}
	for i, n := range d.nodes {
		v.Nodes = append(v.Nodes, nodeView{Box: layout.Boxes[i], Bar: graph.Bar, Tone: n.status.Tone})
		entry := entryView{Name: n.name, Status: n.status}
		for _, e := range d.edges {
			if e.To == i {
				entry.DependsOn = append(entry.DependsOn, d.nodes[e.From].name)
			}
		}
		v.List = append(v.List, entry)
	}
	return v
}

// pathData is the SVG path data of a route.
func pathData(r graph.Route) string {
	out := []string{"M" + coordinates(r.Start)}
	for _, c := range r.Curves {
		out = append(out, "C"+coordinates(c.C1), coordinates(c.C2), coordinates(c.End))
	}
	return strings.Join(out, " ")
}

func pointList(points []graph.Point) string {
	out := make([]string, len(points))
	for i, p := range points {
		out[i] = strconv.Itoa(p.X) + "," + strconv.Itoa(p.Y)
	}
	return strings.Join(out, " ")
}

func coordinates(p graph.Point) string { return strconv.Itoa(p.X) + " " + strconv.Itoa(p.Y) }
