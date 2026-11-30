package html

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen"
)

// marks is every mark of screen, in the order of the sprite.
var marks = []screen.Mark{screen.MarkDone, screen.MarkAccepted, screen.MarkDue, screen.MarkFailing, screen.MarkInProgress, screen.MarkPending}

// partial renders one partial of the shared components alone.
func partial(t *testing.T, name string, data any) string {
	t.Helper()
	var out bytes.Buffer
	if err := templates["overview"].ExecuteTemplate(&out, name, data); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func status(s string, tone screen.Tone) screen.Value { return screen.Value{Text: s, Tone: tone} }

func TestEveryMarkDrawsItsSymbolOfTheSpriteThatOpensTheBody(t *testing.T) {
	page := rendered(t, refunds(t), "/")
	if !strings.Contains(page, "<body>\n<svg class=\"status-mark-sprite\" width=\"0\" height=\"0\" aria-hidden=\"true\" focusable=\"false\">\n<symbol ") {
		t.Error("the sprite of the marks does not open the body")
	}
	if n := strings.Count(page, "<symbol id=\"status-mark-"); n != len(marks) {
		t.Errorf("the sprite has %d symbols for %d marks", n, len(marks))
	}
	var all strings.Builder
	for _, m := range marks {
		if !strings.Contains(page, `<symbol id="status-mark-`+string(m)+`" viewBox="0 0 16 16">`) {
			t.Errorf("the sprite has no symbol of the mark %s", m)
		}
		got := partial(t, "status-mark", m)
		if want := `<svg class="status-mark" data-mark="` + string(m) + `" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" focusable="false"><use href="#status-mark-` + string(m) + `"/></svg>`; got != want {
			t.Errorf("the mark %s is drawn as %s", m, got)
		}
		all.WriteString(got + "\n")
	}
	golden(t, "partials/status-mark", []byte(all.String()))
	if got := partial(t, "status-mark", screen.Mark("")); got != "" {
		t.Errorf("no mark is drawn as %s", got)
	}
}

func TestAShareIsWrittenAsALengthInPercent(t *testing.T) {
	for share, want := range map[screen.Percent]string{0: "0%", 250: "2.5%", 2500: "25%", 3334: "33.34%", 10000: "100%"} {
		if got := percent(share); got != want {
			t.Errorf("%d: %s, want %s", share, got, want)
		}
	}
}

func TestAMeterDrawsItsSegmentsAndSaysEveryPartInItsLegend(t *testing.T) {
	byState := screen.NewMeter("Work items by state", []screen.MeterPart{
		{Word: status("delivered", screen.Positive), Count: 2, URL: "#delivered"},
		{Word: status("to deliver", screen.Attention), Count: 1, Note: "The verdict passes. Prepare the delivery."},
		{Word: status("failing", screen.Risk), Count: 1},
		{Word: status("waiting", screen.Neutral), Count: 0},
	})
	bySeverity := screen.NewMeter("Findings by severity", []screen.MeterPart{
		{Word: screen.Value{Text: "high"}, Count: 1, Level: 3},
		{Word: screen.Value{Text: "low"}, Count: 0, Level: 1},
	})
	got := partial(t, "meter", byState)
	golden(t, "partials/meter", []byte(got+"\n"+partial(t, "meter", bySeverity)+"\n"))
	for _, want := range []string{
		`<svg class="meter__bar" aria-hidden="true" focusable="false"><svg class="meter__segment" x="0%" width="50%" height="100%"><title>delivered: 2</title><rect class="meter__fill" data-tone="positive"/></svg>`,
		`<svg class="meter__segment" x="50%" width="25%" height="100%"><title>to deliver: 1</title><rect class="meter__fill" data-tone="attention"/></svg>`,
		`<svg class="meter__segment" x="75%" width="25%" height="100%"><title>failing: 1</title><rect class="meter__fill" data-tone="risk"/></svg></svg>`,
		`<ul class="meter__legend" aria-label="Work items by state">`,
		`<li class="meter__key"><span class="meter__word"><a class="meter__link" href="#delivered"><span class="badge badge--green">delivered</span></a></span><span class="meter__count">2</span></li>`,
		`<li class="meter__key"><span class="meter__word"><span class="badge badge--blue">to deliver</span></span><span class="meter__count">1</span><span class="meter__note">The verdict passes. Prepare the delivery.</span></li>`,
		`<li class="meter__key" data-empty="true"><span class="meter__word"><span class="badge">waiting</span></span><span class="meter__count">0</span></li>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the meter lacks %s:\n%s", want, got)
		}
	}
	if strings.Count(got, `<svg class="meter__segment"`) != 3 {
		t.Errorf("the part without members has a segment:\n%s", got)
	}
	levels := partial(t, "meter", bySeverity)
	for _, want := range []string{
		`<svg class="meter__segment" x="0%" width="100%" height="100%"><title>high: 1</title><rect class="meter__fill" data-level="3"/></svg>`,
		`<li class="meter__key"><span class="meter__word"><span class="meter__swatch" data-level="3" aria-hidden="true"></span>high</span><span class="meter__count">1</span></li>`,
		`<li class="meter__key" data-empty="true"><span class="meter__word"><span class="meter__swatch" data-level="1" aria-hidden="true"></span>low</span><span class="meter__count">0</span></li>`,
	} {
		if !strings.Contains(levels, want) {
			t.Errorf("the meter of levels lacks %s:\n%s", want, levels)
		}
	}
}

func TestAMeterOfAnEmptySetShowsItsLegendOnlyAndOneWithoutPartsNothing(t *testing.T) {
	none := partial(t, "meter", screen.NewMeter("Work items by state", []screen.MeterPart{{Word: status("delivered", screen.Positive)}}))
	if strings.Contains(none, "<svg") || !strings.Contains(none, `<li class="meter__key" data-empty="true">`) {
		t.Errorf("the meter of a set without members is:\n%s", none)
	}
	if got := partial(t, "meter", screen.NewMeter("Work items by state", nil)); got != "" {
		t.Errorf("the meter without parts is %q", got)
	}
}

func TestAMeterListShowsEachRowWithItsBarAndItsFigureInWords(t *testing.T) {
	rows := []screen.MeterRow{
		screen.NewMeterRow(screen.Value{Text: "Refund ledger", URL: "/work/refund-ledger"}, status("to validate", screen.Attention), "3 of 5 work items delivered", []screen.MeterPart{
			{Word: status("delivered", screen.Positive), Count: 3},
			{Word: status("to validate", screen.Attention), Count: 2},
		}),
		screen.NewMeterRow(screen.Value{Text: "Success criteria"}, screen.Value{}, "13 of 17 criteria met", []screen.MeterPart{
			{Word: status("met", screen.Positive), Count: 13},
			{Word: screen.Value{Text: "not met"}, Count: 4, Rest: true},
		}),
		screen.NewMeterRow(screen.Value{Text: "Points rollout"}, screen.Value{}, "No work item is defined yet.", nil),
	}
	got := partial(t, "meter-list", rows)
	golden(t, "partials/meter-list", []byte(got+"\n"))
	for _, want := range []string{
		"<ul class=\"meter-list\">\n<li class=\"meter meter--row\"><span class=\"meter__label\"><a href=\"/work/refund-ledger\">Refund ledger</a> <span class=\"badge badge--blue\">to validate</span></span><svg class=\"meter__bar\"",
		`<span class="meter__label">Success criteria</span><svg class="meter__bar" aria-hidden="true" focusable="false"><svg class="meter__segment" x="0%" width="76.48%" height="100%"><title>met: 13</title><rect class="meter__fill" data-tone="positive"/></svg><svg class="meter__segment" x="76.48%" width="23.52%" height="100%"><title>not met: 4</title><rect class="meter__fill" data-rest="true"/></svg></svg><span class="meter__figure">13 of 17 criteria met</span></li>`,
		`<li class="meter meter--row"><span class="meter__label">Points rollout</span><span class="meter__figure">No work item is defined yet.</span></li>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the list lacks %s:\n%s", want, got)
		}
	}
	if got := partial(t, "meter-list", []screen.MeterRow(nil)); got != "" {
		t.Errorf("the list without rows is %q", got)
	}
}

func TestTheStatsShowACountWithItsUnitAValueInWordsOrTheAgeOfAnInstant(t *testing.T) {
	at := time.Date(2026, 11, 12, 9, 30, 0, 0, time.UTC)
	stats := []screen.Stat{
		{Label: "Phases done", Count: 7, Unit: "of 8"},
		{Label: "Work items", Count: 0, Note: []screen.Value{{Text: "No work item is defined yet."}}},
		{Label: "Close-out", Words: []screen.Value{{Text: "Close-out", URL: "/close-out"}, status("met", screen.Positive)}, Note: []screen.Value{{Text: "changed", At: at, Age: "5 days ago"}}},
		{Label: "Latest run", Count: 5, Unit: "days ago", At: at},
		{Label: "Latest run", Unit: "less than a minute ago", At: at},
	}
	got := partial(t, "stats", stats)
	golden(t, "partials/stats", []byte(got+"\n"))
	for _, want := range []string{
		"<dl class=\"stat-group\">\n<div class=\"stat\"><dt class=\"stat__label\">Phases done</dt><dd class=\"stat__value\">7 <span class=\"stat__unit\">of 8</span></dd></div>",
		`<div class="stat"><dt class="stat__label">Work items</dt><dd class="stat__value">0<span class="stat__note">No work item is defined yet.</span></dd></div>`,
		`<div class="stat"><dt class="stat__label">Close-out</dt><dd class="stat__value stat__value--words"><a href="/close-out">Close-out</a> <span class="badge badge--green">met</span><span class="stat__note">changed <time datetime="2026-11-12T09:30:00Z" title="2026-11-12 09:30 UTC" data-time="age" data-script-owns="title children">5 days ago</time></span></dd></div>`,
		`<dd class="stat__value"><time datetime="2026-11-12T09:30:00Z" title="2026-11-12 09:30 UTC" data-time="age" data-script-owns="title children"><span class="stat__count" data-time-count>5</span> <span class="stat__unit" data-time-unit>days ago</span></time></dd>`,
		`<span class="stat__count" data-time-count></span> <span class="stat__unit" data-time-unit>less than a minute ago</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the stats lack %s:\n%s", want, got)
		}
	}
	if got := partial(t, "stats", []screen.Stat(nil)); got != "" {
		t.Errorf("no stat is %q", got)
	}
	// The band of a panel holds the same stats.
	band := partial(t, "stat-band", stats[:1])
	if want := "<dl class=\"stat-group stat-group--band\">\n<div class=\"stat\"><dt class=\"stat__label\">Phases done</dt><dd class=\"stat__value\">7 <span class=\"stat__unit\">of 8</span></dd></div>\n</dl>"; band != want {
		t.Errorf("the band of the stats is %q, want %q", band, want)
	}
}

func TestAPipelineShowsTheMarkOfEachPhaseWithItsNameAndItsWordForAssistiveTechnology(t *testing.T) {
	p := screen.Pipeline{Steps: []screen.PipelineStep{
		{Name: screen.Value{Text: "Research", URL: "/research/"}, Mark: screen.MarkDone, Status: status("done", screen.Positive)},
		{Name: screen.Value{Text: "Close-out"}, Mark: screen.MarkPending, Status: status("not started", screen.Neutral)},
	}}
	got := partial(t, "pipeline", p)
	golden(t, "partials/pipeline", []byte(got+"\n"))
	for _, want := range []string{
		"<ol class=\"pipeline\">\n<li class=\"pipeline__step\"><span class=\"pipeline__marker\">" + partial(t, "status-mark", screen.MarkDone) + `</span><span class="visually-hidden">Research, done</span></li>`,
		`<span class="visually-hidden">Close-out, not started</span></li>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the pipeline lacks %s:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<a ") {
		t.Errorf("the pipeline holds a link:\n%s", got)
	}
}

func TestAPhaseMapShowsEachPhaseWithItsFactsAndTheActionsThatWaitInIt(t *testing.T) {
	half := []screen.MeterSegment{{Word: "settled", Count: 1, Tone: screen.Positive, Width: 5000}, {Word: "the rest", Count: 1, Rest: true, Start: 5000, Width: 5000}}
	p := screen.Pipeline{Steps: []screen.PipelineStep{
		{Name: screen.Value{Text: "Research", URL: "/research/"}, Mark: screen.MarkDone, Status: status("done", screen.Positive), Figure: "11 of 11", Unit: "questions", Bar: []screen.MeterSegment{{Word: "answered", Count: 11, Tone: screen.Positive, Width: 10000}}, Documents: "1 document"},
		{
			Name: screen.Value{Text: "Decisions", URL: "/decisions/"}, Mark: screen.MarkDue, Status: status("needs you", screen.Attention), Figure: "1 of 2", Unit: "decisions", Bar: half, Documents: "2 documents", Next: true,
			Waits: []screen.PhaseWait{{Words: []screen.Value{{Text: "Settle 1 decision", URL: "#needs-decision"}}, Skill: "settling-questions", Mark: screen.MarkDue, Tone: screen.Attention}},
		},
		{
			Name: screen.Value{Text: "Validation", URL: "/verdicts/"}, Mark: screen.MarkDue, Status: status("needs you", screen.Attention), Figure: "0 of 4", Unit: "work items", Documents: "3 documents",
			Waits: []screen.PhaseWait{{Words: []screen.Value{{Text: "Fix "}, {Text: "Refund ledger entry", URL: "/work/refund-ledger-q7wd"}}, Mark: screen.MarkFailing, Tone: screen.Risk}},
		},
		{Name: screen.Value{Text: "Close-out"}, Mark: screen.MarkPending, Status: status("not started", screen.Neutral), Documents: "0 documents"},
	}}
	got := partial(t, "phase-map", p)
	golden(t, "partials/phase-map", []byte(got+"\n"))
	arrow := `<svg class="phase-map__arrow" aria-hidden="true" focusable="false">`
	for _, want := range []string{
		// The first phase has no arrow to it.
		"<li class=\"phase-map__phase\">\n<div class=\"phase-map__panel\">\n<h3 class=\"phase-map__name\">" + partial(t, "status-mark", screen.MarkDone) + `<a href="/research/">Research</a></h3>` + "\n" + `<p class="phase-map__fact"><span class="phase-map__figure">11 of 11</span> <span class="phase-map__unit">questions</span></p>` + "\n" + partial(t, "meter-bar", p.Steps[0].Bar) + "\n" + `<p class="phase-map__state"><span class="badge badge--green">done</span> <span class="phase-map__documents">1 document</span></p>` + "\n</div>\n</li>",
		// The phase of the next action says so before its name.
		"<li class=\"phase-map__phase\" data-next=\"true\">\n<div class=\"phase-map__panel\">" + arrow,
		"<p class=\"phase-map__next\">Next action</p>\n<h3 class=\"phase-map__name\">" + partial(t, "status-mark", screen.MarkDue) + `<a href="/decisions/">Decisions</a></h3>`,
		"<ul class=\"phase-map__waits\">\n<li class=\"phase-map__wait\" data-tone=\"attention\">" + partial(t, "status-mark", screen.MarkDue) + `<span class="phase-map__action"><a href="#needs-decision">Settle 1 decision</a></span><code class="phase-map__skill">settling-questions</code></li>` + "\n</ul>",
		// An action without a skill, on the fill of what fails.
		`<li class="phase-map__wait" data-tone="risk">` + partial(t, "status-mark", screen.MarkFailing) + `<span class="phase-map__action">Fix <a href="/work/refund-ledger-q7wd">Refund ledger entry</a></span></li>`,
		// A phase that counts nothing and has no page.
		`<h3 class="phase-map__name">` + partial(t, "status-mark", screen.MarkPending) + "Close-out</h3>\n" + `<p class="phase-map__state"><span class="badge">not started</span> <span class="phase-map__documents">0 documents</span></p>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the phase map lacks %s:\n%s", want, got)
		}
	}
	if n := strings.Count(got, arrow); n != 3 {
		t.Errorf("the phase map has %d arrows between its four phases", n)
	}
	if n := strings.Count(got, "data-next"); n != 1 {
		t.Errorf("%d phases hold the next action", n)
	}
}

func TestTheFilterOfAListIsHiddenUntilTheScriptShowsIt(t *testing.T) {
	filter := &screen.Filter{
		ID: "find", Label: "Find a finding", Unit: "findings", Total: 14, Empty: "No finding matches the filter.", More: "Filter by disposition and severity",
		Facets: []screen.Facet{
			{Key: "disposition", Label: "Disposition", Values: []screen.FacetValue{{Key: "no-disposition", Text: "no disposition", Count: 7}, {Key: "applied", Text: "applied", Count: 7}}},
			{Key: "severity", Label: "Severity", Values: []screen.FacetValue{{Key: "high", Text: "high", Count: 4}, {Key: "low", Text: "low", Count: 10}}},
		},
	}
	got := partial(t, "list-filter", filter)
	golden(t, "partials/list-filter", []byte(got+"\n"))
	wants(t, "the filter", got,
		`<div class="list-filter" id="find" data-filter data-filter-unit="findings">`,
		`<search class="list-filter__form" data-filter-form data-script-owns="hidden" hidden>`,
		`<label class="list-filter__label" for="find-words">Find a finding</label>`,
		`<input class="list-filter__input" id="find-words" type="search" autocomplete="off" spellcheck="false" data-filter-words>`,
		`<button class="list-filter__more" type="button" aria-expanded="false" aria-controls="find-facets" data-filter-more data-script-owns="aria-expanded">Filter by disposition and severity</button>`,
		`<div class="list-filter__facets" id="find-facets">`,
		`<div class="list-filter__facet" role="group" aria-labelledby="find-disposition">`,
		`<button class="list-filter__value" type="button" id="find-disposition-no-disposition" aria-pressed="false" data-filter-value="disposition:no-disposition" data-script-owns="aria-pressed">no disposition <span class="list-filter__count">7</span></button>`,
		`<output class="list-filter__result" for="find-words" data-filter-result data-script-owns="children">14 findings</output>`,
		`<p class="list-filter__empty" data-filter-empty data-script-owns="hidden" hidden>No finding matches the filter. <button class="button button--secondary button--sm" type="button" data-filter-clear>Clear the filter</button></p>`,
	)
	words := *filter
	words.Facets, words.More = nil, ""
	if got := partial(t, "list-filter", &words); strings.Contains(got, "data-filter-more") || strings.Contains(got, "list-filter__facets") || !strings.Contains(got, "data-filter-words") {
		t.Errorf("the filter without a facet is %s", got)
	}
	if got := partial(t, "list-filter", (*screen.Filter)(nil)); got != "" {
		t.Errorf("a list without a filter shows %q", got)
	}
	// A record says its traits, and the key of a skill says the trait that
	// it sets in the filter.
	list := screen.List{Columns: []screen.Column{{Text: "Finding", Kind: screen.Title}}, Groups: []screen.ListGroup{{Rows: []screen.ListRow{{Traits: []screen.Trait{{Facet: "disposition", Value: "applied"}, {Facet: "severity", Value: "low"}}, Cells: []screen.ListCell{{Values: []screen.Value{{Text: "A"}}}}}}}}}
	wants(t, "the list", partial(t, "record-list", list), `<tbody role="rowgroup" data-filter-group>`, `<tr class="record-list__row" role="row" data-filter-row="disposition:applied severity:low">`)
	bars := screen.BarList{Title: "Runs by skill", Rows: []screen.BarRow{{Label: screen.Value{Text: "alpha", Code: true, URL: "#find"}, Sets: screen.Trait{Facet: "skill", Value: "alpha"}, Count: 2}, {Label: screen.Value{Text: "2 other skills"}, Count: 2}}}
	wants(t, "the keys", partial(t, "bar-list", bars),
		`<th class="bar-list__label" scope="row"><a href="#find" data-filter-set="skill:alpha"><code>alpha</code></a></th>`,
		`<th class="bar-list__label" scope="row">2 other skills</th>`,
	)
}

func TestTheFilterOfALongListStandsDirectlyAboveItsRecords(t *testing.T) {
	big := large()
	wants(t, "the work page", rendered(t, big, "/work/"),
		"</details>\n<div class=\"list-filter\" id=\"find\" data-filter data-filter-unit=\"work items\">",
		"<output class=\"list-filter__result\" for=\"find-words\" data-filter-result data-script-owns=\"children\">17 work items</output>",
		"</search>\n</div>\n<section class=\"work-package\" id=\"without-a-package\" aria-labelledby=\"without-a-package-title\" data-filter-group>",
	)
	wants(t, "the validation page", rendered(t, big, "/verdicts/"),
		"<label class=\"list-filter__label\" for=\"find-words\">Find a work item</label>",
		"</search>\n</div>\n<div class=\"work-list\">",
	)
	wants(t, "the decisions page", rendered(t, big, "/decisions/"),
		"</search>\n</div>\n\n<section class=\"page-section\" aria-labelledby=\"settled\" data-filter-group>",
		`<details class="record-group" id="deprecated" data-filter-group>`,
	)
	for _, p := range []string{"/work/", "/verdicts/", "/decisions/", "/log/", "/critiques/", "/research/"} {
		if page := rendered(t, refunds(t), p); strings.Contains(page, "data-filter-form") {
			t.Errorf("the short list of %s has a filter", p)
		}
	}
}

func TestADocumentSaysThatNoRunChangedItOnlyWhenItsPageSaysSo(t *testing.T) {
	if got := partial(t, "record-foot", screen.Record{Unchanged: "No run changed this document."}); !strings.Contains(got, `<p class="record-foot__empty">No run changed this document.</p>`) || strings.Contains(got, `id="history"`) {
		t.Errorf("the foot of a document that no run changed is %s", got)
	}
	if got := partial(t, "record-foot", screen.Record{}); strings.Contains(got, "record-foot__empty") || strings.Contains(got, `id="history"`) {
		t.Errorf("the foot of a run is %s", got)
	}
}
