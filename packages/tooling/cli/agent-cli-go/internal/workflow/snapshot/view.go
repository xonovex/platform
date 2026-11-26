package snapshot

import (
	"path"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
)

// View is everything the viewer shows of one valid read of a bundle: the
// typed model, which holds every document with its body, the facts the
// library derives from it, the phases, counts and attention list that this
// package derives from those facts, the diagram files and the documents of
// extension types. At is the instant of the read.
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
}

// Item is one current work item: how far it has come, the tree check the
// caller made, its proof against the hash of that check, the class the view
// sorts that proof into, and its next step.
type Item struct {
	Work  workflow.ConceptID
	Stage progress.Stage
	Check treecheck.Result
	Proof progress.Proof
	Class ProofClass
	Next  next.Next
}

// Package is one work package with its next step. ID is empty for the work
// items that have no package.
type Package struct {
	ID   workflow.ConceptID
	Next next.Next
}

// Trace holds the links of the library between what waits on a person and
// what answers it, and between criteria and decisions and what cites them.
type Trace struct {
	Questions           []trace.Question
	PageCorrections     []trace.PageCorrection
	Findings            []trace.Finding
	ResearchCorrections []trace.ResearchCorrection
	Notes               []trace.Note
	Criteria            []trace.Criterion
	Decisions           []trace.Decision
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
			Decisions:           trace.Decisions(m),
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
		v.Items = append(v.Items, Item{Work: work.ID, Stage: state.Stage(), Check: check, Proof: proof, Class: classOf(proof), Next: next.Item(m, work, check.Current)})
	}
	for _, p := range workpackage.Packages(m) {
		v.Packages = append(v.Packages, Package{ID: p.ID(), Next: next.Package(m, p, hashes)})
	}
	v.Attention = attention(m, v)
	v.Counts = count(m, v)
	v.Phases = phases(m, v)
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

// running reports a run in progress: a file of the bundle changed after the
// latest log entry, which a run writes when it ends, or the bundle has files
// and no log entry yet. The log and the generated index and log files are
// written as a run ends, so they do not count. A log instant carries whole
// seconds, so a file time counts by its whole seconds too.
func running(m workflow.Model, times map[string]time.Time) bool {
	latest, logged := activity.Latest(m)
	for file, at := range times {
		if name := path.Base(file); strings.HasPrefix(file, "log/") || name == "index.md" || name == "log.md" {
			continue
		}
		if !logged || at.Truncate(time.Second).After(latest) {
			return true
		}
	}
	return false
}
