package html

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

var (
	drawing   = regexp.MustCompile(`(?s)<svg class="dependency-graph__drawing" .*?</svg>`)
	textList  = regexp.MustCompile(`(?s)<h3 class="page-section__subtitle" id="[a-z-]+-text">.*?</ul>`)
	edgePath  = regexp.MustCompile(`<path class="dependency-graph__edge" d="M[0-9 C]+"/>`)
	arrowHead = regexp.MustCompile(`<polygon class="dependency-graph__head" points="[0-9, ]+"/>`)
	listItem  = regexp.MustCompile(`<li class="item-list__item">.*</li>`)
)

// goldenGraph saves the drawing and the text list of the one graph of a page
// as two golden files, and checks that both show the same graph: one edge
// path and one arrowhead for each edge, each node with its title and status
// in the drawing, and one list item for each node that names the nodes it
// depends on, so the list holds every edge once.
func goldenGraph(t *testing.T, name, page string, v *graphView, edges int) {
	t.Helper()
	svg, list := drawing.FindString(page), textList.FindString(page)
	if svg == "" || list == "" {
		t.Fatalf("%s has no graph:\n%s", name, page)
	}
	golden(t, "graphs/"+name+".svg", []byte(svg+"\n"))
	golden(t, "graphs/"+name+"-list.html", []byte(list+"\n"))
	if len(v.Edges) != edges || len(edgePath.FindAllString(svg, -1)) != edges || len(arrowHead.FindAllString(svg, -1)) != edges {
		t.Errorf("%s: %d edges in the view and %d paths in the drawing, want %d", name, len(v.Edges), len(edgePath.FindAllString(svg, -1)), edges)
	}
	items := listItem.FindAllString(list, -1)
	if len(items) != len(v.Nodes) || len(v.List) != len(v.Nodes) {
		t.Fatalf("%s: %d list items for %d nodes", name, len(items), len(v.Nodes))
	}
	named := 0
	for i, n := range v.Nodes {
		entry := v.List[i]
		bare := func(lines []graph.Line) string {
			var parts []string
			for _, l := range lines {
				parts = append(parts, l.Text)
			}
			return strings.ReplaceAll(strings.Join(parts, ""), " ", "")
		}
		if bare(n.Box.Title) != strings.ReplaceAll(entry.Name.Text, " ", "") || bare(n.Box.Status) != strings.ReplaceAll(entry.Status.Text, " ", "") || n.Tone != entry.Status.Tone {
			t.Errorf("%s: node %d draws %+v for %+v", name, i, n.Box, entry)
		}
		for _, line := range n.Box.Title {
			if !strings.Contains(svg, ">"+escaped(line.Text)+"</text>") {
				t.Errorf("%s: the drawing lacks the title line %q", name, line.Text)
			}
		}
		if !strings.Contains(items[i], ">"+escaped(entry.Status.Text)+"</span>") {
			t.Errorf("%s: list item %s lacks the status %q", name, items[i], entry.Status.Text)
		}
		named += len(entry.DependsOn)
	}
	if named != edges {
		t.Errorf("%s: the list names %d dependencies, want %d", name, named, edges)
	}
}

// escaped escapes a text as html/template does in the content of an element.
func escaped(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&#39;", `"`, "&#34;").Replace(s)
}

// pageGraph renders a page and returns it with the graph of its block.
func pageGraph(t *testing.T, s snapshot.Snapshot, p string, blocks func(site) []block) (string, *graphView) {
	t.Helper()
	for _, b := range blocks(siteOf(s, 7)) {
		if b.Graph != nil {
			return render(t, s, p), b.Graph
		}
	}
	t.Fatalf("%s has no block with a graph", p)
	return "", nil
}

func TestTheGraphsOfTheFixtureBundlesAndTheFamilyShowEveryEdgeOnceInTheDrawingAndTheList(t *testing.T) {
	r, f := refunds(t), shop(t)
	work := func(name string) func(site) []block {
		return func(s site) []block {
			b := s.bundles[0]
			if name != "" {
				b, _ = s.member(name)
			}
			return s.workBlocks(b)
		}
	}
	family := func(s site) []block { return s.familyPage().main.(familyPage).Blocks }
	for _, c := range []struct {
		name   string
		s      snapshot.Snapshot
		path   string
		blocks func(site) []block
		edges  int
	}{
		{"order-refunds", r, "/work/", work(""), 1},
		{"payments-api", f, "/payments-api/work/", work("payments-api"), 0},
		{"shop", f, "/", family, 1},
	} {
		page, v := pageGraph(t, c.s, c.path, c.blocks)
		goldenGraph(t, c.name, page, v, c.edges)
	}
}

// drawn renders a graph through the "dependencies" template alone.
func drawn(t *testing.T, d *dependencies) (string, *graphView) {
	t.Helper()
	v := d.view()
	var out bytes.Buffer
	if err := templates["section"].ExecuteTemplate(&out, "dependencies", v); err != nil {
		t.Fatal(err)
	}
	return out.String(), v
}

// workflowView is the work of the bundle plans/workflow-view: 13 work items
// and 16 dependencies over ten layers.
var workflowView = []struct {
	id, title string
	stage     value
	dependsOn []string
}{
	{"change-detection-wga3", "Change detection port", word("validated", positive), []string{"cli-snapshot-oj2g"}},
	{"cli-snapshot-oj2g", "Snapshot of a bundle in agent-cli", word("delivery prepared", positive), []string{"library-derivations-grhm"}},
	{"dependency-graphs-e5dp", "Dependency graphs", word("ready", positive), []string{"viewer-pages-uakt"}},
	{"key-migration-672g", "Key migration of the bundles in this repository", word("validated", positive), nil},
	{"library-derivations-grhm", "Library derivations of the skills' rules", word("validated", positive), []string{"library-parity-tz4d"}},
	{"library-parity-tz4d", "Typed model and key contract", word("validated", positive), []string{"typed-bundle-keys-tx6x", "typed-roadmap-okbb"}},
	{"skill-eval-baselines-g2wf", "Evaluation baselines of the changed skills", word("failing", risk), []string{"key-migration-672g"}},
	{"tree-check-port-3txn", "Tree check port with a git adapter", word("implemented", neutral), []string{"cli-snapshot-oj2g", "vcs-neutral-skills-k3ir"}},
	{"typed-bundle-keys-tx6x", "Typed bundle keys in the skills and both checkers", word("validated", positive), []string{"skill-eval-baselines-g2wf"}},
	{"typed-roadmap-okbb", "Typed family roadmap", word("validated", positive), []string{"skill-eval-baselines-g2wf"}},
	{"vcs-neutral-skills-k3ir", "Version-control operations in the workflow skills", word("validated", positive), []string{"typed-bundle-keys-tx6x"}},
	{"viewer-pages-uakt", "Viewer pages", word("implemented", neutral), []string{"workflow-serve-t6to", "tree-check-port-3txn"}},
	{"workflow-serve-t6to", "The workflow serve command", word("waiting", neutral), []string{"cli-snapshot-oj2g", "change-detection-wga3"}},
}

func TestTheGraphsOfALargeBundleLongTitlesAndNoEdgesShowEveryEdgeOnce(t *testing.T) {
	large := newDependencies("work-graph", "work item", "work items")
	for _, w := range workflowView {
		large.node(w.id, link(w.title, "/work/"+w.id), w.stage)
	}
	for _, w := range workflowView {
		for _, on := range w.dependsOn {
			large.depend(large.node(w.id, value{}, value{}), large.node(on, value{}, value{}))
		}
	}
	long := newDependencies("work-graph", "work item", "work items")
	first := long.node("a", link("Typed bundle keys in the skills and both checkers, with the parity cases of every rule that the recording-handoff skill states", "/work/a"), word("delivery prepared", positive))
	second := long.node("b", link("A title with a word wider than its box: Supercalifragilisticexpialidociousandevenlonger", "/work/b"), word("verified before its last change", attention))
	third := long.node("c", link("Überprüfung der Abhängigkeiten zwischen den Änderungen & <Werkzeugen>", "/work/c"), word("not in the bundle", attention))
	long.depend(second, first)
	long.depend(third, first)
	long.depend(third, second)
	none := newDependencies("change-graph", "change", "changes")
	for _, name := range []string{"payments-api", "checkout-ui", "refunds"} {
		none.node(name, link(name, "/"+name+"/"), word("Plan: done", positive))
	}
	for name, c := range map[string]struct {
		d     *dependencies
		edges int
	}{"workflow-view": {large, 16}, "long-titles": {long, 3}, "no-edges": {none, 0}} {
		page, v := drawn(t, c.d)
		goldenGraph(t, name, page, v, c.edges)
	}
}

func TestAnEdgeThatIsNamedTwiceIsDrawnOnceAndAGraphWithoutNodesIsNotDrawn(t *testing.T) {
	d := newDependencies("work-graph", "work item", "work items")
	a, b := d.node("a", text("A"), word("ready", positive)), d.node("b", text("B"), word("ready", positive))
	d.depend(b, a)
	d.depend(b, a)
	if again := d.node("a", text("other"), word("failing", risk)); again != a || len(d.nodes) != 2 || len(d.edges) != 1 {
		t.Errorf("nodes %+v, edges %+v", d.nodes, d.edges)
	}
	if v := newDependencies("work-graph", "work item", "work items").view(); v != nil {
		t.Errorf("an empty graph has the view %+v", v)
	}
}

func TestAWorkItemThatDependsOnADeprecatedOrAMissingItemDrawsBoth(t *testing.T) {
	s := refunds(t)
	m := &s.Bundles[0].View.Model
	for i, w := range m.WorkItems {
		if w.ID == "work/refund-email-c5rt" {
			m.WorkItems[i].DependsOn = []workflow.ConceptID{"work/refund-bundle-p4kg", "work/missing-zz9z"}
		}
	}
	page := render(t, s, "/work/")
	list := textList.FindString(page)
	for _, want := range []string{
		`<li class="item-list__item"><a href="/work/refund-email-c5rt">Refund email</a> <span class="badge badge--green">validated</span>: depends on <a href="/work/refund-bundle-p4kg">Refund package</a>, <code>work/missing-zz9z</code></li>`,
		`<li class="item-list__item"><a href="/work/refund-bundle-p4kg">Refund package</a> <span class="badge">deprecated</span>: depends on no other work item</li>`,
		`<li class="item-list__item"><code>work/missing-zz9z</code> <span class="badge badge--blue">not in the bundle</span>: depends on no other work item</li>`,
	} {
		if !strings.Contains(list, want) {
			t.Errorf("the text list lacks %s:\n%s", want, list)
		}
	}
	if svg := drawing.FindString(page); !strings.Contains(svg, ">work/missing-zz9z</text>") || len(edgePath.FindAllString(svg, -1)) != 3 {
		t.Errorf("the drawing lacks the missing item or an edge:\n%s", svg)
	}
}

func TestAFamilyWithoutAValidRoadmapDrawsNoGraph(t *testing.T) {
	if page := render(t, invalidRoadmap(t), "/"); strings.Contains(page, "dependency-graph") {
		t.Errorf("the family page draws dependencies it does not know:\n%s", page)
	}
}

func TestAChangeWhoseEveryPhaseIsNotStartedHasThatStatus(t *testing.T) {
	b := &bundle{Bundle: snapshot.Bundle{View: &snapshot.View{Phases: []snapshot.Phase{{Name: snapshot.Research, Status: snapshot.NotStarted}}}}}
	if got := changeStatus(b); got != word("not started", neutral) {
		t.Errorf("changeStatus %+v", got)
	}
}
