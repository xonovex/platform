package screen

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// LogEntry is the page of the log entry of one run: when it ran and what it
// did, the documents it touched and its dispositions.
type LogEntry struct {
	Record
	Summary      Summary
	Touched      Listing
	Dispositions Listing
}

// shownSkills is the number of skills that the summary of the log names; it
// counts the runs of the other skills together.
const shownSkills = 5

func (s site) logSection(b *bundle) content {
	runs := b.View.Activity
	if len(runs) == 0 {
		return content{body: LogSection{Empty: &Empty{Title: "No run", Text: one(text("Each run of a skill writes one entry to the log. The bundle has none yet."))}}}
	}
	var page LogSection
	var parts []NavEntry
	var days []BarRow
	for _, e := range runs {
		date := e.At.UTC().Format(time.DateOnly)
		id := "day-" + date
		if n := len(page.Days); n == 0 || page.Days[n-1].Fold.ID != id {
			page.Days = append(page.Days, Folded{
				// Only the newest day is open.
				Fold: Fold{ID: id, Title: date, Note: []Value{text("last run"), instant(e.At, s.snapshot.At)}, Open: len(page.Days) == 0},
				List: List{Caption: "The runs of " + date + ", the newest first", Columns: []Column{{"Time", Clock}, {"Run", Title}, {"Skill", Plain}, {"Action", Note}}, Groups: []ListGroup{{}}, Headless: true},
			})
			days = append(days, BarRow{Label: link(date, "#"+id)})
			parts = append(parts, part(date, id))
		}
		day := &page.Days[len(page.Days)-1]
		at := instant(e.At, s.snapshot.At)
		at.Text = e.At.UTC().Format("15:04 UTC")
		rows := &day.List.Groups[0].Rows
		*rows = append(*rows, ListRow{Cells: cells(one(at), one(b.link(e.Log.ID)), one(code(e.Log.Skill)), one(text(runActions[e.Log.Action]+" by "+origin(e.By))))})
		day.Fold.Count = count(len(*rows), "run", "runs")
		days[len(days)-1].Count = len(*rows)
	}
	last := runs[0]
	page.Summary = Summary{
		Stats: []Stat{{Label: "Last run", Words: one(b.link(last.Log.ID)), Note: []Value{instant(last.At, s.snapshot.At), text(", " + last.Log.Skill)}}},
		Bars: []BarList{
			bars(count(len(runs), "run", "runs")+" in "+count(len(days), "day", "days"), "runs", days),
			bars("Runs by skill", "runs", bySkill(runs)),
		},
	}
	return content{body: page, outline: parts}
}

// bars is a list of counts with the bar of each as its share of the largest.
func bars(title, unit string, rows []BarRow) BarList {
	top := 0
	for _, r := range rows {
		top = max(top, r.Count)
	}
	for i := range rows {
		rows[i].Bar = bar(rows[i].Count, top, unit)
	}
	return BarList{Title: title, Rows: rows}
}

// bySkill counts the runs of each skill, the skill with the most runs first
// and the name between skills of the same count. It names the first skills
// and counts the runs of the others in one row.
func bySkill(runs []activity.Entry) []BarRow {
	counts := map[string]int{}
	for _, e := range runs {
		counts[e.Log.Skill]++
	}
	var rows []BarRow
	for skill, n := range counts {
		rows = append(rows, BarRow{Label: code(skill), Count: n})
	}
	slices.SortFunc(rows, func(x, y BarRow) int {
		return cmp.Or(cmp.Compare(y.Count, x.Count), strings.Compare(x.Label.Text, y.Label.Text))
	})
	if len(rows) <= shownSkills {
		return rows
	}
	others := 0
	for _, r := range rows[shownSkills:] {
		others += r.Count
	}
	return append(rows[:shownSkills], BarRow{Label: text(count(len(rows)-shownSkills, "other skill", "other skills")), Count: others})
}

func (s site) logEntry(b *bundle, d document, l workflow.LogEntry) content {
	page := LogEntry{Record: s.record(b, d, nil,
		Fact{Label: "Authorization", Values: []Value{text(l.Authorization)}},
		Fact{Label: "Account", Values: []Value{text(l.Account)}},
	)}
	p := provenance.Of(d.meta)
	page.Summary.Stats = []Stat{
		{Label: "When", Words: one(instant(p.At, s.snapshot.At))},
		{Label: "Skill", Words: one(code(l.Skill))},
		{Label: "Action", Words: one(text(runActions[l.Action]))},
		{Label: "By", Words: one(text(origin(p.Written)))},
	}
	var parts []NavEntry
	if len(l.Touched) > 0 {
		var rows []ListRow
		for _, id := range l.Touched {
			kind := ""
			if other, found := b.documents[id]; found {
				kind = other.kind
			}
			rows = append(rows, ListRow{Cells: cells(one(b.link(id)), one(text(kind)))})
		}
		page.Touched = Listing{
			Section: Section{ID: "touched", Title: "Touched", Count: itoa(len(rows))},
			List:    List{Caption: "The documents that the run touched", Columns: []Column{{"Document", Title}, {"Kind", Plain}}, Groups: ungrouped(rows), Headless: true},
		}
		parts = append(parts, page.Touched.Section.entry())
	}
	if len(l.Dispositions) > 0 {
		var rows []ListRow
		for _, x := range l.Dispositions {
			rows = append(rows, ListRow{Cells: cells(one(text(x.Source+" "+x.Item)), one(text(spoken(x.Disposition))), one(text(x.Rationale)), joined(b.links(x.Touched)))})
		}
		page.Dispositions = Listing{
			Section: Section{ID: "dispositions", Title: "Dispositions", Count: itoa(len(rows))},
			List:    List{Caption: "What the run did with each waiting item", Columns: []Column{{"Item", Title}, {"Disposition", Note}, {"Rationale", Wide}, {"Touched", Wide}}, Groups: ungrouped(rows), Quiet: true},
		}
		parts = append(parts, page.Dispositions.Section.entry())
	}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}
