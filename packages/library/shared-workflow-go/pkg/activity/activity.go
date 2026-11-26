// Package activity answers what happened to a bundle: one entry for each typed
// log entry, saying which skill run did what to which documents, on whose
// authority, in the order of the generated log. It reads the typed model only.
package activity

import (
	"slices"
	"sort"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Entry is one skill run: its log entry, the actor that wrote it and the
// instant of the run.
type Entry struct {
	Log workflow.LogEntry
	By  provenance.Actor
	At  time.Time
}

// Touches reports whether the run changed a document.
func (e Entry) Touches(id workflow.ConceptID) bool { return slices.Contains(e.Log.Touched, id) }

// Of lists the runs of a bundle newest first, by generated.at compared as
// instants, with the concept ID in ascending order between runs of the same
// instant, the order of log.md.
func Of(m workflow.Model) []Entry {
	var out []Entry
	for _, log := range m.LogEntries {
		out = append(out, Entry{Log: log, By: provenance.ParseActor(log.Header.Generated.By), At: log.Header.Generated.At})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].At.Equal(out[j].At) {
			return out[i].At.After(out[j].At)
		}
		return ecma.Less(string(out[i].Log.ID), string(out[j].Log.ID))
	})
	return out
}

// For lists the runs that changed one document, newest first.
func For(m workflow.Model, id workflow.ConceptID) []Entry {
	var out []Entry
	for _, entry := range Of(m) {
		if entry.Touches(id) {
			out = append(out, entry)
		}
	}
	return out
}

// Latest returns the instant of the newest run, and false for a bundle
// without log entries.
func Latest(m workflow.Model) (time.Time, bool) {
	entries := Of(m)
	if len(entries) == 0 {
		return time.Time{}, false
	}
	return entries[0].At, true
}
