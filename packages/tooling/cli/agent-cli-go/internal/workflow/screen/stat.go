package screen

import "time"

// Stat is one key number of a page under its label, as "Phases done", 7,
// "of 8". A stat is a count with an optional unit, or, when Words is set, a
// value in words: a link, a status word, an instant or a short text, or, when
// At is set, the age of an instant as a count with its unit. A stat has no
// tone of its own; what needs the reader is not a stat.
type Stat struct {
	// Label says what the number counts, in sentence case.
	Label string
	// Count is the number. It shows when Words is empty, so zero is a count.
	Count int
	// Unit follows the count in smaller text, as "of 8" or "hours ago".
	Unit string
	// Words replaces the count with a value in words.
	Words []Value
	// At is the instant whose age Count and Unit say. An age of less than a
	// minute has the count zero, which does not show, and says itself in Unit.
	At time.Time
	// Note is one optional short line below the value.
	Note []Value
}

// note is the note of a stat that says the words, and none for no words.
func note(words string) []Value {
	if words == "" {
		return nil
	}
	return one(text(words))
}
