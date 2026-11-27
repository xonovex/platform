package pages

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/pages/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

func TestTheLinksOfABodyOfALoneBundleLeadToItsPages(t *testing.T) {
	s := siteOf(refunds(t), 1)
	in := func(dir string) resolver { return resolver{site: s, at: s.bundles[0], dir: dir} }
	for _, c := range []struct {
		r           resolver
		destination string
		want        markdown.Link
	}{
		{in("decisions"), "", markdown.Link{}},
		{in("decisions"), "?query", markdown.Link{}},
		{in("."), ".", markdown.Link{Href: "/"}},
		{in("decisions"), "../plan.md#Scope", markdown.Link{Href: "/plan#section-scope"}},
		{in("decisions"), "#Options considered", markdown.Link{Href: "#section-options-considered"}},
		{in("decisions"), "../other/", markdown.Link{}},
		{in("decisions"), "../work/index.md", markdown.Link{Href: "/work/"}},
		{in("decisions"), "../implementation/refund-api-k3ne/", markdown.Link{Href: "/work/"}},
		{in("decisions"), "../diagrams/flow.svg", markdown.Link{Href: serve.FileURL(s.bundles[0].Bundle, "flow.svg")}},
		{in("decisions"), "../diagrams/gone.svg", markdown.Link{}},
		{in("decisions"), "refund-window-7k2f", markdown.Link{Href: "/decisions/refund-window-7k2f"}},
		{in("."), "decisions", markdown.Link{Href: "/decisions/"}},
		{in("decisions"), "notes.txt", markdown.Link{}},
		{in("decisions"), "ex ample:x", markdown.Link{}},
	} {
		if got := c.r.Link(c.destination); got != c.want {
			t.Errorf("%s in %s: %+v, want %+v", c.destination, c.r.dir, got, c.want)
		}
	}
}

func TestTheLinksOfABodyOfAFamilyLeadIntoItsMembers(t *testing.T) {
	s := siteOf(shop(t), 1)
	roadmap := resolver{site: s}
	payments, _ := s.member("payments-api")
	member := resolver{site: s, at: payments, dir: "decisions"}
	for _, c := range []struct {
		r           resolver
		destination string
		want        markdown.Link
	}{
		{roadmap, "payments-api/plan.md", markdown.Link{Href: "/payments-api/plan"}},
		{roadmap, "roadmap.md", markdown.Link{Href: "/"}},
		{roadmap, "/", markdown.Link{Href: "/"}},
		{roadmap, "refunds/plan.md", markdown.Link{}},
		{roadmap, "../plan.md", markdown.Link{}},
		{member, "../../checkout-ui/plan.md", markdown.Link{Href: "/checkout-ui/plan"}},
		{member, "/plan.md", markdown.Link{Href: "/payments-api/plan"}},
	} {
		if got := c.r.Link(c.destination); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.destination, got, c.want)
		}
	}
	if got := roadmap.Image("roadmap.md"); got != (markdown.Image{}) {
		t.Errorf("an image of the family itself is %+v", got)
	}
}

func TestALinkIntoABundleWithoutAValidReadLeadsToItsFindings(t *testing.T) {
	s := siteOf(neverValid(t), 1)
	if got := (resolver{site: s}).Link("payments-api/plan.md"); got.Href != "/payments-api/" {
		t.Errorf("link %+v", got)
	}
}

func TestADocumentThatTheBundleLacksIsNamedByItsID(t *testing.T) {
	b := siteOf(refunds(t), 1).bundles[0]
	if got := b.link("decisions/missing-zzz2"); got != code("decisions/missing-zzz2") {
		t.Errorf("link %+v", got)
	}
	if got := b.attentionLink(snapshot.Attention{Need: snapshot.DecisionOpen, Document: "decisions/missing-zzz2", Text: "Who?"}); got != text("Who?") {
		t.Errorf("attention %+v", got)
	}
	if got := anchor("finding", "f1.a b"); got != "finding-f1-a-b" {
		t.Errorf("anchor %q", got)
	}
}

func TestAChangeWhoseEveryPhaseIsNotStartedHasNoFurthestPhase(t *testing.T) {
	b := &bundle{Bundle: snapshot.Bundle{View: &snapshot.View{Phases: []snapshot.Phase{{Name: snapshot.Research, Status: snapshot.NotStarted}}}}}
	if got := furthest(b); len(got) != 1 || got[0] != text("not started") {
		t.Errorf("furthest %+v", got)
	}
}

func TestTheFactsOfDocumentsTheFixturesDoNotHold(t *testing.T) {
	s := siteOf(refunds(t), 1)
	b := s.bundles[0]
	notes := workflow.ImplementationNotes{DecisionNotes: []workflow.DecisionNote{{Decision: "decisions/refund-window-7k2f", Location: "src/refund.ts", Note: "The window."}}}
	if refs := references(document{typed: notes}); len(refs) != 1 || refs[0].label != "notes the use of" {
		t.Errorf("references %+v", refs)
	}
	if _, blocks := notesFacts(b, notes); len(blocks[1].Tables) != 1 {
		t.Errorf("decision notes %+v", blocks[1])
	}
	if _, blocks := closeOutFacts(b, workflow.CloseOut{}); blocks[3].Intro == nil {
		t.Errorf("seeds %+v", blocks[3])
	}
	if _, blocks := s.workFacts(b, workflow.WorkItem{Meta: workflow.Meta{ID: "work/gone-zzz2"}, Kind: workflow.Item}); len(blocks) != 1 {
		t.Errorf("a work item that is not current has a tree check: %+v", blocks)
	}
	if got := external("tracker", "not a link"); got != text("tracker") {
		t.Errorf("external %+v", got)
	}
	if got := b.criterion("work/gone-zzz2", "c1"); !reflect.DeepEqual(got, progress.Criterion{}) {
		t.Errorf("a criterion of a missing work item %+v", got)
	}
	if got := b.criterion("work/refund-api-k3ne", "c9"); !reflect.DeepEqual(got, progress.Criterion{}) {
		t.Errorf("a missing criterion %+v", got)
	}
	if b.latest(workflow.Verdict{Work: "work/gone-zzz2"}) {
		t.Error("a verdict of a missing work item is the latest")
	}
}

func TestEveryStateHasItsWord(t *testing.T) {
	for _, c := range []struct{ got, want value }{
		{readState(snapshot.OutOfDate), word("out of date", attention)},
		{decisionState(workflow.Paused), word("paused", neutral)},
		{proofClass(snapshot.Proven), word("proven", positive)},
		{proofClass(snapshot.Passed), word("passed", neutral)},
		{proofClass(snapshot.Accepted), word("accepted", positive)},
		{criterionStatus(workflow.CriterionOpen), word("open", attention)},
		{closeOutResult(workflow.Met), word("met", positive)},
		{closeOutResult(workflow.NotMet), word("not met", risk)},
		{freshness(progress.NotCheckable), word("not checkable", neutral)},
		{verification(provenance.Provenance{Written: provenance.Actor{Kind: provenance.Producer}, Confirmations: []provenance.Confirmation{{By: provenance.Actor{Kind: provenance.Person, Name: "dana"}}}}), word("verified before its last change", attention)},
	} {
		if c.got != c.want {
			t.Errorf("%+v, want %+v", c.got, c.want)
		}
	}
	for d, want := range map[time.Duration]string{30 * time.Second: "less than a minute ago", time.Minute: "1 minute ago", 3 * time.Hour: "3 hours ago", 50 * time.Hour: "2 days ago"} {
		if got := age(d); got != want {
			t.Errorf("age(%v) = %q, want %q", d, got, want)
		}
	}
}
