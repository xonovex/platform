package screen

// Percent is a share of a whole in hundredths of a percent, so 2500 is 25
// percent. The shares of a meter are whole numbers, so they add up to the
// whole exactly.
type Percent int

const (
	// whole is the full width of a bar.
	whole Percent = 10000
	// meterFloor is the least width of a segment: one item of many stays
	// visible and takes a pointer.
	meterFloor Percent = 300
)

// MeterPart is one part of the set that a meter shows: a status word and the
// number of members that have it. NewMeter and NewMeterRow take the parts in
// the order of the bar.
type MeterPart struct {
	// Word names the part. Its tone gives the segment its color.
	Word Value
	// Count is the number of members. A part with no member has no segment
	// and keeps its entry in the legend.
	Count int
	// Rest marks the part of a total that the other parts do not count, as
	// the 4 criteria that are not met of 17. Its segment is the track of the
	// bar.
	Rest bool
	// Level puts a part whose word has no tone on a neutral scale of three
	// steps: 1 is the weakest and 3 the strongest. Zero is no level. The
	// legend shows a sample of the fill beside the word of such a part.
	Level int
	// Note is one optional sentence of the legend entry, as what the reader
	// does next for this state.
	Note string
	// URL makes the word of the legend entry a link, as to the group of the
	// same name on the page. Empty is no link.
	URL string
}

// MeterSegment is one segment of the bar of a meter: where it starts and
// how wide it is, in shares of the bar, with what its fill needs. Word and
// Count are the text that a pointer shows on the segment.
type MeterSegment struct {
	Word  string
	Count int
	Tone  Tone
	Rest  bool
	Level int
	Start Percent
	Width Percent
}

// Meter is a set by state as one bar of segments with its legend. The legend
// holds every word and count, so it is the text of the bar; Label names it
// for assistive technology, as "Work items by state". A meter without parts
// shows nothing, and one whose parts have no member shows its legend only.
type Meter struct {
	Label    string
	Segments []MeterSegment
	Parts    []MeterPart
}

// MeterRow is a meter in one row of a list: the title of the row, an
// optional state word, the bar, and the figure in words that says what the
// bar shows, as "3 of 5 work items delivered". The figure is the text of the
// bar, so a row has no legend.
type MeterRow struct {
	Title    Value
	State    Value
	Segments []MeterSegment
	Figure   string
}

// NewMeter builds the meter of the parts under the label of its legend.
// Every page builds its meters here, so one rule sets the widths.
func NewMeter(label string, parts []MeterPart) Meter {
	return Meter{Label: label, Segments: segments(parts), Parts: parts}
}

// NewMeterRow builds the row of a list with the bar of the parts. A count
// against its total is two parts: the counted one, and the rest with Rest
// set. A zero state shows no state word.
func NewMeterRow(title, state Value, figure string, parts []MeterPart) MeterRow {
	return MeterRow{Title: title, State: state, Segments: segments(parts), Figure: figure}
}

// segments gives each part that has members its segment, in the order of the
// parts. The widths add up to the whole bar.
func segments(parts []MeterPart) []MeterSegment {
	var out []MeterSegment
	var counts []int
	for _, p := range parts {
		if p.Count > 0 {
			out = append(out, MeterSegment{Word: p.Word.Text, Count: p.Count, Tone: p.Word.Tone, Rest: p.Rest, Level: p.Level})
			counts = append(counts, p.Count)
		}
	}
	var start Percent
	for i, width := range shares(counts) {
		out[i].Start, out[i].Width = start, width
		start += width
	}
	return out
}

// shares gives each count its share of the whole. A share is never under
// the floor, so a small count stays visible: the widest shares give up what
// the floor adds, down to the floor themselves. More counts than floors fit
// in the whole share the whole evenly as their floor.
func shares(counts []int) []Percent {
	if len(counts) == 0 {
		return nil
	}
	total := 0
	for _, n := range counts {
		total += n
	}
	floor := min(meterFloor, whole/Percent(len(counts)))
	out := make([]Percent, len(counts))
	var used Percent
	for i, n := range counts {
		out[i] = max(Percent(n)*whole/Percent(total), floor)
		used += out[i]
	}
	// A negative difference is what the division dropped: the widest share
	// takes it. A positive one is what the floor added.
	for used != whole {
		widest := 0
		for i := range out {
			if out[i] > out[widest] {
				widest = i
			}
		}
		give := min(used-whole, out[widest]-floor)
		out[widest] -= give
		used -= give
	}
	return out
}
