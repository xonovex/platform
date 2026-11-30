package snapshot

import (
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// View is everything the viewer shows of one valid read of a bundle: the
// typed model, which holds every document with its body, the facts the
// library derives from it, the phases, counts, attention list and flow that
// this package derives from those facts, the diagram files and the documents
// of extension types. At is the instant of the read.
type View struct {
	At         time.Time
	Model      workflow.Model
	Diagrams   []Diagram
	Extensions []Extension
	Items      []Item
	Packages   []Package
	Trace      Trace
	Provenance []provenance.Provenance
	Activity   []activity.Entry
	Counts     Counts
	Phases     []Phase
	Attention  []Attention
	Flow       Flow
}

// Item is one current work item: its progress and how far it has come, the
// tree check the caller made, its proof against the hash of that check, the
// class the view sorts that proof into, its next step and the state that
// step gives it.
type Item struct {
	Work     workflow.ConceptID
	Progress progress.Item
	Stage    progress.Stage
	Check    treecheck.Result
	Proof    progress.Proof
	Class    ProofClass
	Next     next.Next
	State    ItemState
}

// Package is one work package with its next step and the state that step
// gives it. ID is empty for the work items that have no package.
type Package struct {
	ID    workflow.ConceptID
	Next  next.Next
	State PackageState
}

// Trace holds the links of the library between what waits on a person and
// what answers it, between the success criteria and the close-out, and every
// relation that the documents record between them.
type Trace struct {
	Questions           []trace.Question
	PageCorrections     []trace.PageCorrection
	Findings            []trace.Finding
	ResearchCorrections []trace.ResearchCorrection
	Notes               []trace.Note
	Criteria            []trace.Criterion
	Links               []trace.Link
}

// build derives the view of the valid model of a read. The FIXME notes come
// from the source files, the only body text besides the outline that the view
// reads.
func build(m workflow.Model, read Read, now time.Time) View {
	source, checks := read.Source, read.Checks
	v := View{
		At:         now,
		Model:      m,
		Diagrams:   append([]Diagram{}, read.Diagrams...),
		Extensions: extensions(m, source),
		Trace: Trace{
			Questions:           trace.Questions(m),
			PageCorrections:     trace.PageCorrections(m),
			Findings:            trace.Findings(m),
			ResearchCorrections: trace.ResearchCorrections(m),
			Notes:               trace.Notes(m, body.Notes(source.Files)),
			Criteria:            trace.Criteria(m),
			Links:               trace.Links(m),
		},
		Provenance: provenance.All(m),
		Activity:   activity.Of(m),
	}
	hashes := make(map[workflow.ConceptID]progress.Current, len(checks))
	for id, check := range checks {
		hashes[id] = check.Current
	}
	for _, work := range current(m) {
		state := progress.Of(m, work)
		check := checks[work.ID]
		proof := state.Proof(check.Current)
		step := next.Item(m, work, check.Current)
		v.Items = append(v.Items, Item{Work: work.ID, Progress: state, Stage: state.Stage(), Check: check, Proof: proof, Class: classOf(proof), Next: step, State: itemStateOf(step)})
	}
	for _, p := range workpackage.Packages(m) {
		step := next.Package(m, p, hashes)
		v.Packages = append(v.Packages, Package{ID: p.ID(), Next: step, State: packageStateOf(step)})
	}
	v.Attention = attention(m, v)
	v.Counts = count(m, v)
	v.Phases = phases(m, v)
	v.Flow = flowOf(m, v.Trace.Findings)
	return v
}

// current lists the work items, not the work packages, that are not
// deprecated, in concept ID order.
func current(m workflow.Model) []workflow.WorkItem {
	var out []workflow.WorkItem
	for _, w := range m.WorkItems {
		if w.Kind == workflow.Item && w.Header.Status != workflow.Deprecated {
			out = append(out, w)
		}
	}
	return out
}
