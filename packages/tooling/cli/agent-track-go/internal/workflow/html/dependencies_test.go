package html

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

var (
	figure    = regexp.MustCompile(`(?s)<figure class="dependency-graph" aria-labelledby="([a-z0-9-]+)-caption" aria-describedby="([a-z0-9-]+)">.*?</figure>`)
	edgePath  = regexp.MustCompile(`<path class="dependency-graph__edge" data-done="(true|false)" d="M[0-9 C]+"/>`)
	arrowHead = regexp.MustCompile(`<polygon class="dependency-graph__head" data-done="(true|false)" points="[0-9, ]+"/>`)
	nodeTitle = regexp.MustCompile(`<title>([^<]*)</title>`)
	itemList  = regexp.MustCompile(`(?s)<div class="work-list" id="([a-z0-9-]+)">.*?</table>`)
	rowTitle  = regexp.MustCompile(`<a class="work-list__title" href="[^"]*">([^<]*)</a>`)
	rowNote   = regexp.MustCompile(`<p class="work-list__note">(.*?)</p>`)
)

// legendStart is where the legend of a drawn graph starts. The legend draws
// a sample of each sign, which is no edge and no node of the graph.
const legendStart = `<ul class="dependency-graph__legend">`

// drawn renders a graph through the "graph" template alone.
func drawn(t *testing.T, g *screen.Graph) string {
	t.Helper()
	var out bytes.Buffer
	if err := templates["work"].ExecuteTemplate(&out, "graph", g); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// edgesOf checks that a drawn graph has one path and one arrowhead for each
// edge, in the order of its edges and with their state, and one node for
// each node with its full title and status.
func edgesOf(t *testing.T, name, drawing string, g *screen.Graph) {
	t.Helper()
	drawing, _, _ = strings.Cut(drawing, legendStart)
	paths, heads := edgePath.FindAllStringSubmatch(drawing, -1), arrowHead.FindAllStringSubmatch(drawing, -1)
	if len(paths) != len(g.Edges) || len(heads) != len(g.Edges) {
		t.Fatalf("%s: %d paths and %d arrowheads for %d edges", name, len(paths), len(heads), len(g.Edges))
	}
	for i, e := range g.Edges {
		want := "false"
		if e.Done {
			want = "true"
		}
		if paths[i][1] != want || heads[i][1] != want {
			t.Errorf("%s: edge %d is drawn done=%s, want %s", name, i, paths[i][1], want)
		}
	}
	titles := nodeTitle.FindAllStringSubmatch(drawing, -1)
	if len(titles) != len(g.Nodes) {
		t.Fatalf("%s: %d nodes drawn for %d", name, len(titles), len(g.Nodes))
	}
	for i, n := range g.Nodes {
		if titles[i][1] != escaped(n.Label) {
			t.Errorf("%s: node %d is %q, want %q", name, i, titles[i][1], n.Label)
		}
	}
}

// escaped escapes a text as html/template does in the content of an element.
func escaped(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&#39;", `"`, "&#34;").Replace(s)
}

// TestTheGraphOfEachPackageShowsWhatItsItemListSays saves the graph of each
// package of the fixture pages as a golden file, and checks that the graph
// describes the item list of its package by id, that it stands before the
// list, that each item of the list is a node of the graph, and that the
// dependencies the notes of the rows name are the edges of the drawing that
// are not done.
func TestTheGraphOfEachPackageShowsWhatItsItemListSays(t *testing.T) {
	for _, c := range []struct {
		name string
		s    snapshot.Snapshot
		path string
	}{
		{"order-refunds", refunds(t), "/work/"},
		{"payments-api", shop(t), "/payments-api/work/"},
		{"loyalty-points", loyalty(t), "/work/"},
	} {
		page := rendered(t, c.s, c.path)
		lists := map[string]string{}
		for _, l := range itemList.FindAllStringSubmatch(page, -1) {
			lists[l[1]] = l[0]
		}
		figures := figure.FindAllStringSubmatch(page, -1)
		if len(figures) == 0 || len(figures) != len(lists) {
			t.Fatalf("%s: %d graphs for %d item lists", c.name, len(figures), len(lists))
		}
		var all bytes.Buffer
		for _, f := range figures {
			list, found := lists[f[2]]
			if !found {
				t.Errorf("%s: the graph %s describes %s, which is no item list", c.name, f[1], f[2])
				continue
			}
			drawing, named := f[0], 0
			if strings.Index(page, drawing) > strings.Index(page, list) {
				t.Errorf("%s: the graph %s stands after its item list", c.name, f[1])
			}
			for _, title := range rowTitle.FindAllStringSubmatch(list, -1) {
				if !strings.Contains(drawing, "<title>"+title[1]+": ") {
					t.Errorf("%s: the graph %s lacks the item %s", c.name, f[1], title[1])
				}
			}
			for _, note := range rowNote.FindAllStringSubmatch(list, -1) {
				named += strings.Count(note[1], "Depends on ")
				if strings.HasPrefix(note[1], "Waits on <") {
					named += strings.Count(note[1], "<a ") + strings.Count(note[1], "<code>")
				}
			}
			if paths := strings.Count(drawing, `<path class="dependency-graph__edge" data-done="false" d="M`) - strings.Count(drawing, `data-done="false" d="M1 6H28"`); paths != named {
				t.Errorf("%s: the graph %s draws %d edges that are not done and the rows name %d dependencies", c.name, f[1], paths, named)
			}
			all.WriteString(drawing + "\n")
		}
		golden(t, "graphs/"+c.name, all.Bytes())
	}
}

// workflowView is the work of the bundle plans/workflow-view: 13 work items
// and 16 dependencies over ten layers.
var workflowView = []struct {
	title, status string
	tone          screen.Tone
	dependsOn     []int
}{
	{"Change detection port", "delivered", screen.Positive, []int{1}},
	{"Snapshot of a bundle in agent-cli", "to apply", screen.Attention, []int{4}},
	{"Dependency graphs", "to implement", screen.Neutral, []int{11}},
	{"Key migration of the bundles in this repository", "delivered", screen.Positive, nil},
	{"Library derivations of the skills' rules", "delivered", screen.Positive, []int{5}},
	{"Typed model and key contract", "delivered", screen.Positive, []int{8, 9}},
	{"Evaluation baselines of the changed skills", "failing", screen.Risk, []int{3}},
	{"Tree check port with a git adapter", "to validate", screen.Attention, []int{1, 10}},
	{"Typed bundle keys in the skills and both checkers", "delivered", screen.Positive, []int{6}},
	{"Typed family roadmap", "delivered", screen.Positive, []int{6}},
	{"Version-control operations in the workflow skills", "delivered", screen.Positive, []int{8}},
	{"Viewer pages", "to validate", screen.Attention, []int{12, 7}},
	{"The workflow serve command", "waiting", screen.Neutral, []int{1, 0}},
}

// graphOf builds the graph of the nodes and the edges from each dependency
// to the node that depends on it, done when the dependency is delivered.
func graphOf(id string, nodes []screen.Node, dependsOn [][]int) *screen.Graph {
	g := &screen.Graph{ID: "graph-" + id, Caption: "Dependency graph of " + id, Summary: "what " + id + " holds", Describes: "items-" + id, Nodes: nodes}
	var shapes []graph.Node
	for i, n := range nodes {
		g.Nodes[i].Label = n.Title + ": " + n.Status + "."
		shapes = append(shapes, graph.Node{Title: n.Title, Status: n.Status})
	}
	var edges []graph.Edge
	for to, list := range dependsOn {
		for _, from := range list {
			edges = append(edges, graph.Edge{From: from, To: to})
			g.Edges = append(g.Edges, screen.Edge{Done: nodes[from].Tone == screen.Positive})
		}
	}
	g.Layout = graph.Lay(shapes, edges, graph.Options{})
	return g
}

func TestTheGraphsOfALargeBundleLongTitlesAndOtherPackagesShowEveryEdgeOnce(t *testing.T) {
	var nodes []screen.Node
	var dependsOn [][]int
	for i, w := range workflowView {
		nodes = append(nodes, screen.Node{URL: "/work/item-" + string(rune('a'+i)), Title: w.title, Status: w.status, Tone: w.tone})
		dependsOn = append(dependsOn, w.dependsOn)
	}
	long := []screen.Node{
		{URL: "/work/a", Title: "Typed bundle keys in the skills and both checkers, with the parity cases of every rule that the recording-handoff skill states", Status: "to deliver, accepted", Tone: screen.Attention, Marks: []screen.NodeMark{{Mark: screen.MarkDone, At: graph.Point{X: 30, Y: 50}}, {Mark: screen.MarkAccepted, At: graph.Point{X: 49, Y: 50}}}},
		{URL: "/work/b", Title: "A title with a word wider than its box: Supercalifragilisticexpialidociousandevenlonger", Status: "to validate", Tone: screen.Attention},
		{Title: "work/missing-zz9z", Status: "not in the bundle", Tone: screen.Attention},
		{URL: "/work/c", Title: "Überprüfung der Abhängigkeiten zwischen den Änderungen & <Werkzeugen>", Status: "delivered, in Other package", Tone: screen.Positive, External: "in Other package"},
	}
	for name, c := range map[string]struct {
		g     *screen.Graph
		edges int
	}{
		"workflow-view": {graphOf("workflow-view", nodes, dependsOn), 16},
		"long-titles":   {graphOf("long-titles", long, [][]int{{3}, {0, 2}, nil, nil}), 3},
		"no-edges":      {graphOf("no-edges", long[:2], [][]int{nil, nil}), 0},
	} {
		c.g.Open = c.edges > 0
		drawing := drawn(t, c.g)
		golden(t, "graphs/"+name, []byte(drawing))
		if len(c.g.Edges) != c.edges {
			t.Errorf("%s: %d edges, want %d", name, len(c.g.Edges), c.edges)
		}
		edgesOf(t, name, drawing, c.g)
		if open := strings.HasPrefix(drawing, `<details class="work-package__graph disclosure" id="graph-`+name+`" open>`); open != c.g.Open {
			t.Errorf("%s: the graph is open %v, want %v", name, open, c.g.Open)
		}
		if !strings.Contains(drawing, `Dependency graph <span class="work-package__graph-facts">what `+name+` holds</span></summary>`) || strings.Contains(drawing, legendStart) {
			t.Errorf("%s: the summary or the legend of a graph without keys is wrong:\n%s", name, drawing)
		}
	}
	marked := drawn(t, graphOf("long-titles", long, [][]int{nil, nil, nil, nil}))
	for _, want := range []string{
		`<svg class="dependency-graph__mark" x="30" y="50" width="16" height="16" viewBox="0 0 16 16"><svg class="status-mark" data-mark="done"`,
		`<svg class="dependency-graph__mark" x="49" y="50" width="16" height="16" viewBox="0 0 16 16"><svg class="status-mark" data-mark="accepted"`,
	} {
		if !strings.Contains(marked, want) {
			t.Errorf("the node lacks the mark %s:\n%s", want, marked)
		}
	}
	external := drawn(t, graphOf("long-titles", long, [][]int{nil, nil, nil, nil}))
	if !strings.Contains(external, `<a class="dependency-graph__node" href="/work/c" data-tone="positive" data-external="true">`) || !strings.Contains(external, `<g class="dependency-graph__node" data-tone="attention">`) {
		t.Errorf("the graph does not mark the item of another package or the missing item:\n%s", external)
	}
}

func TestTheLegendOfAGraphExplainsOnlyTheSignsThatTheGraphUses(t *testing.T) {
	entries := map[string]screen.GraphKeys{
		"The item waits on this dependency.":                             {Waits: true},
		"The dependency is done.":                                        {Done: true},
		"The item is failing.":                                           {Failing: true},
		"The item is in another package.":                                {External: true},
		"The three marks are the steps Implement, Validate and Deliver.": {Marks: true},
	}
	for sentence, keys := range entries {
		g := graphOf("keys", []screen.Node{{Title: "One", Status: "waiting"}}, [][]int{nil})
		g.Keys = keys
		drawing := drawn(t, g)
		if strings.Count(drawing, `<li class="dependency-graph__key">`) != 1 || !strings.Contains(drawing, sentence+"</li>") {
			t.Errorf("the legend of %+v is not the one entry %q:\n%s", keys, sentence, drawing)
		}
	}
	g := graphOf("keys", []screen.Node{{Title: "One", Status: "waiting"}}, [][]int{nil})
	g.Keys = screen.GraphKeys{Waits: true, Done: true, Failing: true, External: true, Marks: true}
	if drawing := drawn(t, g); strings.Count(drawing, `<li class="dependency-graph__key">`) != len(entries) || strings.Count(drawing, `aria-hidden="true"`) < len(entries) {
		t.Errorf("the legend of every sign is:\n%s", drawing)
	}
}
