package screen

import (
	"reflect"
	"testing"
)

// repeated is a list of n equal values.
func repeated[T any](n int, value T) []T {
	out := make([]T, n)
	for i := range out {
		out[i] = value
	}
	return out
}

func TestTheSharesOfAMeterAddUpToTheWholeAndNoneIsUnderTheFloor(t *testing.T) {
	for name, c := range map[string]struct {
		counts []int
		want   []Percent
	}{
		"no count":                              {nil, nil},
		"one count":                             {[]int{17}, []Percent{10000}},
		"equal counts":                          {[]int{1, 1, 1, 1}, []Percent{2500, 2500, 2500, 2500}},
		"the first widest takes the remainder":  {[]int{1, 1, 1}, []Percent{3334, 3333, 3333}},
		"a small count gets the floor":          {[]int{99, 1}, []Percent{9700, 300}},
		"the widest gives up what a floor adds": {[]int{1, 200, 1, 98}, []Percent{300, 6134, 300, 3266}},
		"a count at the floor keeps its share":  {[]int{3, 97}, []Percent{300, 9700}},
	} {
		if got := shares(c.counts); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: shares %v, want %v", name, got, c.want)
		}
	}
}

func TestTheWidestSharesGiveUpInTurnAndStopAtTheFloor(t *testing.T) {
	// 20 counts just under the floor and 13 just over it: the floors add 30
	// hundredths, and no single share has that much over the floor.
	got := shares(append(repeated(20, 298), repeated(13, 310)...))
	var sum Percent
	atFloor := 0
	for _, share := range got {
		sum += share
		if share < meterFloor {
			t.Errorf("the share %d is under the floor", share)
		}
		if share == meterFloor {
			atFloor++
		}
	}
	if sum != whole || atFloor != 23 || got[20] != meterFloor || got[23] != 310 {
		t.Errorf("shares %v: sum %d, %d at the floor", got, sum, atFloor)
	}
}

func TestMoreCountsThanFloorsFitShareTheBarEvenly(t *testing.T) {
	got := shares(repeated(40, 1))
	if !reflect.DeepEqual(got, repeated(40, Percent(250))) {
		t.Errorf("shares %v", got)
	}
	uneven := shares(append([]int{1000}, repeated(40, 1)...))
	var sum Percent
	for _, share := range uneven {
		sum += share
	}
	if sum != whole || uneven[1] != whole/41 || uneven[0] != whole-40*(whole/41) {
		t.Errorf("shares %v: sum %d", uneven, sum)
	}
}

func TestAMeterHasASegmentForEachPartWithMembersAndALegendEntryForEachPart(t *testing.T) {
	parts := []MeterPart{
		{Word: word("to deliver", Attention), Count: 1, Note: "Prepare the delivery."},
		{Word: word("to validate", Attention), Count: 0},
		{Word: word("failing", Risk), Count: 2, URL: "#failing"},
		{Word: text("high"), Count: 1, Level: 3},
		{Word: text("withdrawn"), Count: -1},
	}
	m := NewMeter("Work items by state", parts)
	want := []MeterSegment{
		{Word: "to deliver", Count: 1, Tone: Attention, Start: 0, Width: 2500},
		{Word: "failing", Count: 2, Tone: Risk, Start: 2500, Width: 5000},
		{Word: "high", Count: 1, Level: 3, Start: 7500, Width: 2500},
	}
	if m.Label != "Work items by state" || !reflect.DeepEqual(m.Segments, want) || !reflect.DeepEqual(m.Parts, parts) {
		t.Errorf("the meter is %+v", m)
	}
}

func TestAMeterOfAnEmptySetHasNoSegment(t *testing.T) {
	if m := NewMeter("Work items by state", nil); m.Segments != nil || m.Parts != nil {
		t.Errorf("the meter of no part is %+v", m)
	}
	none := []MeterPart{{Word: word("delivered", Positive)}, {Word: word("failing", Risk)}}
	if m := NewMeter("Work items by state", none); m.Segments != nil || len(m.Parts) != 2 {
		t.Errorf("the meter of parts without members is %+v", m)
	}
	if r := NewMeterRow(text("Criteria"), Value{}, "0 of 0 criteria met", none); r.Segments != nil {
		t.Errorf("the row of parts without members is %+v", r)
	}
}

func TestAMeterRowShowsACountAgainstItsTotalWithTheRestAsTheTrack(t *testing.T) {
	title, state := link("Refund ledger", "/work/refund-ledger"), word("to validate", Attention)
	r := NewMeterRow(title, state, "13 of 17 criteria met", []MeterPart{
		{Word: word("met", Positive), Count: 13},
		{Word: text("not met"), Count: 4, Rest: true},
	})
	want := []MeterSegment{
		{Word: "met", Count: 13, Tone: Positive, Start: 0, Width: 7648},
		{Word: "not met", Count: 4, Rest: true, Start: 7648, Width: 2352},
	}
	if r.Title != title || r.State != state || r.Figure != "13 of 17 criteria met" || !reflect.DeepEqual(r.Segments, want) {
		t.Errorf("the row is %+v", r)
	}
}
