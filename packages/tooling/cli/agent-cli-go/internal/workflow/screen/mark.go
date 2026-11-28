package screen

// Mark is the shape that stands beside a status word, so the status shows
// without its color. The set is closed: the HTML adapter has one drawing for
// each mark and for no other value. The word always stands with the mark,
// shown or for assistive technology only; the mark alone says nothing to a
// screen reader.
type Mark string

const (
	// MarkDone is a filled disc with a check: the step or the phase is done.
	MarkDone Mark = "done"
	// MarkAccepted is a ring with a check: done because a decision accepts
	// what failed.
	MarkAccepted Mark = "accepted"
	// MarkDue is a ring with a dot: the next action is here, and it is a
	// run or a person. A phase that needs the reader has this mark.
	MarkDue Mark = "due"
	// MarkFailing is a filled disc with a cross: a check fails.
	MarkFailing Mark = "failing"
	// MarkInProgress is a ring with one half filled: started and not done,
	// with nothing to do for the reader.
	MarkInProgress Mark = "in-progress"
	// MarkPending is an empty ring: not started, or not yet its turn.
	MarkPending Mark = "pending"
)
