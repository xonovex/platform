package screen

import (
	"cmp"
	"slices"
	"strings"
)

// findable is the number of records up to which a reader finds one by
// reading the list. A longer list has a Filter.
const findable = 12

// filterID is the id of the place of a Filter on its page. A link that sets
// a facet of the filter leads there.
const filterID = "find"

// Filter is the control that finds records in the lists that follow it on
// the page: a field for words and the facets that narrow the lists. Unit
// names the records, such as "decisions", and Total is their number. Empty
// is the sentence of a filter that no record matches, and More names the
// facets in one phrase.
type Filter struct {
	ID     string
	Label  string
	Unit   string
	Total  int
	Empty  string
	More   string
	Facets []Facet
}

// Facet is one fact of a record that narrows the lists: its key in the
// address of the page, its label, and the values that the records have.
type Facet struct {
	Key    string
	Label  string
	Values []FacetValue
}

// FacetValue is one value of a facet: its key, its word and the number of
// records that have it.
type FacetValue struct {
	Key   string
	Text  string
	Count int
}

// Trait is the value that one record has of a facet, as the keys of both,
// and the word of the value.
type Trait struct {
	Facet string
	Value string
	Text  string
}

// facet names a facet of a filter and the words of its values in their
// order on the page. A value that the order leaves out follows the named
// ones, the value of the most records first.
type facet struct {
	label string
	order []string
}

// facetKey is the key of a facet or of one of its values: its words in
// lower case with a hyphen between them.
func facetKey(words string) string { return strings.ToLower(slugOf(words)) }

// trait is the trait of a record that has the value of the facet with the
// label.
func trait(label, value string) Trait {
	return Trait{Facet: facetKey(label), Value: facetKey(value), Text: value}
}

// newFilter is the filter of the records whose traits are rows, and nil for
// records that a reader finds without one. singular and plural name a
// record. A facet that does not tell two records apart is left out.
func newFilter(singular, plural string, facets []facet, rows [][]Trait) *Filter {
	if len(rows) <= findable {
		return nil
	}
	f := &Filter{ID: filterID, Label: "Find a " + singular, Unit: plural, Total: len(rows), Empty: "No " + singular + " matches the filter."}
	var labels []string
	for _, each := range facets {
		if values := facetValues(each, rows); len(values) > 1 {
			f.Facets = append(f.Facets, Facet{Key: facetKey(each.label), Label: each.label, Values: values})
			labels = append(labels, strings.ToLower(each.label))
		}
	}
	if len(labels) > 0 {
		f.More = "Filter by " + joinAnd(labels)
	}
	return f
}

// facetValues counts the records of each value of the facet: the values of
// its order first, then the others, the value of the most records first and
// the word between values of the same count.
func facetValues(of facet, rows [][]Trait) []FacetValue {
	key := facetKey(of.label)
	place := map[string]int{}
	var values []FacetValue
	for _, traits := range rows {
		for _, t := range traits {
			if t.Facet != key {
				continue
			}
			at, found := place[t.Value]
			if !found {
				at = len(values)
				place[t.Value] = at
				values = append(values, FacetValue{Key: t.Value, Text: t.Text})
			}
			values[at].Count++
		}
	}
	rank := func(v FacetValue) int {
		if at := slices.Index(of.order, v.Text); at >= 0 {
			return at
		}
		return len(of.order)
	}
	slices.SortStableFunc(values, func(x, y FacetValue) int {
		if r := cmp.Compare(rank(x), rank(y)); r != 0 || rank(x) < len(of.order) {
			return r
		}
		return cmp.Or(cmp.Compare(y.Count, x.Count), strings.Compare(x.Text, y.Text))
	})
	return values
}

// has reports a filter that offers the facet with the label.
func (f *Filter) has(label string) bool {
	return f != nil && slices.ContainsFunc(f.Facets, func(each Facet) bool { return each.Key == facetKey(label) })
}
