package screen

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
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
	if payments.Read != (Value{}) || payments.Title != link("Payments API", "/payments-api/") || payments.Needs != text("Nothing needs you now.") || payments.CloseOut != (Value{}) {
		t.Errorf("the payments card is %+v", payments)
	}
	if got := payments.Phases.Steps; len(got) != 8 || got[4].Name.Text != "Work" || got[4].Mark != MarkDone || payments.Progress != "Work is done. 3 of 8 phases done." {
		t.Errorf("the phases of the payments card are %+v with %q", got, payments.Progress)
	}
	if got := payments.Work; got.Label != "Work items by state" || len(got.Parts) != 1 || got.Parts[0].Count != 1 || len(got.Segments) != 1 {
		t.Errorf("the work of the payments card is %+v", got)
	}
	if checkout.Needs != word("1 thing needs you", Attention) || checkout.Work.Parts != nil || checkout.Progress != "Plan is done. 1 of 8 phases done." {
		t.Errorf("the checkout card is %+v", checkout)
	}
	if !f.Valid || !reflect.DeepEqual(f.Stats, []Stat{{Label: "Changes", Count: 2}, {Label: "Changes that need you", Count: 1, Unit: "of 2"}, {Label: "Changes with a close-out", Count: 0, Unit: "of 2"}}) {
		t.Errorf("the family is valid %v with the stats %+v", f.Valid, f.Stats)
	}
	if page.Frame.Crumbs != nil {
		t.Errorf("the family page has the breadcrumb %+v", page.Frame.Crumbs)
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

func TestACardOfAChangeWithoutAValidReadShowsTheStateOfTheReadAndNoStatus(t *testing.T) {
	f := build(t, neverValid(t), "/").Body.(Family)
	if f.Valid {
		t.Error("the family says that every read is valid")
	}
	for _, c := range f.Cards {
		if c.Name == "payments-api" && (c.Read != word("invalid", Risk) || c.Needs != (Value{}) || c.Phases.Steps != nil || c.Progress != "" || c.Work.Parts != nil) {
			t.Errorf("the invalid card is %+v", c)
		}
	}
}

func TestACardOfAnOutOfDateChangeShowsTheStateOfTheReadWithTheLastValidStatus(t *testing.T) {
	f := build(t, outOfDate(t), "/").Body.(Family)
	if f.Valid {
		t.Error("the family says that every read is valid")
	}
	for _, c := range f.Cards {
		switch c.Name {
		case "payments-api":
			if c.Read != word("out of date", Attention) || len(c.Phases.Steps) != 8 || c.Needs != text("Nothing needs you now.") {
				t.Errorf("the out-of-date card is %+v", c)
			}
		default:
			if c.Read != (Value{}) {
				t.Errorf("the card of a valid change shows the read %+v", c.Read)
			}
		}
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
	if got := f.Stats[2]; !reflect.DeepEqual(got, Stat{Label: "Changes with a close-out", Count: 1, Unit: "of 2"}) {
		t.Errorf("the stat of the close-outs is %+v", got)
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
