package screen

import "slices"

// Sequence is the place of a document page among the records of the list
// page of its section, in the order in which that page shows them: the name
// of the list page, its position, the number of records, and the records
// before and after it by title. Previous and Next have no URL at the ends
// of the list. A record that the list page folds keeps its position.
type Sequence struct {
	List     string
	Position int
	Total    int
	Previous Value
	Next     Value
}

// sequence is the place of a document among the records of the list page of
// its section, and nil for a document that the list page does not show as a
// record: the plan, the close-out, a work package and implementation notes.
func (s site) sequence(b *bundle, d document) *Sequence {
	if d.home == nil {
		return nil
	}
	all := records(s.sectionPage(b, d.home).body)
	url := b.documentURL(d.meta.ID)
	at := slices.IndexFunc(all, func(v Value) bool { return v.URL == url })
	if at < 0 {
		return nil
	}
	out := &Sequence{List: d.home.label, Position: at + 1, Total: len(all)}
	if at > 0 {
		out.Previous = all[at-1]
	}
	if at+1 < len(all) {
		out.Next = all[at+1]
	}
	return out
}

// records are the links to the document pages that a list page shows as its
// records, in the order in which it shows them, each one time. A page that
// lists no document has none.
func records(body any) []Value {
	var out []Value
	switch p := body.(type) {
	case Work:
		for _, pack := range p.Packages {
			for _, row := range pack.Rows {
				out = append(out, row.Title)
			}
		}
		for _, e := range p.Deprecated {
			out = append(out, e.Main[0])
		}
	case ResearchSection:
		out = p.Files.List.titles()
	case DecisionsSection:
		for _, card := range p.Open.Cards {
			out = append(out, card.Title)
		}
		out = append(append(out, p.Settled.List.titles()...), p.Deprecated.List.titles()...)
	case CritiqueSection:
		out = p.Critiques.List.titles()
	case ValidationSection:
		for _, row := range p.Rows {
			out = append(out, row.Verdict)
		}
		for _, e := range p.Earlier {
			out = append(out, e.Main[0])
		}
	case DeliverySection:
		for _, g := range p.Groups {
			for _, row := range g.Rows {
				out = append(append(append(out, row.Commits...), row.PullRequest...), row.Comments...)
			}
		}
	case LogSection:
		for _, day := range p.Days {
			out = append(out, day.List.titles()...)
		}
	case DiagramsSection:
		out = p.Extensions.List.titles()
	}
	seen := map[string]bool{}
	return slices.DeleteFunc(out, func(v Value) bool {
		again := v.URL == "" || seen[v.URL]
		seen[v.URL] = true
		return again
	})
}

// titles are the values that name the records of the list: the first value
// of the cell of each row in the column of the titles.
func (l List) titles() []Value {
	at := slices.IndexFunc(l.Columns, func(c Column) bool { return c.Kind == Title })
	if at < 0 {
		return nil
	}
	var out []Value
	for _, g := range l.Groups {
		for _, row := range g.Rows {
			out = append(out, row.Cells[at].Values[0])
		}
	}
	return out
}
