// Package snapshot is the pure core of the workflow viewer. It folds each read
// of a bundle, or of a family and its bundles, into one immutable Snapshot: the
// typed facts of the last valid read, the phases of the change, what needs the
// person and whether a run is writing to the bundle. The facts come from the
// workflow library; the rules here only group them and decide what is urgent.
// It reads nothing: the reader hands it every value, the time included.
package snapshot

import (
	"maps"
	"reflect"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// Read is one read of a bundle, as values.
type Read struct {
	// Path names the bundle as the request names it, with the member name
	// joined to it in a family.
	Path string
	// Name is the member name in a family, empty for a lone bundle.
	Name   string
	Source okf.Source
	Result bundle.Result
	// Times holds the modification time of each regular file of the bundle,
	// by its path relative to the bundle.
	Times map[string]time.Time
	// Checks holds the tree check of each item that the caller made for this
	// read; an item without an entry was not checked.
	Checks map[workflow.ConceptID]treecheck.Result
	// Diagrams holds the files of the diagrams directory in name order.
	Diagrams []Diagram
}

// FamilyRead is one read of a family. Roadmap is nil when a finding of the
// roadmap fails.
type FamilyRead struct {
	Path     string
	Roadmap  *workflow.Roadmap
	Findings []findings.Finding
	Members  []Read
}

// Checks holds the tree checks a caller made, by the path of the bundle as a
// Read names it and the work item.
type Checks map[string]map[workflow.ConceptID]treecheck.Result

// State tells what the latest read of a bundle or a roadmap yielded.
type State string

const (
	// Valid is a latest read without a finding that fails.
	Valid State = "valid"
	// OutOfDate is a latest read with a finding that fails after an earlier
	// valid read, whose facts the Snapshot keeps.
	OutOfDate State = "out-of-date"
	// Invalid is a read with a finding that fails and no earlier valid read,
	// so the Snapshot holds only the findings.
	Invalid State = "invalid"
)

func state(kept bool, since time.Time) State {
	switch {
	case !kept:
		return Invalid
	case !since.IsZero():
		return OutOfDate
	}
	return Valid
}

// Snapshot is what the viewer renders: one bundle, or the roadmap and the
// bundles of a family in the order of the roadmap. At is the instant of the
// read. A Snapshot is never changed; the next read yields a new one.
type Snapshot struct {
	Path    string
	At      time.Time
	Family  *Family
	Bundles []Bundle
}

// Family is the roadmap of a family. Roadmap is the roadmap of the last valid
// read, and Findings are the findings of the latest read.
type Family struct {
	Roadmap        *workflow.Roadmap
	Findings       []findings.Finding
	OutOfDateSince time.Time
}

// State tells what the latest read of the roadmap yielded.
func (f Family) State() State { return state(f.Roadmap != nil, f.OutOfDateSince) }

// Bundle is one bundle. View holds the facts of the last valid read and is
// nil when no read has been valid; Findings are the findings of the latest
// read. OutOfDateSince is the instant of the first read that failed after the
// read of View, and zero while the latest read is valid. RunChange is the
// instant of the newest change of a file that no log entry has followed, which
// a run writes to the bundle, and zero when none; RunInProgress reports it.
// times holds the file times of the latest read, so the next read can tell
// which files changed.
type Bundle struct {
	Path           string
	Name           string
	Findings       []findings.Finding
	OutOfDateSince time.Time
	RunChange      time.Time
	View           *View
	times          map[string]time.Time
}

// RunInProgress reports that a run writes to the bundle.
func (b Bundle) RunInProgress() bool { return !b.RunChange.IsZero() }

// State tells what the latest read of the bundle yielded.
func (b Bundle) State() State { return state(b.View != nil, b.OutOfDateSince) }

// OfBundle folds a read of a lone bundle at the instant now into the Snapshot
// before it, which is the zero Snapshot for the first read.
func OfBundle(previous Snapshot, read Read, now time.Time) Snapshot {
	return Snapshot{Path: read.Path, At: now, Bundles: []Bundle{fold(previous, read, now)}}
}

// OfFamily folds a read of a family at the instant now into the Snapshot
// before it. Each member keeps its own last valid read, and the roadmap keeps
// its last valid read the same way. The bundles follow the order of the
// changes of the roadmap; a bundle the roadmap does not list follows them in
// name order.
func OfFamily(previous Snapshot, read FamilyRead, now time.Time) Snapshot {
	family := Family{Roadmap: read.Roadmap, Findings: append([]findings.Finding{}, read.Findings...)}
	if read.Roadmap == nil && previous.Family != nil && previous.Family.Roadmap != nil {
		family.Roadmap, family.OutOfDateSince = previous.Family.Roadmap, since(previous.Family.OutOfDateSince, now)
	}
	byName := map[string]Bundle{}
	for _, member := range read.Members {
		byName[member.Name] = fold(previous, member, now)
	}
	out := Snapshot{Path: read.Path, At: now, Family: &family, Bundles: make([]Bundle, 0, len(read.Members))}
	if family.Roadmap != nil {
		for _, change := range family.Roadmap.Changes {
			if b, found := byName[change.Bundle]; found {
				out.Bundles = append(out.Bundles, b)
				delete(byName, change.Bundle)
			}
		}
	}
	for _, member := range read.Members {
		if b, found := byName[member.Name]; found {
			out.Bundles = append(out.Bundles, b)
		}
	}
	return out
}

// fold derives one bundle from its read, keeping the view of the same bundle
// in the previous Snapshot while the read fails.
func fold(previous Snapshot, read Read, now time.Time) Bundle {
	b := Bundle{Path: read.Path, Name: read.Name, Findings: append([]findings.Finding{}, read.Result.Findings...), times: maps.Clone(read.Times)}
	before, seen := previous.bundle(read.Path)
	if read.Result.Model != nil {
		view := build(*read.Result.Model, read, now)
		b.View = &view
	} else if seen && before.View != nil {
		b.View, b.OutOfDateSince = before.View, since(before.OutOfDateSince, now)
	}
	if b.View != nil && seen {
		latest, logged := activity.Latest(b.View.Model)
		b.RunChange = runChange(before.RunChange, latest, logged, changeOf(before.times, read.Times, previous.At))
	}
	return b
}

// since keeps the instant a state went out of date across the reads that
// follow, and starts it at now.
func since(previous, now time.Time) time.Time {
	if previous.IsZero() {
		return now
	}
	return previous
}

// Same reports whether two Snapshots show the same facts: they differ in
// nothing but the instants of their reads.
func Same(a, b Snapshot) bool {
	return reflect.DeepEqual(untimed(a), untimed(b))
}

// untimed is the Snapshot without the instants of its read.
func untimed(s Snapshot) Snapshot {
	s.At = time.Time{}
	bundles := make([]Bundle, len(s.Bundles))
	for i, b := range s.Bundles {
		if b.View != nil {
			view := *b.View
			view.At = time.Time{}
			b.View = &view
		}
		bundles[i] = b
	}
	s.Bundles = bundles
	return s
}

func (s Snapshot) bundle(path string) (Bundle, bool) {
	for _, b := range s.Bundles {
		if b.Path == path {
			return b, true
		}
	}
	return Bundle{}, false
}
