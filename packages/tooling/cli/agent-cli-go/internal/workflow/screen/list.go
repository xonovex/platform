package screen

import (
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Summary is the panel that opens a page of records: a result in words, one
// or two meters, a row of stats, lists of bars and one sentence that says
// one time what every record of the page shares.
type Summary struct {
	Result string
	Meters []TitledMeter
	Stats  []Stat
	Bars   []BarList
	Note   []Value
}

// TitledMeter is a meter below the title that says what it counts.
type TitledMeter struct {
	Title string
	Meter Meter
}

// BarList is a few counts, each with its label and a bar of its share of the
// largest count.
type BarList struct {
	Title string
	Rows  []BarRow
}

// BarRow is one count of a BarList. A row whose label is a link to the
// filter of the page sets the trait Sets in it.
type BarRow struct {
	Label Value
	Sets  Trait
	Count int
	Bar   []MeterSegment
}

// Section is the head of a part of a page: the id and the title of its
// heading, the count of what it lists, and one sentence about the whole
// part.
type Section struct {
	ID    string
	Title string
	Count string
	Note  []Value
}

// entry is the outline entry of the part.
func (s Section) entry() NavEntry { return part(s.Title, s.ID) }

// Fold is the head of a group that the reader opens and closes: its title,
// the count of what it lists and one sentence about the group. A group that
// asks something of the reader is open.
type Fold struct {
	ID    string
	Title string
	Count string
	Note  []Value
	Open  bool
}

// Column is one column of a List and the kind of its cells.
type Column struct {
	Text string
	Kind ColumnKind
}

// ColumnKind is what the cells of a column hold, which sets how they wrap.
type ColumnKind string

// The kinds of a column of a List.
const (
	// Plain cells hold short values.
	Plain ColumnKind = "plain"
	// Key cells hold the ID of the row.
	Key ColumnKind = "key"
	// Title is the column that names each record; its cell is the header of
	// its row.
	Title ColumnKind = "title"
	// Measure is a count with the bar of its share.
	Measure ColumnKind = "measure"
	// Number is a count.
	Number ColumnKind = "number"
	// Note is a short word or two.
	Note ColumnKind = "note"
	// Wide is a list of links.
	Wide ColumnKind = "wide"
	// Age is an instant shown as its age.
	Age ColumnKind = "age"
	// Clock is an instant shown as its time of day.
	Clock ColumnKind = "clock"
)

// List is a list of records as a table: the title column takes the room and
// each other column holds one short fact. Headless keeps the head row for
// assistive technology only, and Quiet sets the titles in small text.
type List struct {
	Caption  string
	Columns  []Column
	Groups   []ListGroup
	Headless bool
	Quiet    bool
}

// ListGroup is the rows of a List under one title; a group without a title
// has no title row. Level is the level of a severity that the title names.
type ListGroup struct {
	ID    string
	Title []Value
	Level int
	Count string
	Rows  []ListRow
}

// ListRow is one record of a List, with the traits that a filter matches.
type ListRow struct {
	ID     string
	Traits []Trait
	Cells  []ListCell
}

// ListCell is one cell of a ListRow: its words, or the result of a criterion
// in their place, the bar of a measure and the level of a severity word.
// None marks a count of zero, which shows quiet.
type ListCell struct {
	Values []Value
	Result *Result
	Bar    []MeterSegment
	Level  int
	None   bool
}

// Len is the number of records of the list.
func (l List) Len() int {
	n := 0
	for _, g := range l.Groups {
		n += len(g.Rows)
	}
	return n
}

// Listing is a part of a page that holds one List, below the filter of a
// list that is long.
type Listing struct {
	Section Section
	Filter  *Filter
	List    List
}

// traits are the traits of each record of the lists, in the order of the
// page.
func traits(lists ...List) [][]Trait {
	var out [][]Trait
	for _, l := range lists {
		for _, g := range l.Groups {
			for _, r := range g.Rows {
				out = append(out, r.Traits)
			}
		}
	}
	return out
}

// Folded is a group that folds and holds one List. Shared is the sentence
// that says one time what every row of the list has the same.
type Folded struct {
	Fold   Fold
	List   List
	Shared string
}

// Empty is what a page shows in place of its lists when it has no record.
type Empty struct {
	Title string
	Text  []Value
}

// cells makes one cell of each list of values.
func cells(values ...[]Value) []ListCell {
	out := make([]ListCell, len(values))
	for i, v := range values {
		out[i].Values = v
	}
	return out
}

// one is a list of one value.
func one(v Value) []Value { return []Value{v} }

// ungrouped is the groups of a list whose rows have no group title.
func ungrouped(rows []ListRow) []ListGroup { return []ListGroup{{Rows: rows}} }

// bar is the bar of a count as its share of the largest count of its
// column: the count in the strongest ink and the rest as the track.
func bar(n, top int, unit string) []MeterSegment {
	return NewMeter("", []MeterPart{{Word: text(unit), Count: n, Level: 3}, {Word: text("less than the largest"), Count: top - n, Rest: true}}).Segments
}

// measure is the cell of a count with its bar; rest follows the count, such
// as "of 11".
func measure(n, top int, unit, rest string) ListCell {
	c := ListCell{Values: one(text(itoa(n))), Bar: bar(n, top, unit), None: n == 0}
	if rest != "" {
		c.Values = append(c.Values, text(rest))
	}
	return c
}

// number is the cell of a count.
func number(n int) ListCell { return ListCell{Values: one(text(itoa(n))), None: n == 0} }

// The levels of the neutral scale of three steps.
const (
	levelLow = iota + 1
	levelMedium
	levelHigh
)

// severityLevel is the place of a severity on the neutral scale. A severity
// is not a failure, so it has no tone.
func severityLevel(s workflow.Severity) int {
	switch s {
	case workflow.SeverityHigh:
		return levelHigh
	case workflow.SeverityMedium:
		return levelMedium
	}
	return levelLow
}

// said is what the records of a list share: the origin that most of them
// have, in one sentence, and for each record the words of an origin that
// differs from it, nil for a record that agrees.
type said struct {
	Sentence string
	Differs  [][]Value
}

// sayOnce says one time who wrote the records and, for records that a person
// verifies, who verified them. The sentence names the origin that the most
// records share, the first of them when two origins are as frequent. noun
// names one record, such as "decision".
func sayOnce(noun string, metas []workflow.Meta, verified bool) said {
	if len(metas) == 0 {
		return said{}
	}
	type origin struct {
		written  string
		person   bool
		verified Value
	}
	origins := make([]origin, len(metas))
	shared := map[origin]int{}
	for i, m := range metas {
		p := provenance.Of(m)
		origins[i].written, origins[i].person = writer(p)
		if verified {
			origins[i].verified = verification(p)
		}
		shared[origins[i]]++
	}
	norm := origins[0]
	for _, o := range origins {
		if shared[o] > shared[norm] {
			norm = o
		}
	}
	out := said{Differs: make([][]Value, len(metas))}
	differ := false
	for i, o := range origins {
		if o.written != norm.written {
			out.Differs[i] = append(out.Differs[i], text("written by "+o.written))
		}
		if o.verified != norm.verified {
			out.Differs[i] = append(out.Differs[i], o.verified)
		}
		differ = differ || o != norm
	}
	which := "each " + noun
	if len(metas) == 1 {
		which = "the " + noun
	}
	subject := norm.written
	if !norm.person {
		subject = strings.ToUpper(subject[:1]) + subject[1:]
	}
	out.Sentence = subject + " wrote " + which
	switch {
	case !verified:
	case norm.verified.Tone == Positive:
		out.Sentence += " and " + strings.TrimPrefix(norm.verified.Text, "verified by ") + " verified it"
	case norm.verified.Tone == Attention:
		out.Sentence += ", and a person verified it before its last change"
	default:
		out.Sentence += ", and no person verified it"
	}
	if differ {
		out.Sentence += ", unless its row says otherwise"
	}
	out.Sentence += "."
	return out
}

// writer is who wrote a document, as the words that follow "written by",
// and whether a person wrote it: a person by name, "an agent" or "a process".
func writer(p provenance.Provenance) (string, bool) {
	switch p.Written.Kind {
	case provenance.Person:
		return p.Written.Name, true
	case provenance.Process:
		return "a process", false
	}
	return "an agent", false
}
