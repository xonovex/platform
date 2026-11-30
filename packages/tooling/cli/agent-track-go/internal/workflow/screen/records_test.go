package screen

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

const (
	agent = "settling-questions/7.0.0"
	dana  = "human:dana"
)

// at is an instant of November 2026 in UTC.
func at(day, hour, minute int) time.Time {
	return time.Date(2026, time.November, day, hour, minute, 0, 0, time.UTC)
}

// meta is the header of a document that by wrote at an instant and that the
// events verified.
func meta(id, title, by string, written time.Time, verified ...workflow.Event) workflow.Meta {
	return workflow.Meta{ID: workflow.ConceptID(id), Header: workflow.Header{Title: title, Generated: workflow.Event{By: by, At: written}, Verified: verified}}
}

// viewed is the site and the index of one bundle with a view built in
// memory, read at now.
func viewed(v snapshot.View) (site, *bundle) {
	s := siteOf(snapshot.Snapshot{At: now, Bundles: []snapshot.Bundle{{View: &v}}})
	return s, s.bundles[0]
}

// titles are the texts of the first value of the first cell of each row.
func titles(rows []ListRow) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Cells[0].Values[0].Text)
	}
	return out
}

func TestTheSettledDecisionsAreGroupedByTheDayOfSettlingTheNewestFirst(t *testing.T) {
	verifiedAt := func(day, hour int) workflow.Event { return workflow.Event{By: dana, At: at(day, hour, 0)} }
	settled := func(m workflow.Meta) workflow.Decision { return workflow.Decision{Meta: m, State: workflow.Settled} }
	// The last verification of Alpha is on the tenth in UTC and on the
	// eleventh in its own zone.
	late := workflow.Event{By: dana, At: time.Date(2026, time.November, 11, 0, 30, 0, 0, time.FixedZone("east", 2*60*60))}
	_, b := viewed(snapshot.View{Model: workflow.Model{
		Decisions: []workflow.Decision{
			settled(meta("decisions/alpha", "Alpha", agent, at(9, 10, 0), verifiedAt(9, 12), late)),
			settled(meta("decisions/charlie", "Charlie", agent, at(9, 10, 0), verifiedAt(10, 9))),
			settled(meta("decisions/echo", "Echo", agent, at(9, 10, 0))),
			settled(meta("decisions/bravo", "Bravo", agent, at(9, 10, 0), verifiedAt(10, 8))),
			settled(meta("decisions/delta", "Delta", agent, at(9, 10, 0), verifiedAt(12, 8))),
		},
		WorkItems: []workflow.WorkItem{
			{Meta: meta("work/one", "One", agent, at(9, 10, 0)), Decisions: []workflow.ConceptID{"decisions/alpha", "decisions/bravo", "decisions/charlie"}},
			{Meta: meta("work/two", "Two", agent, at(9, 10, 0)), Decisions: []workflow.ConceptID{"decisions/bravo", "decisions/charlie"}},
		},
	}})
	s := site{}
	page := s.decisionsSection(b).body.(DecisionsSection)
	groups := page.Settled.List.Groups
	if len(groups) != 3 {
		t.Fatalf("%d groups of settled decisions", len(groups))
	}
	for i, want := range []struct {
		id, title, count string
		rows             []string
	}{
		{"settled-2026-11-12", "Settled on 2026-11-12", "1 decision", []string{"Delta"}},
		{"settled-2026-11-10", "Settled on 2026-11-10", "3 decisions", []string{"Bravo", "Charlie", "Alpha"}},
		{"settled-2026-11-09", "Settled on 2026-11-09", "1 decision", []string{"Echo"}},
	} {
		g := groups[i]
		if g.ID != want.id || !reflect.DeepEqual(g.Title, one(text(want.title))) || g.Count != want.count || !reflect.DeepEqual(titles(g.Rows), want.rows) {
			t.Errorf("group %d is %q %+v %q with %v, want %+v", i, g.ID, g.Title, g.Count, titles(g.Rows), want)
		}
	}
	if got := page.Settled.Section; got.ID != "settled" || got.Count != "5" {
		t.Errorf("the settled part is %+v", got)
	}
}

func TestADecisionIsSettledAtItsLastVerificationOrAtItsGeneration(t *testing.T) {
	for name, c := range map[string]struct {
		m    workflow.Meta
		want time.Time
	}{
		"no verification":   {meta("decisions/a", "A", agent, at(9, 10, 0)), at(9, 10, 0)},
		"one verification":  {meta("decisions/a", "A", agent, at(9, 10, 0), workflow.Event{By: dana, At: at(10, 8, 0)}), at(10, 8, 0)},
		"the later of two":  {meta("decisions/a", "A", agent, at(9, 10, 0), workflow.Event{By: dana, At: at(12, 8, 0)}, workflow.Event{By: dana, At: at(10, 8, 0)}), at(12, 8, 0)},
		"before the change": {meta("decisions/a", "A", agent, at(9, 10, 0), workflow.Event{By: dana, At: at(8, 8, 0)}), at(8, 8, 0)},
	} {
		if got := settledAt(workflow.Decision{Meta: c.m}); !got.Equal(c.want) {
			t.Errorf("%s: settled at %v, want %v", name, got, c.want)
		}
	}
}

func TestInOneDayTheDecisionThatTheMostWorkItemsApplyComesFirstThenTheTitle(t *testing.T) {
	verified := workflow.Event{By: dana, At: at(10, 8, 0)}
	var decisions []workflow.Decision
	for _, title := range []string{"Delta", "Bravo", "Alpha", "Charlie"} {
		decisions = append(decisions, workflow.Decision{Meta: meta("decisions/"+title, title, agent, at(9, 10, 0), verified), State: workflow.Settled})
	}
	decisions[1].Accepts = []workflow.Acceptance{{Work: "work/one", Criterion: "c1"}}
	_, b := viewed(snapshot.View{})
	list, _ := settledList(b, decisions, map[workflow.ConceptID]int{"decisions/Charlie": 3, "decisions/Bravo": 1, "decisions/Alpha": 1})
	if len(list.Groups) != 1 {
		t.Fatalf("%d groups", len(list.Groups))
	}
	rows := list.Groups[0].Rows
	// The bundle holds no document, so each row names its concept ID.
	if got := titles(rows); !reflect.DeepEqual(got, []string{"decisions/Charlie", "decisions/Alpha", "decisions/Bravo", "decisions/Delta"}) {
		t.Errorf("the order in the day is %v", got)
	}
	if got := rows[0].Cells[1]; !reflect.DeepEqual(got, measure(3, 3, "work items", "")) || got.None {
		t.Errorf("the work items of the first decision are %+v", got)
	}
	if got := rows[3].Cells[1]; !got.None || got.Values[0] != text("0") || len(got.Bar) != 1 || !got.Bar[0].Rest {
		t.Errorf("the work items of a decision that no item applies are %+v", got)
	}
	if got := rows[2].Cells[2].Values; !reflect.DeepEqual(got, one(text("1 criterion"))) {
		t.Errorf("the acceptances of Bravo are %+v", got)
	}
	if got := rows[0].Cells[2].Values; got != nil {
		t.Errorf("a decision that accepts nothing says %+v", got)
	}
	if got := []Column{{"Decision", Title}, {"Work items", Measure}, {"Accepts", Note}}; !reflect.DeepEqual(list.Columns, got) {
		t.Errorf("the columns are %+v", list.Columns)
	}
}

func TestTheDecisionListSaysTheOriginOneTimeAndFoldsTheDeprecatedDecisions(t *testing.T) {
	verified := workflow.Event{By: dana, At: at(10, 8, 0)}
	deprecated := meta("decisions/golf", "Golf", agent, at(9, 10, 0))
	deprecated.Header.Status = workflow.Deprecated
	s, b := viewed(snapshot.View{Model: workflow.Model{
		Decisions: []workflow.Decision{
			{Meta: meta("decisions/hotel", "Hotel", agent, at(9, 10, 0)), State: workflow.Settled, SupersededBy: "decisions/alpha"},
			{Meta: meta("decisions/alpha", "Alpha", agent, at(9, 10, 0), verified), State: workflow.Settled},
			{Meta: meta("decisions/bravo", "Bravo", agent, at(9, 10, 0), verified), State: workflow.Settled},
			{Meta: meta("decisions/echo", "Echo", agent, at(9, 10, 0)), State: workflow.Settled},
			{Meta: deprecated, State: workflow.Open},
			{Meta: meta("decisions/foxtrot", "Foxtrot", agent, at(9, 10, 0)), State: workflow.Open, Owner: "finance"},
			{Meta: meta("decisions/india", "India", agent, at(9, 10, 0)), State: workflow.Paused},
		},
		WorkItems: []workflow.WorkItem{{Meta: meta("work/one", "One", agent, at(9, 10, 0)), WaitsOn: []workflow.ConceptID{"decisions/foxtrot"}}},
	}})
	c := s.decisionsSection(b)
	page := c.body.(DecisionsSection)
	if got := page.Summary.Note; !reflect.DeepEqual(got, one(text("An agent wrote each settled decision and dana verified it, unless its row says otherwise."))) {
		t.Errorf("the origin is %+v", got)
	}
	echo := page.Settled.List.Groups[1].Rows[0].Cells[0].Values
	if !reflect.DeepEqual(echo, []Value{b.link("decisions/echo"), word("not verified", Neutral)}) {
		t.Errorf("the row of a decision that no person verified is %+v", echo)
	}
	if got := page.Settled.List.Groups[0].Rows[0].Cells[0].Values; len(got) != 1 {
		t.Errorf("the row of a decision with the usual origin is %+v", got)
	}
	meter := page.Summary.Meters[0]
	if meter.Title != "7 decisions" || !reflect.DeepEqual(meter.Meter.Parts, []MeterPart{
		{Word: word("settled", Positive), Count: 3, URL: "#settled"},
		{Word: word("not settled", Attention), Count: 2, URL: "#needs-you"},
		{Word: word("deprecated", Neutral), Count: 2, URL: "#deprecated"},
	}) {
		t.Errorf("the meter is %q %+v", meter.Title, meter.Meter.Parts)
	}
	fold := page.Deprecated
	if !reflect.DeepEqual(fold.Fold, Fold{ID: "deprecated", Title: "Deprecated decisions", Count: "2"}) {
		t.Errorf("the fold of the deprecated decisions is %+v", fold.Fold)
	}
	if got := fold.List.Groups[0].Rows; !reflect.DeepEqual(titles(got), []string{"Golf", "Hotel"}) || got[0].Cells[1].Values != nil || !reflect.DeepEqual(got[1].Cells[1].Values, one(b.link("decisions/alpha"))) {
		t.Errorf("the deprecated decisions are %+v", got)
	}
	if got := page.Open.Cards; len(got) != 2 || got[0].Title != b.link("decisions/foxtrot") || got[0].State != word("open", Attention) || got[1].State != word("paused", Neutral) {
		t.Fatalf("the cards are %+v", got)
	}
	// The work item has no progress in the view, as a deprecated item.
	if got := page.Open.Cards[0].Facts; len(got) != 3 || !reflect.DeepEqual(got[0], Fact{Label: "Owner", Values: one(text("finance"))}) || !reflect.DeepEqual(got[1], Fact{Label: "Waits on it", Values: []Value{b.link("work/one"), word("deprecated", Neutral)}}) || got[2].Label != "Changed" {
		t.Errorf("the facts of the open decision are %+v", got)
	}
	if got := page.Open.Cards[1].Facts; len(got) != 1 || got[0].Label != "Changed" {
		t.Errorf("the facts of a decision without an owner are %+v", got)
	}
	if want := []NavEntry{part("Needs you", "needs-you"), part("Settled", "settled"), part("Deprecated", "deprecated")}; !reflect.DeepEqual(c.outline, want) {
		t.Errorf("the outline is %+v", c.outline)
	}
}

func TestAPartOfAMeterLinksOnlyToAPartThatShows(t *testing.T) {
	if got := target(0, "settled"); got != "" {
		t.Errorf("the link to a part without a member is %q", got)
	}
	if got := target(2, "settled"); got != "#settled" {
		t.Errorf("the link to a part is %q", got)
	}
	s, b := viewed(snapshot.View{Model: workflow.Model{Decisions: []workflow.Decision{{Meta: meta("decisions/foxtrot", "Foxtrot", agent, at(9, 10, 0)), State: workflow.Open}}}})
	c := s.decisionsSection(b)
	page := c.body.(DecisionsSection)
	if parts := page.Summary.Meters[0].Meter.Parts; parts[0].URL != "" || parts[1].URL != "#needs-you" || parts[2].URL != "" {
		t.Errorf("the parts are %+v", parts)
	}
	if page.Settled.Section.ID != "" || page.Deprecated.Fold.ID != "" || page.Summary.Note != nil || len(c.outline) != 1 {
		t.Errorf("a list without a settled decision shows %+v", page)
	}
}

func TestASectionWithoutARecordShowsOneEmptyStateAndNoList(t *testing.T) {
	s, b := viewed(snapshot.View{})
	for title, c := range map[string]content{
		"No decision":                          s.decisionsSection(b),
		"No critique":                          s.critiqueSection(b),
		"No run":                               s.logSection(b),
		"No research file":                     s.researchSection(b),
		"No diagram and no extension document": s.diagramsSection(b),
	} {
		var empty *Empty
		switch page := c.body.(type) {
		case DecisionsSection:
			empty = page.Empty
		case CritiqueSection:
			empty = page.Empty
		case LogSection:
			empty = page.Empty
		case ResearchSection:
			empty = page.Empty
		case DiagramsSection:
			empty = page.Empty
		}
		if empty == nil || empty.Title != title || len(empty.Text) == 0 || c.outline != nil {
			t.Errorf("%s: the page is %+v with the outline %+v", title, c.body, c.outline)
		}
	}
}

func TestTheOriginOfTheRecordsIsSaidOneTime(t *testing.T) {
	verified := workflow.Event{By: dana, At: at(10, 8, 0)}
	early := workflow.Event{By: dana, At: at(8, 8, 0)}
	byAgent, byDana, byProcess := meta("a", "A", agent, at(9, 10, 0)), meta("b", "B", dana, at(9, 10, 0)), meta("c", "C", "process:ci", at(9, 10, 0))
	for name, c := range map[string]struct {
		noun     string
		metas    []workflow.Meta
		verified bool
		want     said
	}{
		"no record":                    {"note", nil, false, said{}},
		"one record":                   {"critique", []workflow.Meta{byAgent}, false, said{Sentence: "An agent wrote the critique.", Differs: [][]Value{nil}}},
		"a process":                    {"note", []workflow.Meta{byProcess, byProcess}, false, said{Sentence: "A process wrote each note.", Differs: [][]Value{nil, nil}}},
		"the most frequent origin":     {"note", []workflow.Meta{byAgent, byDana, byDana}, false, said{Sentence: "dana wrote each note, unless its row says otherwise.", Differs: [][]Value{one(text("written by an agent")), nil, nil}}},
		"the first of two as frequent": {"note", []workflow.Meta{byAgent, byDana}, false, said{Sentence: "An agent wrote each note, unless its row says otherwise.", Differs: [][]Value{nil, one(text("written by dana"))}}},
		"verified":                     {"decision", []workflow.Meta{meta("a", "A", agent, at(9, 10, 0), verified)}, true, said{Sentence: "An agent wrote the decision and dana verified it.", Differs: [][]Value{nil}}},
		"written by a person":          {"decision", []workflow.Meta{byDana}, true, said{Sentence: "dana wrote the decision and dana verified it.", Differs: [][]Value{nil}}},
		"verified before a change":     {"decision", []workflow.Meta{meta("a", "A", agent, at(9, 10, 0), early)}, true, said{Sentence: "An agent wrote the decision, and a person verified it before its last change.", Differs: [][]Value{nil}}},
		"not verified":                 {"decision", []workflow.Meta{byAgent}, true, said{Sentence: "An agent wrote the decision, and no person verified it.", Differs: [][]Value{nil}}},
		"a verification that differs": {"decision", []workflow.Meta{meta("a", "A", agent, at(9, 10, 0), verified), byAgent, meta("b", "B", agent, at(9, 10, 0), verified), byDana}, true, said{
			Sentence: "An agent wrote each decision and dana verified it, unless its row says otherwise.",
			Differs:  [][]Value{nil, one(word("not verified", Neutral)), nil, one(text("written by dana"))},
		}},
	} {
		if got := sayOnce(c.noun, c.metas, c.verified); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: said %+v, want %+v", name, got, c.want)
		}
	}
}

func TestTheHeadOfADocumentShowsOnlyAnOriginThatDeviates(t *testing.T) {
	verified := workflow.Event{By: dana, At: at(10, 8, 0)}
	early := workflow.Event{By: dana, At: at(8, 8, 0)}
	for name, c := range map[string]struct {
		d    document
		want []Value
	}{
		"a decision that an agent wrote and a person verified": {document{meta: meta("a", "A", agent, at(9, 10, 0), verified), typed: workflow.Decision{}}, nil},
		"a decision that no person verified":                   {document{meta: meta("a", "A", agent, at(9, 10, 0)), typed: workflow.Decision{}}, one(word("not verified", Neutral))},
		"a plan verified before its last change":               {document{meta: meta("a", "A", agent, at(9, 10, 0), early), typed: workflow.Plan{}}, one(word("verified before its last change", Attention))},
		"a work item that a person wrote":                      {document{meta: meta("a", "A", dana, at(9, 10, 0)), typed: workflow.WorkItem{}}, one(word("written by dana", Neutral))},
		"a decision that a process wrote":                      {document{meta: meta("a", "A", "process:ci", at(9, 10, 0)), typed: workflow.Decision{}}, []Value{word("written by a process", Neutral), word("not verified", Neutral)}},
		"a critique that an agent wrote":                       {document{meta: meta("a", "A", agent, at(9, 10, 0)), typed: workflow.Critique{}}, nil},
		"a log entry that a person wrote":                      {document{meta: meta("a", "A", dana, at(9, 10, 0)), typed: workflow.LogEntry{}}, one(word("written by dana", Neutral))},
		"research that a process wrote":                        {document{meta: meta("a", "A", "process:ci", at(9, 10, 0)), typed: workflow.Research{}}, one(word("written by a process", Neutral))},
	} {
		if got := deviations(c.d); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: the head shows %+v, want %+v", name, got, c.want)
		}
	}
	for name, c := range map[string]struct {
		typed any
		want  bool
	}{
		"plan": {workflow.Plan{}, true}, "decision": {workflow.Decision{}, true}, "work item": {workflow.WorkItem{}, true},
		"critique": {workflow.Critique{}, false}, "research": {workflow.Research{}, false}, "close-out": {workflow.CloseOut{}, false}, "verdict": {workflow.Verdict{}, false},
	} {
		if got := verifiable(document{typed: c.typed}); got != c.want {
			t.Errorf("a person verifies a %s: %v", name, got)
		}
	}
	for by, want := range map[string]struct {
		words  string
		person bool
	}{dana: {"dana", true}, agent: {"an agent", false}, "process:ci": {"a process", false}} {
		if words, person := writer(provenance.Of(meta("a", "A", by, at(9, 10, 0)))); words != want.words || person != want.person {
			t.Errorf("the writer %s is %q, a person %v", by, words, person)
		}
	}
}

func TestTheHeadOfADocumentPageKeepsItsOriginInTheFactsOfTheFile(t *testing.T) {
	s, b := viewed(snapshot.View{})
	m := meta("decisions/a", "A", agent, at(9, 10, 0), workflow.Event{By: dana, At: at(10, 8, 0)})
	d := document{meta: m, kind: "Decision", typed: workflow.Decision{Meta: m}}
	h := s.head(b, d)
	if !reflect.DeepEqual(h.Eyebrow, one(text("Decision"))) || len(h.Meta) != 1 || h.Meta[0].Text != "changed" || h.Meta[0].Age != "11 days ago" {
		t.Errorf("the head of a document with the usual origin is %+v", h)
	}
	note := document{meta: workflow.Meta{ID: "notes/idea"}, kind: "Extension document", typed: snapshot.Extension{}}
	if h := s.head(b, note); len(h.Meta) != 0 || h.Flow.URL != "" {
		t.Errorf("the head of a document without an instant and outside the flow is %+v", h)
	}
	dated := document{meta: meta("notes/dated", "Dated", agent, at(9, 10, 0)), kind: "Extension document", typed: snapshot.Extension{}}
	if h := s.head(b, dated); len(h.Meta) != 1 || h.Meta[0].Age != "11 days ago" || h.Flow.URL != "" {
		t.Errorf("the head of an extension document with an instant is %+v", h)
	}
	facts := s.record(b, d, nil).Facts
	if facts[0].Label != "Concept ID" || facts[len(facts)-1].Label == "Concept ID" {
		t.Fatalf("the facts are %+v", facts)
	}
	var labels []string
	for _, f := range facts {
		labels = append(labels, f.Label)
	}
	for _, want := range []string{"File", "Written by", "Verified"} {
		found := false
		for _, l := range labels {
			found = found || l == want
		}
		if !found {
			t.Errorf("the facts %v lack %s", labels, want)
		}
	}
}

func TestOnlyTheMetCriteriaAreFolded(t *testing.T) {
	rows := map[workflow.CriterionStatus][]SuccessCriterion{
		workflow.CriterionMet:   {{ID: "s1"}, {ID: "s2"}},
		workflow.CriterionOpen:  {{ID: "s3"}},
		workflow.CriterionGated: {{ID: "s4"}},
		notClosedOut:            {{ID: "s5"}},
	}
	groups, meter := successCriteria(rows, true)
	var folds []Fold
	for _, g := range groups {
		folds = append(folds, g.Fold)
	}
	if want := []Fold{
		{ID: "criteria-open", Title: "Open", Count: "1 criterion", Open: true},
		{ID: "criteria-gated", Title: "Gated", Count: "1 criterion", Open: true},
		{ID: "criteria-not-closed-out", Title: "Not closed out", Count: "1 criterion", Open: true},
		{ID: "criteria-met", Title: "Met", Count: "2 criteria"},
	}; !reflect.DeepEqual(folds, want) {
		t.Errorf("the groups are %+v", folds)
	}
	if want := []MeterPart{
		{Word: word("met", Positive), Count: 2, URL: "#criteria-met"},
		{Word: word("open", Attention), Count: 1, URL: "#criteria-open"},
		{Word: word("gated", Neutral), Count: 1, URL: "#criteria-gated"},
		{Word: word("not closed out", Neutral), Count: 1, URL: "#criteria-not-closed-out", Rest: true},
	}; !reflect.DeepEqual(meter.Parts, want) {
		t.Errorf("the parts of the meter are %+v", meter.Parts)
	}
	groups, meter = successCriteria(map[workflow.CriterionStatus][]SuccessCriterion{workflow.CriterionMet: {{ID: "s1"}}}, false)
	if len(groups) != 1 || groups[0].Fold.Open || len(meter.Parts) != 3 || meter.Parts[1].URL != "" {
		t.Errorf("a close-out with met criteria only has %+v and %+v", groups, meter.Parts)
	}
}

func TestACriterionHasTheStatusOfItsCloseOutThatAsksTheMost(t *testing.T) {
	check := func(statuses ...workflow.CriterionStatus) []workflow.CloseOutCriterion {
		var out []workflow.CloseOutCriterion
		for _, s := range statuses {
			out = append(out, workflow.CloseOutCriterion{Status: s})
		}
		return out
	}
	for name, c := range map[string]struct {
		checks []workflow.CloseOutCriterion
		want   workflow.CriterionStatus
	}{
		"no close-out":   {nil, notClosedOut},
		"met":            {check(workflow.CriterionMet), workflow.CriterionMet},
		"met and gated":  {check(workflow.CriterionMet, workflow.CriterionGated), workflow.CriterionGated},
		"gated and open": {check(workflow.CriterionGated, workflow.CriterionOpen, workflow.CriterionMet), workflow.CriterionOpen},
	} {
		if got := closedOut(c.checks); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// reviewed is a view with two critiques and their findings; the run log/r1
// gave every disposition of the first critique, and two runs those of the
// second.
func reviewed() snapshot.View {
	finding := func(critique, id string, severity workflow.Severity, records ...trace.Record) trace.Finding {
		return trace.Finding{Critique: workflow.ConceptID(critique), Finding: workflow.Finding{ID: id, Title: "Finding " + id, Severity: severity, Confidence: "likely", Section: "Scope"}, Records: records}
	}
	gave := func(run string, kind workflow.DispositionKind) trace.Record {
		return trace.Record{Log: workflow.ConceptID(run), Disposition: workflow.Disposition{Disposition: kind}}
	}
	return snapshot.View{
		Model: workflow.Model{Critiques: []workflow.Critique{
			{Meta: meta("critiques/one", "Round one", agent, at(9, 10, 0))},
			{Meta: meta("critiques/two", "Round two", agent, at(9, 10, 0))},
		}},
		Trace: snapshot.Trace{Findings: []trace.Finding{
			finding("critiques/one", "f1", workflow.SeverityLow, gave("log/r1", workflow.DispositionApplied)),
			finding("critiques/one", "f2", workflow.SeverityHigh, gave("log/r1", workflow.DispositionNotApplied), gave("log/r1", workflow.DispositionApplied)),
			finding("critiques/one", "f3", workflow.SeverityMedium, gave("log/r1", workflow.DispositionNotApplied)),
			finding("critiques/two", "f4", workflow.SeverityHigh, gave("log/r1", workflow.DispositionNotApplied)),
			finding("critiques/two", "f5", workflow.SeverityLow, gave("log/r2", workflow.DispositionPartlyApplied)),
		}},
	}
}

func TestTheAppliedFindingsAreFoldedAndTheRestAreGroupedByDisposition(t *testing.T) {
	s, b := viewed(reviewed())
	c := s.critiqueSection(b)
	page := c.body.(CritiqueSection)
	if got := page.Summary.Note; !reflect.DeepEqual(got, []Value{text("Each finding has a disposition. "), text("An agent wrote each critique.")}) {
		t.Errorf("the note is %+v", got)
	}
	applied := page.Applied
	if !reflect.DeepEqual(applied.Fold, Fold{ID: "disposition-applied", Title: "Applied", Count: "2 findings"}) || !applied.List.Headless {
		t.Errorf("the fold of the applied findings is %+v", applied.Fold)
	}
	// The most severe finding comes first.
	if got := titles(applied.List.Groups[0].Rows); !reflect.DeepEqual(got, []string{"Finding f2", "Finding f1"}) {
		t.Errorf("the applied findings are %v", got)
	}
	groups := page.Findings.List.Groups
	if len(groups) != 2 || groups[0].ID != "disposition-not-applied" || groups[0].Count != "2 findings" || !reflect.DeepEqual(titles(groups[0].Rows), []string{"Finding f4", "Finding f3"}) || groups[1].ID != "disposition-partly-applied" || groups[1].Count != "1 finding" {
		t.Errorf("the groups of the findings are %+v", groups)
	}
	if got := groups[0].Rows[0].Cells; got[0].Values[0].URL != b.documentURL("critiques/two")+"#finding-f4" || got[1].Level != levelHigh || got[1].Values[0] != text("high") || got[2].Values[0] != text("Round two") {
		t.Errorf("the row of a finding is %+v", got)
	}
	dispositions := page.Summary.Meters[1].Meter.Parts
	if want := []MeterPart{
		{Word: word("no disposition", Attention)},
		{Word: text("not applied"), Count: 2, Level: levelHigh, URL: "#disposition-not-applied"},
		{Word: text("partly applied"), Count: 1, Level: levelMedium, URL: "#disposition-partly-applied"},
		{Word: text("applied"), Count: 2, Level: levelLow, URL: "#disposition-applied"},
	}; !reflect.DeepEqual(dispositions, want) {
		t.Errorf("the dispositions of the meter are %+v", dispositions)
	}
	if got := page.Summary.Meters[0]; got.Title != "5 findings by severity" || got.Meter.Parts[0] != (MeterPart{Word: text("high"), Count: 2, Level: levelHigh}) || got.Meter.Parts[2] != (MeterPart{Word: text("low"), Count: 2, Level: levelLow}) {
		t.Errorf("the severities of the meter are %+v", got)
	}
	files := page.Critiques.List.Groups[0].Rows
	if got := files[0].Cells; !reflect.DeepEqual(got[1], measure(3, 3, "findings", "")) || !reflect.DeepEqual(got[2], number(1)) || !reflect.DeepEqual(got[3], number(1)) {
		t.Errorf("the counts of the first critique are %+v", got)
	}
	if got := files[1].Cells; !reflect.DeepEqual(got[1], measure(2, 3, "findings", "")) || !reflect.DeepEqual(got[3], number(2)) {
		t.Errorf("the counts of the second critique are %+v", got)
	}
	if want := []NavEntry{part("Critiques", "critiques"), part("Findings", "findings-of-critiques")}; !reflect.DeepEqual(c.outline, want) {
		t.Errorf("the outline is %+v", c.outline)
	}
}

func TestACritiqueListWithoutAFindingShowsTheCritiquesOnly(t *testing.T) {
	v := reviewed()
	v.Trace.Findings = nil
	s, b := viewed(v)
	c := s.critiqueSection(b)
	page := c.body.(CritiqueSection)
	if page.Findings.Section.ID != "" || page.Applied.Fold.ID != "" || len(c.outline) != 1 || !reflect.DeepEqual(page.Summary.Note, one(text("An agent wrote each critique."))) {
		t.Errorf("the page is %+v", page)
	}
	if got := page.Critiques.List.Groups[0].Rows[0].Cells[1]; !got.None {
		t.Errorf("the findings of a critique without one are %+v", got)
	}
}

func TestTheOutlineOfACritiqueListsItsFindingsByGroupAndEachFindingLeadsToItsEntryInTheText(t *testing.T) {
	page := build(t, refunds(t), "/critiques/refund-plan-phue")
	high := NavEntry{Text: "high", Level: 2, Count: "1", FoldID: "outline-findings-high", Open: true, Folded: []NavEntry{{Text: "The refund window has no owner", URL: "#finding-text-f1", Key: "f1", Level: 3}}}
	if got := page.Frame.Outline; !reflect.DeepEqual(got[0], part("Findings", findingsID)) || !reflect.DeepEqual(got[len(got)-1], part("About this document", recordID)) {
		t.Errorf("the outline opens with %+v and ends with %+v", got[0], got[len(got)-1])
	}
	var groups []NavEntry
	for _, e := range page.Frame.Outline {
		if e.Folded != nil {
			groups = append(groups, e)
		}
	}
	if len(groups) != 2 || !reflect.DeepEqual(groups[0], high) || groups[1].Text != "medium" || groups[1].Folded[0].URL != "#finding-text-f2" {
		t.Errorf("the groups of the outline are %+v", groups)
	}
	file := page.Body.(CritiqueFile)
	if got := file.Findings.List.Groups[0].Rows[0]; got.ID != "finding-f1" || got.Cells[1].Values[0] != link("The refund window has no owner", "#finding-text-f1") {
		t.Errorf("the row of a finding that the text holds is %+v", got)
	}
	want := markdown.Entry{ID: "finding-text-f2", Back: "#finding-f2", Text: "f2 in the list of findings"}
	if got := file.Body.Resolver.Entry(2); got != want || file.Body.Resolver.Entry(3) != (markdown.Entry{}) {
		t.Errorf("the entry of the second finding is %+v", got)
	}

	// A critique with more findings than a reader scans shows its groups
	// closed, and a finding that the text does not hold leads to its row.
	v := reviewed()
	for i := 6; i <= 14; i++ {
		v.Trace.Findings = append(v.Trace.Findings, trace.Finding{Critique: "critiques/one", Finding: workflow.Finding{ID: "f" + itoa(i), Title: "Finding", Severity: workflow.SeverityLow}})
	}
	v.Trace.Findings = append(v.Trace.Findings, trace.Finding{Critique: "critiques/one", Finding: workflow.Finding{ID: "extra", Title: "Finding", Severity: workflow.SeverityLow}})
	s, b := viewed(v)
	long := s.critiqueFile(b, b.documents["critiques/one"], v.Model.Critiques[0])
	for _, e := range long.outline {
		if e.Folded != nil && (e.Open || e.Folded[0].URL != "#"+anchor("finding", e.Folded[0].Key)) {
			t.Errorf("the group of a long critique is %+v", e)
		}
	}
	for id, want := range map[string]int{"f1": 1, "f12": 12, "f0": 0, "f-1": 0, "g1": 0, "f": 0, "fx": 0} {
		if n, numbered := findingNumber(id); numbered != (want > 0) || numbered && n != want {
			t.Errorf("the number of %q is %d, %v", id, n, numbered)
		}
	}
}

func TestACritiqueSaysARunThatGaveEveryDispositionOneTime(t *testing.T) {
	v := reviewed()
	s, b := viewed(v)
	one := s.critiqueFile(b, b.documents["critiques/one"], v.Model.Critiques[0]).body.(CritiqueFile)
	if want := []Value{text("The run "), code("log/r1"), text(" gave each disposition.")}; !reflect.DeepEqual(one.Summary.Note, want) {
		t.Errorf("the note is %+v", one.Summary.Note)
	}
	if got := one.Findings.List.Columns[4]; got != (Column{"Disposition", Note}) {
		t.Errorf("the column of the dispositions is %+v", got)
	}
	groups := one.Findings.List.Groups
	if len(groups) != 3 || groups[0].Level != levelHigh || groups[1].Level != levelMedium || groups[2].Level != levelLow || groups[0].Count != "1 finding" {
		t.Fatalf("the groups are %+v", groups)
	}
	// Every disposition of a finding shows, the oldest first.
	if got := groups[0].Rows[0]; got.ID != "finding-f2" || !reflect.DeepEqual(got.Cells[4].Values, []Value{text("not applied, applied")}) {
		t.Errorf("the row of the finding with two dispositions is %+v", got)
	}
	if got := one.Summary.Meters[1].Meter.Parts; got[1].URL != "" || got[3].Count != 2 {
		t.Errorf("the dispositions of the meter are %+v", got)
	}
	two := s.critiqueFile(b, b.documents["critiques/two"], v.Model.Critiques[1]).body.(CritiqueFile)
	if two.Summary.Note != nil || two.Findings.List.Columns[4] != (Column{"Disposition", Wide}) {
		t.Errorf("a critique with dispositions of two runs says %+v in %+v", two.Summary.Note, two.Findings.List.Columns)
	}
	if got := two.Findings.List.Groups[0].Rows[0].Cells[4].Values; !reflect.DeepEqual(got, []Value{word("not applied", Neutral), code("log/r1")}) {
		t.Errorf("the disposition with its run is %+v", got)
	}
	for name, c := range map[string]struct {
		findings []trace.Finding
		run      workflow.ConceptID
		shared   bool
	}{
		"no finding":                    {nil, "", false},
		"one run":                       {v.Trace.Findings[:3], "log/r1", true},
		"two runs":                      {v.Trace.Findings[3:], "", false},
		"a finding with no disposition": {[]trace.Finding{v.Trace.Findings[0], {}}, "", false},
	} {
		if run, shared := sharedRun(c.findings); run != c.run || shared != c.shared {
			t.Errorf("%s: the shared run is %q, %v", name, run, shared)
		}
	}
}

func TestOnlyTheNewestDayOfTheLogIsOpen(t *testing.T) {
	run := func(id, skill string, when time.Time) activity.Entry {
		return activity.Entry{Log: workflow.LogEntry{Meta: meta(id, "Run "+id, agent, when), Skill: skill, Action: workflow.Creation}, By: provenance.ParseActor(agent), At: when}
	}
	// The newest run is on the twelfth in UTC and on the thirteenth in its
	// own zone.
	late := time.Date(2026, time.November, 13, 1, 30, 0, 0, time.FixedZone("east", 2*60*60))
	runs := []activity.Entry{
		run("log/9", "alpha", late),
		run("log/8", "bravo", at(12, 8, 5)),
		run("log/7", "alpha", at(11, 10, 0)),
		run("log/6", "charlie", at(11, 9, 0)),
		run("log/5", "delta", at(11, 8, 0)),
		run("log/4", "echo", at(9, 10, 0)),
		run("log/3", "foxtrot", at(9, 9, 0)),
		run("log/2", "golf", at(9, 8, 0)),
		run("log/1", "alpha", at(9, 7, 0)),
	}
	runs[1].By = provenance.ParseActor(dana)
	runs[6].Log.Action = workflow.Update
	s, b := viewed(snapshot.View{Activity: runs})
	c := s.logSection(b)
	page := c.body.(LogSection)
	var folds []Fold
	for _, d := range page.Days {
		folds = append(folds, Fold{ID: d.Fold.ID, Title: d.Fold.Title, Count: d.Fold.Count, Open: d.Fold.Open})
	}
	if want := []Fold{
		{ID: "day-2026-11-12", Title: "2026-11-12", Count: "2 runs", Open: true},
		{ID: "day-2026-11-11", Title: "2026-11-11", Count: "3 runs"},
		{ID: "day-2026-11-09", Title: "2026-11-09", Count: "4 runs"},
	}; !reflect.DeepEqual(folds, want) {
		t.Errorf("the days are %+v", folds)
	}
	if got := page.Days[1].Fold.Note; len(got) != 2 || got[0] != text("last run") || got[1].Age != "9 days ago" {
		t.Errorf("the note of a day is %+v", got)
	}
	// The day whose runs agree says one time what each did and who ran it.
	if got := page.Days[1].Shared; got != "The same for all 3 runs: created by agent." {
		t.Errorf("the runs of a day share %q", got)
	}
	if got := page.Days[1].List; !reflect.DeepEqual(got.Columns, []Column{{"Time", Clock}, {"Run", Title}, {"Skill", Plain}}) || len(got.Groups[0].Rows[0].Cells) != 3 {
		t.Errorf("the list of a day whose runs agree is %+v", got)
	}
	// The day whose runs differ only in what they did says one time who ran
	// them, and the day whose runs differ in who ran them says nothing.
	if got := page.Days[2]; got.Shared != "The same for all 4 runs: by agent." || got.List.Groups[0].Rows[1].Cells[3].Values[0] != text("updated") || got.List.Groups[0].Rows[0].Cells[3].Values[0] != text("created") {
		t.Errorf("the day whose runs share who ran them is %+v", got)
	}
	if got := page.Days[0].Shared; got != "" {
		t.Errorf("a day whose runs differ shares %q", got)
	}
	// One run shares nothing: its row says what it did and who ran it.
	if said, actions := sharedAction(runs[:1]); said != "" || !reflect.DeepEqual(actions, []string{"created by agent"}) {
		t.Errorf("one run says %q with %v", said, actions)
	}
	if page.Zone != "The times of day are in UTC." {
		t.Errorf("the zone of the log is %q", page.Zone)
	}
	rows := page.Days[0].List.Groups[0].Rows
	if got := rows[0].Cells; got[0].Values[0].Text != "23:30" || !got[0].Values[0].At.Equal(late) || got[1].Values[0] != code("log/9") || got[2].Values[0] != code("alpha") || got[3].Values[0] != text("created by agent") {
		t.Errorf("the row of the newest run is %+v", got)
	}
	if got := rows[1].Cells; got[0].Values[0].Text != "08:05" || got[3].Values[0] != text("created by dana") {
		t.Errorf("the row of a run of a person is %+v", got)
	}
	if got := page.Days[0].List; !got.Headless || !reflect.DeepEqual(got.Columns, []Column{{"Time", Clock}, {"Run", Title}, {"Skill", Plain}, {"Action", Note}}) {
		t.Errorf("the list of a day is %+v", got)
	}
	if got := page.Summary.Stats; len(got) != 1 || got[0].Label != "Last run" || len(got[0].Note) != 2 || !got[0].Note[0].At.Equal(late) || got[0].Note[0].Age != "7 days ago" || got[0].Note[1] != text(", alpha") {
		t.Errorf("the stats are %+v", got)
	}
	days, skills := page.Summary.Bars[0], page.Summary.Bars[1]
	if days.Title != "9 runs in 3 days" || len(days.Rows) != 3 || days.Rows[0].Label != link("2026-11-12", "#day-2026-11-12") || days.Rows[2].Count != 4 || !reflect.DeepEqual(days.Rows[0].Bar, bar(2, 4, "runs")) {
		t.Errorf("the runs by day are %+v", days)
	}
	// The summary names five skills and counts the runs of the others.
	var named []string
	for _, r := range skills.Rows {
		named = append(named, r.Label.Text+" "+itoa(r.Count))
	}
	if want := []string{"alpha 3", "bravo 1", "charlie 1", "delta 1", "echo 1", "2 other skills 2"}; skills.Title != "Runs by skill" || !reflect.DeepEqual(named, want) || skills.Rows[5].Label.Code {
		t.Errorf("the runs by skill are %v", named)
	}
	if want := []NavEntry{part("2026-11-12", "day-2026-11-12"), part("2026-11-11", "day-2026-11-11"), part("2026-11-09", "day-2026-11-09")}; !reflect.DeepEqual(c.outline, want) {
		t.Errorf("the outline is %+v", c.outline)
	}
	if got := bySkill(runs[:2]); len(got) != 2 || got[0].Label != code("alpha") || got[1].Label != code("bravo") {
		t.Errorf("the runs of two skills are %+v", got)
	}
}

func TestTheResearchListCountsTheCorrectionsWithADisposition(t *testing.T) {
	gave := []trace.Record{{Log: "log/r1", Disposition: workflow.Disposition{Disposition: workflow.DispositionApplied}}}
	s, b := viewed(snapshot.View{
		Model: workflow.Model{Research: []workflow.Research{
			{Meta: meta("research/one", "One", agent, at(9, 10, 0)), Questions: []workflow.Question{{ID: "q1", Text: "Who?"}}},
			{Meta: meta("research/two", "Two", agent, at(9, 10, 0)), Corrects: []workflow.ConceptID{"research/one"}},
		}},
		Trace: snapshot.Trace{
			Questions:           []trace.Question{{Research: "research/one", Question: workflow.Question{ID: "q1", Text: "Who?"}}},
			ResearchCorrections: []trace.ResearchCorrection{{Research: "research/two", Corrects: []workflow.ConceptID{"research/one"}, Records: gave}},
			PageCorrections:     []trace.PageCorrection{{Research: "research/two", Correction: workflow.PageCorrection{ID: "p1", Page: "README", Text: "Wrong."}}},
		},
		Counts: snapshot.Counts{Questions: 1},
	})
	c := s.researchSection(b)
	page := c.body.(ResearchSection)
	if got := page.Summary.Stats; !reflect.DeepEqual(got, []Stat{{Label: "Research files", Count: 2}, {Label: "Corrections", Count: 2, Note: one(text("1 with a disposition"))}}) {
		t.Errorf("the stats are %+v", got)
	}
	if got := page.Corrections.Fold; got.Open || got.ID != "corrections" || got.Count != "2" {
		t.Errorf("the fold of the corrections is %+v", got)
	}
	if got := page.Files.List.Groups[0].Rows[0].Cells[0].Values; !reflect.DeepEqual(got, []Value{b.link("research/one"), word("corrected", Neutral)}) {
		t.Errorf("the row of corrected research is %+v", got)
	}
	if got := page.Questions.List.Groups; len(got) != 1 || got[0].Count != "1 question" || !reflect.DeepEqual(got[0].Rows[0].Cells[1].Values, []Value{word("open", Attention)}) {
		t.Errorf("the questions are %+v", got)
	}
	if got := b.answered(workflow.Answer{Research: "research/one", Question: "q1"}); got != link("Who?", b.documentURL("research/one")+"#question-q1") {
		t.Errorf("the answered question is %+v", got)
	}
	if got := b.answered(workflow.Answer{Research: "research/one", Question: "q9"}); got != code("q9") {
		t.Errorf("a question that the research does not hold is %+v", got)
	}
}

func TestALongDocumentHasPartsOfItsOwn(t *testing.T) {
	if (Record{}).Long() {
		t.Error("a document without a part is long")
	}
	if !(Record{Body: Body{Outline: []markdown.Heading{{}}}}).Long() {
		t.Error("a document with parts is not long")
	}
	if got := (List{Groups: []ListGroup{{Rows: []ListRow{{}, {}}}, {}, {Rows: []ListRow{{}}}}}).Len(); got != 3 {
		t.Errorf("the list has %d records", got)
	}
	if got := (List{}).Len(); got != 0 {
		t.Errorf("an empty list has %d records", got)
	}
}
