package screen

// Stat is one key number of a page under its label, as "Phases done", 7,
// "of 8". A stat is a count with an optional unit, or, when Words is set, a
// value in words: a link, a status word, an instant or a short text. A stat
// has no tone of its own; what needs the reader is not a stat.
type Stat struct {
	// Label says what the number counts, in sentence case.
	Label string
	// Count is the number. It shows when Words is empty, so zero is a count.
	Count int
	// Unit follows the count in smaller text, as "of 8" or "hours ago".
	Unit string
	// Words replaces the count with a value in words.
	Words []Value
	// Note is one optional short line below the value.
	Note string
}
