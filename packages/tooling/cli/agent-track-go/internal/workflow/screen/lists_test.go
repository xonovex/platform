package screen

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

func TestTheValidationPageShowsTheProofOfEachItemWithItsVerdictAndItsTreeCheck(t *testing.T) {
	page := build(t, refunds(t), "/verdicts/")
	v := page.Body.(ValidationSection)
	if v.Tree != "Tree check: 1 matches, 1 differs, 1 worktree elsewhere and 1 not checked." || !v.Checked || v.Shared != "The same for all 3 verdicts: written by agent." {
		t.Errorf("the page says %q, checked %t, and shares %q", v.Tree, v.Checked, v.Shared)
	}
	if v.Action != link("Check every work item now", "/_/check?bundle=&return=%2Fverdicts%2F") || len(v.Earlier) != 0 {
		t.Errorf("the action is %+v, the earlier verdicts %+v", v.Action, v.Earlier)
	}
	var parts []string
	for _, p := range v.Summary.Parts {
		parts = append(parts, p.Word.Text+" "+itoa(p.Count))
		if p.Note == "" {
			t.Errorf("%s has no meaning", p.Word.Text)
		}
	}
	if want := []string{"not validated 1", "failing 1", "self-checked 1", "changed 1"}; !reflect.DeepEqual(parts, want) {
		t.Errorf("the summary is %q", parts)
	}
	if want := []NavEntry{part("Summary", "summary"), part("Proof", "proof")}; !reflect.DeepEqual(page.Frame.Outline, want) {
		t.Errorf("the outline is %+v", page.Frame.Outline)
	}
	api, ledger, report := v.Rows[0], v.Rows[2], v.Rows[3]
	if api.Proof != word("self-checked", Attention) || api.Item != link("Refund API", "/work/refund-api-k3ne") || api.Verdict != link("Verdict", "/verdicts/refund-api-k3ne") || api.Age.At.IsZero() {
		t.Errorf("the row of the API is %+v", api)
	}
	if !reflect.DeepEqual(api.Meta, []Value{text("self check")}) || api.Count != "2 of 2" || api.Unit != "criteria pass" || api.Check.State != word("matches", Positive) {
		t.Errorf("the row of the API has %+v, %s %s and the check %+v", api.Meta, api.Count, api.Unit, api.Check.State)
	}
	if !reflect.DeepEqual(ledger.Pips, []Value{word("pass", Positive), word("fail", Risk)}) || ledger.Count != "1 of 2" {
		t.Errorf("the row of the ledger has %+v, %s", ledger.Pips, ledger.Count)
	}
	if v.Rows[1].Unit != "criterion passes" {
		t.Errorf("one criterion %s", v.Rows[1].Unit)
	}
	if report.Verdict != (Value{}) || report.Pips != nil || report.Count != "" || report.Meta != nil || !report.Check.At.At.IsZero() {
		t.Errorf("the row of an item without a verdict is %+v", report)
	}
}

func TestAVerdictThatIsNotTheLatestOfACurrentItemStandsWithTheEarlierVerdicts(t *testing.T) {
	s := refunds(t)
	for i, item := range s.Bundles[0].View.Items {
		if item.Work == "work/refund-api-k3ne" {
			s.Bundles[0].View.Items[i].Progress.Verdict = nil
		}
	}
	page := build(t, s, "/verdicts/")
	v := page.Body.(ValidationSection)
	if len(v.Earlier) != 1 || v.Earlier[0].Main[0].URL != "/verdicts/refund-api-k3ne" || v.Earlier[0].Main[1] != text("self check") {
		t.Errorf("the earlier verdicts are %+v", v.Earlier)
	}
	if v.Shared != "The same for all 2 verdicts: independent, written by agent." || v.Rows[1].Meta != nil {
		t.Errorf("the page shares %q and the row keeps %+v", v.Shared, v.Rows[1].Meta)
	}
	if got := page.Frame.Outline[len(page.Frame.Outline)-1]; !reflect.DeepEqual(got, part("Earlier verdicts", "earlier-verdicts")) {
		t.Errorf("the outline ends with %+v", got)
	}
}

func TestTheTreeChecksOfAListAreOneSentence(t *testing.T) {
	for want, c := range map[string]struct {
		found   []string
		checked bool
	}{
		"":                                     {nil, false},
		"No tree check ran for the work item.": {[]string{"not checked"}, false},
		"No tree check ran for any of the 3 work items.":      {[]string{"not checked", "not checked", "not checked"}, false},
		"Tree check: 1 matches.":                              {[]string{"matches"}, true},
		"Tree check: 2 matches, 1 differs and 1 not checked.": {[]string{"matches", "differs", "matches", "not checked"}, true},
	} {
		if got := treeLead(c.found, c.checked); got != want {
			t.Errorf("%v: %q, want %q", c.found, got, want)
		}
	}
	plain := build(t, loyalty(t), "/verdicts/").Body.(ValidationSection)
	if plain.Checked || plain.Tree != "No tree check ran for any of the 3 work items." {
		t.Errorf("a bundle without a tree check says %q, checked %t", plain.Tree, plain.Checked)
	}
}

func TestTheDeliveryPageGroupsTheItemsByTheWordOfTheirDelivery(t *testing.T) {
	page := build(t, refunds(t), "/deliveries/")
	d := page.Body.(DeliverySection)
	if got := page.Head.Lead[0].Text; got != "4 work items: 1 prepared and 3 not prepared." {
		t.Errorf("the lead is %q", got)
	}
	if want := []NavEntry{part("Summary", "summary"), part("Prepared", "delivery-prepared"), part("Not prepared", "delivery-not-prepared")}; !reflect.DeepEqual(page.Frame.Outline, want) {
		t.Errorf("the outline is %+v", page.Frame.Outline)
	}
	if len(d.Groups) != 2 || len(d.Summary.Parts) != 2 || d.Summary.Parts[0].Word != word("prepared", Attention) || d.Summary.Parts[0].Count != 1 || d.Summary.Parts[1].Note != "The item has no commit message and no pull request description." {
		t.Fatalf("the page has %d groups and the summary %+v", len(d.Groups), d.Summary.Parts)
	}
	prepared, rest := d.Groups[0], d.Groups[1]
	if prepared.ID != "delivery-prepared" || prepared.Word != word("prepared", Attention) || prepared.Count != 1 || prepared.Unit != "work item" || prepared.Titles != nil || len(prepared.Rows) != 1 {
		t.Fatalf("the prepared group is %+v", prepared)
	}
	row := prepared.Rows[0]
	if row.Item != link("Refund API", "/work/refund-api-k3ne") || len(row.Commits) != 2 || row.Commits[0] != link("Rename the refund module", "/deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm") {
		t.Errorf("the row is %+v", row)
	}
	if !reflect.DeepEqual(row.PullRequest, []Value{link("Pull request of refund-api-k3ne", "/deliveries/refund-api-k3ne/pull-request")}) || len(row.Comments) != 2 || row.Comments[1].URL != "/deliveries/refund-api-k3ne/comments/wnd4" {
		t.Errorf("the documents of the row are %+v and %+v", row.PullRequest, row.Comments)
	}
	if rest.Word != word("not prepared", Neutral) || rest.Count != 3 || rest.Unit != "work items" || rest.Rows != nil || len(rest.Titles) != 3 || rest.Titles[0] != link("Refund email", "/work/refund-email-c5rt") {
		t.Errorf("the group without documents is %+v", rest)
	}
	empty := siteOf(refunds(t))
	empty.bundles[0].View = &snapshot.View{Model: empty.bundles[0].View.Model}
	none := empty.deliverySection(empty.bundles[0])
	if none.head.Lead[0].Text != "The change has no current work item." || none.outline != nil || len(none.body.(DeliverySection).Groups) != 0 {
		t.Errorf("a change without work items shows %+v", none)
	}
	proof := empty.validationSection(empty.bundles[0])
	if got := proof.body.(ValidationSection); got.Tree != "" || len(got.Rows) != 0 || len(got.Earlier) != 3 || !reflect.DeepEqual(proof.outline, []NavEntry{part("Earlier verdicts", "earlier-verdicts")}) {
		t.Errorf("a change without work items shows the proof %+v with the outline %+v", got, proof.outline)
	}
}

func TestTheCriteriaOfAListCountTheirResultsInWords(t *testing.T) {
	pass, accepted, fail, blocked, none := word("pass", Positive), proofClass(snapshot.Accepted), word("fail", Risk), word("blocked", Risk), word("no result", Neutral)
	for want, results := range map[string][]Value{
		"0 of 0 criteria pass":                                          nil,
		"1 of 1 criterion passes":                                       {pass},
		"2 of 2 criteria pass":                                          {pass, pass},
		"1 of 2 criteria pass, 1 accepted":                              {pass, accepted},
		"1 of 3 criteria pass, 2 fail":                                  {pass, fail, blocked},
		"0 of 1 criterion passes, 1 fails":                              {fail},
		"1 of 5 criteria pass, 1 accepted, 1 fails, 2 without a result": {pass, accepted, fail, none, none},
	} {
		rows := make([]Criterion, len(results))
		for i, r := range results {
			rows[i].Result = r
		}
		got := criteriaOf(rows, true)
		if got.Count != want || !got.Folded || !reflect.DeepEqual(got.Pips, results) {
			t.Errorf("%+v: %q with the pips %+v, want %q", results, got.Count, got.Pips, want)
		}
	}
}

func TestTheIDOfADecisionInASentenceIsALinkOnlyWhenItNamesADecision(t *testing.T) {
	s, b := refundsBundle(t)
	window := "/decisions/refund-window-7k2f"
	for sentence, want := range map[string][]Value{
		"":                               nil,
		"The refund arrives in one day.": {text("The refund arrives in one day.")},
		"refund-window-7k2f":             {link("refund-window-7k2f", window)},
		"It holds decisions/refund-window-7k2f and ledger-owner-m3ab, not follow-up-zzzz or work/refund-api-k3ne.": {
			text("It holds "), link("decisions/refund-window-7k2f", window), text(" and "), link("ledger-owner-m3ab", "/decisions/ledger-owner-m3ab"), text(", not follow-up-zzzz or work/refund-api-k3ne."),
		},
	} {
		if got := s.cited(b, sentence); !reflect.DeepEqual(got, want) {
			t.Errorf("%q is %+v, want %+v", sentence, got, want)
		}
	}
}

func TestTheRowOfACriterionIsOpenWhenItFailsOrItsAcceptanceIsInQuestion(t *testing.T) {
	s, b := refundsBundle(t)
	window := link("Refund within one day", "/decisions/refund-window-7k2f")
	for name, c := range map[string]struct {
		outcome workflow.Outcome
		c       progress.Criterion
		result  Value
		open    bool
		facts   int
	}{
		"a pass":                 {workflow.Pass, progress.Criterion{}, word("pass", Positive), false, 0},
		"a failure":              {workflow.Fail, progress.Criterion{}, word("fail", Risk), true, 0},
		"no result":              {"", progress.Criterion{}, outcome(""), false, 0},
		"an accepted failure":    {workflow.Fail, progress.Criterion{Outcome: workflow.Fail, AcceptedBy: "decisions/refund-window-7k2f"}, word("accepted", Positive), true, 1},
		"a withdrawn acceptance": {workflow.Fail, progress.Criterion{Outcome: workflow.Fail, Withdrawn: []progress.Withdrawal{{Decision: "decisions/refund-window-7k2f"}}}, word("fail", Risk), true, 1},
	} {
		got := s.criterionRow(b, "c 1", "The sentence.", c.outcome, c.c)
		if got.ID != "criterion-c-1" || got.Code != "c 1" || !reflect.DeepEqual(got.Text, []Value{text("The sentence.")}) || got.Result != c.result || got.Open != c.open || len(got.Facts) != c.facts {
			t.Errorf("%s: %+v", name, got)
		}
		if c.facts == 1 && (got.Facts[0].Label != "Acceptance" || !reflect.DeepEqual(got.Facts[0].Values[1], window)) {
			t.Errorf("%s: the acceptance is %+v", name, got.Facts[0])
		}
	}
	both := s.criterionRow(b, "c1", "", workflow.Fail, progress.Criterion{Outcome: workflow.Fail, AcceptedBy: "decisions/refund-window-7k2f", Withdrawn: []progress.Withdrawal{{Decision: "decisions/ledger-owner-9xq3"}}})
	if got := both.Facts[0].Values; len(got) != 7 || got[3] != text(" ") || got[4] != text("The acceptance by ") {
		t.Errorf("an acceptance beside a withdrawn one is %+v", got)
	}
	if both.Text != nil {
		t.Errorf("a criterion without a sentence has the text %+v", both.Text)
	}
	if got := proseFacts("Verification", "Run the test.", "Evidence", ""); !reflect.DeepEqual(got, []Fact{{Label: "Verification", Values: []Value{text("Run the test.")}}}) {
		t.Errorf("the facts with a text are %+v", got)
	}
}
