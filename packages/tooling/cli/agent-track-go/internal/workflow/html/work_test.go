package html

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen"
)

// steps is a track whose Validate step is the next one.
var steps = []screen.Step{
	{Label: "Implement", Word: status("done", screen.Positive), Mark: screen.MarkDone, Link: screen.Value{Text: "Implementation notes", URL: "/implementation/a/notes"}},
	{Label: "Validate", Word: status("self-checked", screen.Attention), Mark: screen.MarkDue, Current: true},
	{Label: "Deliver", Word: status("not prepared", screen.Neutral), Mark: screen.MarkPending},
}

// wants reports each text that the output lacks.
func wants(t *testing.T, name, got string, texts ...string) {
	t.Helper()
	for _, want := range texts {
		if !strings.Contains(got, want) {
			t.Errorf("%s lacks %s:\n%s", name, want, got)
		}
	}
}

func TestATrackShowsEachStepWithItsMarkItsWordAndItsLinkAndNamesTheNextStep(t *testing.T) {
	full := partial(t, "step-track", steps)
	wants(t, "the track", full,
		`<div class="step-track">`,
		`<li class="step-track__step" data-mark="done"><svg class="status-mark" data-mark="done"`,
		`<span class="step-track__label">Implement</span><span class="visually-hidden">: </span><span class="step-track__body"><span class="step-track__word">done</span> <a class="step-track__link" href="/implementation/a/notes">Implementation notes</a></span></li>`,
		`<span class="step-track__word">self-checked</span><span class="visually-hidden"> (the next step)</span></span></li>`,
	)
	if strings.Count(full, "(the next step)") != 1 || strings.Count(full, `<li class="step-track__step"`) != 3 {
		t.Errorf("the track does not name one next step of three:\n%s", full)
	}
	compact := partial(t, "step-track-compact", steps)
	wants(t, "the compact track", compact,
		`<div class="step-track step-track--compact">`,
		`<span class="visually-hidden">Implement: </span><span class="step-track__word">done</span></li>`,
		`<span class="visually-hidden">Validate: </span><span class="step-track__word">self-checked</span><span class="visually-hidden"> (the next step)</span></li>`,
	)
	if strings.Contains(compact, "<a ") || strings.Contains(compact, "step-track__label") {
		t.Errorf("the compact track shows a link or a label:\n%s", compact)
	}
	heads := partial(t, "step-track-heads", steps)
	if want := `<span class="step-track__heads"><span class="step-track__head">Implement</span><span class="visually-hidden">, </span><span class="step-track__head">Validate</span><span class="visually-hidden">, </span><span class="step-track__head">Deliver</span></span>`; heads != want {
		t.Errorf("the heads of the track are %s", heads)
	}
}

func TestACriterionFoldsItsFactsOnlyInAFoldedListAndOnlyWhenItHasFacts(t *testing.T) {
	fact := []screen.Fact{{Label: "Evidence", Values: []screen.Value{{Text: "The test "}, {Text: "passes", URL: "/log/a"}, {Text: "."}}}}
	list := screen.Criteria{Folded: true, Rows: []screen.Criterion{
		{ID: "criterion-c1", Code: "c1", Result: status("pass", screen.Positive), Text: []screen.Value{{Text: "It works as "}, {Text: "refund-window-7k2f", URL: "/decisions/refund-window-7k2f"}, {Text: " says."}}, Facts: fact},
		{ID: "criterion-c2", Code: "c2", Result: status("fail", screen.Risk), Text: []screen.Value{{Text: "It is fast."}}, Facts: fact, Open: true},
		{ID: "criterion-c3", Code: "c3", Result: status("no result", screen.Neutral), Text: []screen.Value{{Text: "It is small."}}},
	}}
	folded := partial(t, "criteria", list)
	wants(t, "the folded list", folded,
		"<li class=\"criteria__item\" id=\"criterion-c1\" data-result=\"pass\">\n<details class=\"criteria__fold\" id=\"criterion-c1-facts\">\n<summary class=\"criteria__row\"><span class=\"criteria__result\"><span class=\"badge badge--green\">pass</span></span><code class=\"criteria__id\">c1</code><span class=\"criteria__text\">It works as <a href=\"/decisions/refund-window-7k2f\">refund-window-7k2f</a> says.</span></summary>",
		"<li class=\"criteria__item\" id=\"criterion-c2\" data-result=\"fail\">\n<details class=\"criteria__fold\" id=\"criterion-c2-facts\" open>",
		`<dt class="criteria__term">Evidence</dt><dd class="criteria__value">The test <a href="/log/a">passes</a>.</dd>`,
		"<li class=\"criteria__item\" id=\"criterion-c3\" data-result=\"no result\">\n<div class=\"criteria__row\">",
	)
	if strings.Count(folded, "<details") != 2 || strings.Count(folded, "<dl class=\"criteria__more\">") != 2 {
		t.Errorf("the folded list does not fold the two rows with facts:\n%s", folded)
	}
	list.Folded = false
	if shown := partial(t, "criteria", list); strings.Contains(shown, "<details") || strings.Count(shown, "<dl class=\"criteria__more\">") != 2 || strings.Count(shown, `<div class="criteria__row">`) != 3 {
		t.Errorf("the list that is not folded is:\n%s", shown)
	}
	pips := partial(t, "result-pips", []screen.Value{status("pass", screen.Positive), status("accepted", screen.Positive), status("fail", screen.Risk)})
	if want := `<span class="result-pips__row" aria-hidden="true"><span class="result-pips__pip" data-result="pass"></span><span class="result-pips__pip" data-result="accepted"></span><span class="result-pips__pip" data-result="fail"></span></span>`; pips != want {
		t.Errorf("the pips are %s", pips)
	}
}

func TestTheStatusPanelShowsThePipsBeforeItsSentenceAndItsFactsOnOneLine(t *testing.T) {
	panel := screen.StatusPanel{
		Pips:  []screen.Value{status("pass", screen.Positive), status("fail", screen.Risk)},
		Next:  []screen.Value{{Text: "1 of 2 criteria pass."}},
		Facts: []screen.Fact{{Label: "Source", Values: []screen.Value{{Text: "independent"}}}},
	}
	got := partial(t, "status-panel", panel)
	wants(t, "the panel", got,
		`<section class="status-panel" aria-labelledby="status">`,
		`<p class="status-panel__next"><span class="status-panel__pips result-pips"><span class="result-pips__row" aria-hidden="true">`,
		`</span></span> 1 of 2 criteria pass.</p>`,
		`<dl class="status-panel__facts">`,
		`<div class="status-panel__fact"><dt class="status-panel__term">Source</dt><dd class="status-panel__value">independent</dd></div>`,
	)
	if strings.Contains(got, "status-panel__track") || strings.Contains(got, "status-panel__check") {
		t.Errorf("a panel without a track and a check shows one:\n%s", got)
	}
	panel = screen.StatusPanel{Track: steps, Check: &screen.Check{About: "What a tree check is.", State: status("not checked", screen.Neutral), At: screen.Value{Text: "never"}, Action: "/check"}}
	got = partial(t, "status-panel", panel)
	wants(t, "the panel of an item", got, `<div class="status-panel__track"><div class="step-track">`, `never checked <a class="button button--secondary button--sm" href="/check">Check now</a></p>`+"\n"+`<p class="status-panel__check-about">What a tree check is.</p>`)
	if strings.Contains(got, "status-panel__next") || strings.Contains(got, "status-panel__facts") {
		t.Errorf("a panel without a sentence and facts shows one:\n%s", got)
	}
}

func TestTheLegendOfTheStatesExplainsTheMarksOnlyWhereThePageShowsThem(t *testing.T) {
	legend := screen.Legend{States: []screen.Meaning{{Word: status("waiting", screen.Neutral), Meaning: "The item waits."}}}
	plain := partial(t, "state-legend", legend)
	if !strings.Contains(plain, `<summary class="state-legend__summary">What the states mean</summary>`) || strings.Contains(plain, "The marks of a step") {
		t.Errorf("the legend without marks is:\n%s", plain)
	}
	legend.Marks = []screen.MarkMeaning{{Mark: screen.MarkDue, Meaning: "The step needs an action now."}}
	wants(t, "the legend with marks", partial(t, "state-legend", legend),
		`<summary class="state-legend__summary">What the states and the marks mean</summary>`,
		`<p class="state-legend__heading">The marks of a step</p>`,
		`<use href="#status-mark-due"/></svg><span class="visually-hidden">due</span></dt><dd class="state-legend__meaning">The step needs an action now.</dd>`,
	)
}

func TestTheWorkPageShowsTheSummaryAndARowForEachItemWithItsNote(t *testing.T) {
	page := rendered(t, refunds(t), "/work/")
	wants(t, "the work page", page,
		"<section class=\"work-summary\" aria-labelledby=\"summary\">\n<h2 class=\"visually-hidden\" id=\"summary\">Summary</h2>",
		`<ul class="meter__legend" aria-label="Work items by state">`,
		`<div class="step-totals__step"><dt class="step-totals__label">Implement</dt><dd class="step-totals__value"><ul class="step-totals__words"><li class="step-totals__word"><svg class="status-mark" data-mark="done"`,
		`<span><span class="step-totals__count">3</span> done</span></li>`,
		`<tr class="work-list__row" id="item-work-refund-ledger-q7wd" data-state="failing" data-tone="risk" data-filter-row="state:failing">`,
		`<a class="work-list__title" href="/work/refund-ledger-q7wd">Refund ledger entry</a><p class="work-list__note">c2 fails.</p></th>`,
		`<th class="work-list__head work-list__cell--age" scope="col">Last change</th>`,
		`<p class="work-list__shared">The same for all 4 work items: team payments, repository shop-app, written by agent, verified by dana.</p>`,
		"<p class=\"page-section__empty\">The package has no current work item.</p>",
	)
	if strings.Contains(page, "work-list__meta") {
		t.Error("a row repeats a fact that every row shares")
	}
	one := partial(t, "package-items", screen.WorkPackage{ID: "p", Title: "P", Rows: []screen.WorkRow{{ID: "item-a", State: status("waiting", screen.Neutral), Title: screen.Value{Text: "A", URL: "/work/a"}, Track: steps, Meta: []screen.Value{{Text: "team web"}, {Text: "repository shop-web"}}}}})
	wants(t, "the row of one item", one,
		`<tr class="work-list__row" id="item-a" data-state="waiting" data-filter-row="">`,
		`<a class="work-list__title" href="/work/a">A</a><p class="work-list__meta">team web<span class="visually-hidden">, </span><span aria-hidden="true"> · </span>repository shop-web</p></th>`,
	)
	if strings.Contains(one, "work-list__shared") || strings.Contains(one, "dependency-graph") || strings.Contains(one, "work-list__note") {
		t.Errorf("a package without a graph, a note and shared facts shows one:\n%s", one)
	}
	empty := rendered(t, neverValid(t), "/")
	if strings.Contains(empty, "work-summary") {
		t.Error("a page without work items shows the summary")
	}
}

func TestTheValidationPageWithoutATreeCheckSaysSoOneTimeAndOffersTheCheckOneTime(t *testing.T) {
	page := rendered(t, loyalty(t), "/verdicts/")
	wants(t, "the validation page", page,
		`<p class="tree-check__about">Run a tree check before you rely on a verdict: it tells whether the work is still as the verdict checked it.</p>`+"\n"+`<p class="tree-check__state"><span>No tree check ran for any of the 3 work items.</span> <a class="button button--secondary button--sm" href="/_/check?bundle=&amp;return=%2Fverdicts%2F">Check every work item now</a></p>`,
		`<caption class="visually-hidden">The proof of each current work item and its verdict</caption>`,
		`<a class="work-list__title" href="/work/points-api-r2xk">Points API</a><p class="work-list__note"><a href="/decisions/points-latency-kept-q3fa">The slow points API ships as it is</a> accepts c2.</p></th>`,
		`<span class="work-list__quiet">no verdict</span>`,
		`<span class="work-list__quiet">no result</span>`,
	)
	if strings.Contains(page, "work-list__cell--tree") || strings.Count(page, "/_/check?") != 1 || strings.Contains(page, "earlier-verdicts") {
		t.Error("the page shows a tree check that did not run, or earlier verdicts that it does not have")
	}
	checked := rendered(t, refunds(t), "/verdicts/")
	wants(t, "the checked validation page", checked,
		`<td class="work-list__cell work-list__cell--tree" data-label="Tree check"><span class="badge badge--green">matches</span> <span class="work-list__quiet"><time `,
		`<td class="work-list__cell work-list__cell--tree" data-label="Tree check"><span class="badge">not checked</span> <span class="work-list__quiet">never</span> <a class="work-list__action"`,
		`<tr class="work-list__row" data-tone="risk" data-filter-row="proof:failing">`,
	)
}

func TestTheDeliveryPageShowsATableForAGroupWithDocumentsAndTheTitlesForAGroupWithout(t *testing.T) {
	page := rendered(t, refunds(t), "/deliveries/")
	wants(t, "the delivery page", page,
		`<ul class="meter__legend" aria-label="Work items by delivery">`,
		`<h2 class="page-section__title delivery-group__title" id="delivery-prepared"><span class="badge badge--blue">prepared</span><span class="page-section__count">1</span><span class="visually-hidden"> work item</span></h2>`,
		`<td class="work-list__cell work-list__cell--documents" data-label="Pull request"><ul class="work-list__docs"><li class="work-list__doc"><a href="/deliveries/refund-api-k3ne/pull-request">Pull request of refund-api-k3ne</a></li></ul></td>`,
		"<ul class=\"title-list\" aria-labelledby=\"delivery-not-prepared\">\n<li class=\"title-list__item\"><a href=\"/work/refund-email-c5rt\">Refund email</a></li>",
	)
	var none bytes.Buffer
	if err := templates["delivery-section"].ExecuteTemplate(&none, "delivery-documents", []screen.Value(nil)); err != nil || none.String() != `<span class="work-list__quiet">none</span>` {
		t.Errorf("a cell without documents is %s, error %v", none.String(), err)
	}
}
