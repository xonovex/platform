package snapshot

import (
	"path"
	"strings"
	"time"
)

// change is the newest instant at which a file of a bundle, other than a log
// entry or a generated file, was written or removed between two reads. found
// is false when no such file changed.
type change struct {
	at    time.Time
	found bool
}

// changeOf compares the file times of two reads of one bundle. A file is
// changed when it is new or its time differs; a file that is gone changed
// after the earlier read at readAt. Instants carry whole seconds, as a log
// instant does. The log and the generated index and log files are written as
// a run ends, so they do not count.
func changeOf(before, after map[string]time.Time, readAt time.Time) change {
	var out change
	note := func(at time.Time) {
		if at = at.Truncate(time.Second); !out.found || at.After(out.at) {
			out = change{at: at, found: true}
		}
	}
	for file, at := range after {
		if prior, had := before[file]; counts(file) && (!had || !at.Equal(prior)) {
			note(at)
		}
	}
	for file := range before {
		if _, kept := after[file]; !kept && counts(file) {
			note(readAt)
		}
	}
	return out
}

// counts reports whether a change of the file shows a run in progress.
func counts(file string) bool {
	name := path.Base(file)
	return !strings.HasPrefix(file, "log/") && name != "index.md" && name != "log.md"
}

// runChange folds one read into the newest change that no log entry has
// followed: a change after the latest log entry, or in a bundle without one,
// replaces an older kept change, and a log entry at or after the kept change
// ends the run, because a run writes its log entry as it ends. The result is
// zero when no run is in progress.
func runChange(kept, latest time.Time, logged bool, c change) time.Time {
	if c.found && c.at.After(kept) && (!logged || c.at.After(latest)) {
		kept = c.at
	}
	if logged && !kept.IsZero() && !latest.Before(kept) {
		return time.Time{}
	}
	return kept
}
