package trace

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// LinkKind is what one recorded relation means.
type LinkKind string

// The link kinds, each with the key that records it. A link leads from the
// document upstream to the document downstream, which is not always the
// document that records it.
const (
	// Cites leads from a document that a source of the bundle names to the
	// document whose sources name it.
	Cites LinkKind = "cites"
	// Corrects leads from earlier research to the research that corrects it.
	Corrects LinkKind = "corrects"
	// Answers leads from research to a decision that answers its questions.
	Answers LinkKind = "answers"
	// Reviews leads from the plan to a critique of it.
	Reviews LinkKind = "reviews"
	// ClosesOut leads from the plan, or from the file of a work package, to
	// the close-out record.
	ClosesOut LinkKind = "closes-out"
	// Seeds leads from the close-out record to one of its follow-up seeds.
	Seeds LinkKind = "seeds"
	// Applies leads from a decision to a work item that applies it.
	Applies LinkKind = "applies"
	// WaitsOn leads from a decision to a work item that waits on it.
	WaitsOn LinkKind = "waits-on"
	// Accepts leads from a decision to a work item whose criteria it accepts.
	Accepts LinkKind = "accepts"
	// UsedInCode leads from a decision to the implementation notes that tie
	// it to code.
	UsedInCode LinkKind = "used-in-code"
	// Explains leads from a decision to an inline comment that explains it.
	Explains LinkKind = "explains"
	// Implements leads from a work item to its implementation notes.
	Implements LinkKind = "implements"
	// Validates leads from a work item to its verdict.
	Validates LinkKind = "validates"
	// Delivers leads from a work item to a commit message, a pull request
	// description or an inline comment of its delivery.
	Delivers LinkKind = "delivers"
	// CitesVerdict leads from a verdict to the pull request description that
	// cites it.
	CitesVerdict LinkKind = "cites-verdict"
	// DependsOn leads from the decision or work item that comes first to the
	// one that waits on it.
	DependsOn LinkKind = "depends-on"
	// Supersedes leads from the old decision to the new one.
	Supersedes LinkKind = "supersedes"
	// Revises leads from the source of a disposition of revising-plan to a
	// document that the disposition touched.
	Revises LinkKind = "revises"
	// PartOf leads from the file of a work package to a work item of it.
	PartOf LinkKind = "part-of"
)

// Link is one relation the bundle records, from the document upstream to the
// document downstream. Record is the document that records it, and Detail the
// IDs that the entries name: questions, criteria, sources, code locations or
// the items of dispositions. Seed is the index of a seed of the close-out for
// the kind Seeds, whose To is empty.
type Link struct {
	From, To workflow.ConceptID
	Kind     LinkKind
	Record   workflow.ConceptID
	Detail   []string
	Seed     int
}

// Links lists every link of the model, one for each (from, to, kind) and
// seed, in the order of From, To, Kind and Seed. A link whose end is empty or
// whose ends are the same document is no link. When several entries give the
// same link, its Record is the first document in concept ID order and type
// order that records it, and its Detail joins their details without repeats.
// A target that names no document stays a link, so the reader sees what is
// missing; a source resource and a disposition source are links only when
// they name a document of the bundle.
func Links(m workflow.Model) []Link {
	known := map[workflow.ConceptID]bool{}
	for _, d := range m.Documents() {
		known[d.ID] = true
	}
	var c collector
	for _, d := range m.Documents() {
		for _, s := range d.Header.Sources {
			if id, found := cited(d.ID, s.Resource, known); found {
				c.add(id, d.ID, Cites, d.ID, s.ID)
			}
		}
	}
	for _, r := range m.Research {
		for _, id := range r.Corrects {
			c.add(id, r.ID, Corrects, r.ID)
		}
	}
	for _, d := range m.Decisions {
		for _, a := range d.Answers {
			c.add(a.Research, d.ID, Answers, d.ID, a.Question)
		}
		for _, id := range d.DependsOn {
			c.add(id, d.ID, DependsOn, d.ID)
		}
		for _, id := range d.Blocks {
			c.add(d.ID, id, DependsOn, d.ID)
		}
		for _, id := range d.Supersedes {
			c.add(id, d.ID, Supersedes, d.ID)
		}
		c.add(d.ID, d.SupersededBy, Supersedes, d.ID)
		for _, a := range d.Accepts {
			c.add(d.ID, a.Work, Accepts, d.ID, a.Criterion)
		}
	}
	for _, x := range m.Critiques {
		c.add(x.Plan, x.ID, Reviews, x.ID)
	}
	for _, w := range m.WorkItems {
		c.add(w.Parent, w.ID, PartOf, w.ID)
		for _, id := range w.Decisions {
			c.add(id, w.ID, Applies, w.ID)
		}
		for _, id := range w.WaitsOn {
			c.add(id, w.ID, WaitsOn, w.ID)
		}
		for _, id := range w.DependsOn {
			c.add(id, w.ID, DependsOn, w.ID)
		}
	}
	for _, n := range m.ImplementationNotes {
		c.add(n.Work, n.ID, Implements, n.ID)
		for _, note := range n.DecisionNotes {
			c.add(note.Decision, n.ID, UsedInCode, n.ID, note.Location)
		}
	}
	for _, v := range m.Verdicts {
		c.add(v.Work, v.ID, Validates, v.ID)
	}
	for _, x := range m.CommitMessages {
		c.add(x.Work, x.ID, Delivers, x.ID)
	}
	for _, x := range m.PullRequests {
		c.add(x.Work, x.ID, Delivers, x.ID)
		c.add(x.Verdict, x.ID, CitesVerdict, x.ID)
	}
	for _, x := range m.InlineComments {
		c.add(x.Work, x.ID, Delivers, x.ID)
		c.add(x.Decision, x.ID, Explains, x.ID)
	}
	if x := m.CloseOut; x != nil {
		var criteria []string
		for _, checked := range x.Criteria {
			criteria = append(criteria, checked.SuccessCriterion)
		}
		c.add(x.Plan, x.ID, ClosesOut, x.ID, criteria...)
		c.add(x.Package, x.ID, ClosesOut, x.ID)
		for i := range x.Seeds {
			c.put(Link{From: x.ID, Kind: Seeds, Record: x.ID, Seed: i})
		}
	}
	for _, l := range m.LogEntries {
		if l.Skill != revisingPlan {
			continue
		}
		for _, d := range l.Dispositions {
			if source := workflow.ConceptID(d.Source); known[source] {
				for _, id := range d.Touched {
					c.add(source, id, Revises, l.ID, d.Item)
				}
			}
		}
	}
	return c.sorted()
}

// cited returns the document that a source resource of the document at id
// names: a path from the root of the bundle that starts with a slash, or a
// path relative to the directory of the document. A URL, a scope such as
// repository@revision:path, a path that leaves the bundle and a path to a file
// that is no document name none.
func cited(id workflow.ConceptID, resource string, known map[workflow.ConceptID]bool) (workflow.ConceptID, bool) {
	p, _, _ := strings.Cut(resource, "#")
	switch {
	case strings.Contains(p, ":"), strings.HasPrefix(p, "//"):
		return "", false
	case strings.HasPrefix(p, "/"):
		p = path.Clean(p[1:])
	default:
		p = path.Join(path.Dir(string(id)), p)
	}
	name, isMarkdown := strings.CutSuffix(p, ".md")
	target := workflow.ConceptID(name)
	return target, isMarkdown && known[target]
}

// collector gathers the links in the order of their records and merges the
// entries that give the same link.
type collector struct {
	links []Link
	index map[key]int
}

type key struct {
	from, to workflow.ConceptID
	kind     LinkKind
	seed     int
}

// add records the link from one document to another unless an end is empty
// or both ends are the same document. An empty detail adds no detail.
func (c *collector) add(from, to workflow.ConceptID, kind LinkKind, record workflow.ConceptID, detail ...string) {
	if from == "" || to == "" || from == to {
		return
	}
	var kept []string
	for _, d := range detail {
		if d != "" {
			kept = append(kept, d)
		}
	}
	c.put(Link{From: from, To: to, Kind: kind, Record: record, Detail: kept})
}

func (c *collector) put(l Link) {
	k := key{l.From, l.To, l.Kind, l.Seed}
	if c.index == nil {
		c.index = map[key]int{}
	}
	at, seen := c.index[k]
	if !seen {
		c.index[k] = len(c.links)
		c.links = append(c.links, l)
		return
	}
	for _, d := range l.Detail {
		if !slices.Contains(c.links[at].Detail, d) {
			c.links[at].Detail = append(c.links[at].Detail, d)
		}
	}
}

func (c *collector) sorted() []Link {
	slices.SortStableFunc(c.links, func(a, b Link) int {
		return cmp.Or(
			ecma.Compare(string(a.From), string(b.From)),
			ecma.Compare(string(a.To), string(b.To)),
			cmp.Compare(a.Kind, b.Kind),
			cmp.Compare(a.Seed, b.Seed),
		)
	})
	return c.links
}
