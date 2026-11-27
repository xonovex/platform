package screen

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

func TestAFamilyShowsACardForEachChangeAndItsRoadmap(t *testing.T) {
	page := build(t, shop(t), "/")
	f, ok := page.Body.(Family)
	if !ok {
		t.Fatalf("the family page is %T", page.Body)
	}
	if page.Head.Title != "Shop" || page.Frame.Home != "/" || len(page.Frame.Nav) != 0 || f.Findings != nil || f.Roadmap == nil {
		t.Errorf("the family page is %+v with %+v", page.Head, f)
	}
	cards := map[string]Card{}
	for _, c := range f.Cards {
		cards[c.Name] = c
	}
	payments, checkout := cards["payments-api"], cards["checkout-ui"]
	if payments.Read != word("valid", Positive) || payments.Title != link("Payments API", "/payments-api/") || len(payments.Counts) != 4 {
		t.Errorf("the payments card is %+v", payments)
	}
	if !reflect.DeepEqual(checkout.DependsOn, []Value{link("Payments API", "/payments-api/")}) {
		t.Errorf("the checkout card depends on %+v", checkout.DependsOn)
	}
	if got := f.Roadmap.Facts[0].Values[0]; got != code("roadmap.md") {
		t.Errorf("the roadmap file is %+v", got)
	}
}

func TestAFamilyNamesAChangeOfItsRoadmapThatHasNoBundleAsCode(t *testing.T) {
	read := shopRead(t)
	read.Roadmap.Changes = append(read.Roadmap.Changes, workflow.RoadmapChange{Bundle: "checkout-ui", DependsOn: []string{"refunds"}})
	f := build(t, snapshot.OfFamily(snapshot.Snapshot{}, read, now), "/").Body.(Family)
	for _, c := range f.Cards {
		if c.Name == "checkout-ui" && !reflect.DeepEqual(c.DependsOn, []Value{code("refunds")}) {
			t.Errorf("the checkout card depends on %+v", c.DependsOn)
		}
	}
}

func TestAFamilyWithoutAValidRoadmapShowsItsFindingsAndItsDirectory(t *testing.T) {
	invalid := build(t, invalidRoadmap(t), "/")
	f := invalid.Body.(Family)
	if invalid.Head.Title != "shop" || f.Roadmap != nil || f.Findings == nil || len(f.Findings.Files) != 1 || f.Findings.Files[0].Items[0].Line != "line 2" {
		t.Errorf("the invalid roadmap shows %+v and %+v", invalid.Head, f.Findings)
	}
	if lead := f.Findings.Lead[0].Text; !strings.HasPrefix(lead, "No read of the roadmap has been valid") {
		t.Errorf("the lead is %q", lead)
	}
	late := build(t, outOfDateRoadmap(t), "/").Body.(Family)
	if late.Roadmap == nil || late.Findings == nil || late.Findings.Lead[0].At.IsZero() || late.Findings.Lead[0].Text != "The roadmap is out of date since" {
		t.Errorf("the out-of-date roadmap shows %+v", late.Findings)
	}
}

func TestACardOfAChangeWithoutAValidReadSaysSo(t *testing.T) {
	f := build(t, neverValid(t), "/").Body.(Family)
	for _, c := range f.Cards {
		if c.Name == "payments-api" && (c.Read != word("invalid", Risk) || !reflect.DeepEqual(c.Phase, []Value{text("no valid read")}) || c.NeedsYou != "not known" || c.Counts != nil) {
			t.Errorf("the invalid card is %+v", c)
		}
	}
}

func TestAChangeWhoseEveryPhaseIsNotStartedHasNoFurthestPhase(t *testing.T) {
	b := &bundle{Bundle: snapshot.Bundle{View: &snapshot.View{Phases: []snapshot.Phase{{Name: snapshot.Research, Status: snapshot.NotStarted}}}}}
	if got := furthest(b); !reflect.DeepEqual(got, []Value{text("not started")}) {
		t.Errorf("furthest %+v", got)
	}
	if got := progressSentence(b.View.Phases); got != "No phase has started." {
		t.Errorf("progress %q", got)
	}
}

func TestACardShowsTheResultOfTheCloseOut(t *testing.T) {
	read := shopRead(t)
	read.Members[1].Result.Model.CloseOut = &workflow.CloseOut{Result: workflow.Met}
	f := build(t, snapshot.OfFamily(snapshot.Snapshot{}, read, now), "/").Body.(Family)
	for _, c := range f.Cards {
		if c.Name == "payments-api" && c.CloseOut != word("met", Positive) {
			t.Errorf("the close-out of the card is %+v", c.CloseOut)
		}
	}
}

func TestTheFindingsPageOfABundleSaysWhatTheOtherPagesShow(t *testing.T) {
	for name, c := range map[string]struct {
		s      snapshot.Snapshot
		path   string
		tone   Tone
		levels string
	}{
		"never valid": {neverValid(t), "/payments-api/", Risk, "The latest read has 2 findings: 1 that fails, 1 that warns."},
		"out of date": {outOfDate(t), "/payments-api/findings/", Attention, "The latest read has 1 finding: 1 that fails, 0 that warn."},
		"valid":       {refunds(t), "/findings/", Positive, "The latest read has 0 findings."},
	} {
		page := build(t, c.s, c.path)
		f, ok := page.Body.(Findings)
		if !ok || f.Notice.Tone != c.tone || f.Levels != c.levels || !strings.HasPrefix(page.Head.Title, "Findings of ") {
			t.Errorf("%s: %+v with %+v", name, page.Head, f)
		}
	}
	late := build(t, outOfDate(t), "/payments-api/findings/").Body.(Findings)
	if late.Files[0].Link != link("plan.md", "/payments-api/plan") {
		t.Errorf("a finding of a document does not link its page: %+v", late.Files[0])
	}
	never := build(t, neverValid(t), "/payments-api/").Body.(Findings)
	if never.Files[0].Link != (Value{}) {
		t.Errorf("a finding of a bundle without a valid read links a page: %+v", never.Files[0])
	}
}
