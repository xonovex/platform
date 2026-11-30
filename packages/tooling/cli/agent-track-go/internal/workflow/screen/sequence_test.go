package screen

import (
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// earlier is the order-refunds bundle with a verdict that is not the latest
// of its item, so the validation page lists it with the earlier verdicts.
func earlier(t *testing.T) snapshot.Snapshot {
	t.Helper()
	s := refunds(t)
	for i, item := range s.Bundles[0].View.Items {
		if item.Work == "work/refund-api-k3ne" {
			s.Bundles[0].View.Items[i].Progress.Verdict = nil
		}
	}
	return s
}

func TestEveryRecordOfAListPageHasItsPlaceInTheOrderOfThatPage(t *testing.T) {
	for name, s := range map[string]snapshot.Snapshot{"order-refunds": refunds(t), "earlier verdict": earlier(t), "store-credit": credit(t), "return-labels": labels(t), "loyalty-points": loyalty(t)} {
		site := siteOf(s)
		b := site.bundles[0]
		lists := 0
		// The last section is the findings of the read, which lists no
		// document.
		for _, sec := range sections[:len(sections)-1] {
			all := records(site.sectionPage(b, sec).body)
			if len(all) > 0 {
				lists++
			}
			for i, record := range all {
				got := build(t, s, record.URL).Frame.Sequence
				want := Sequence{List: sec.label, Position: i + 1, Total: len(all)}
				if i > 0 {
					want.Previous = all[i-1]
				}
				if i+1 < len(all) {
					want.Next = all[i+1]
				}
				if got == nil || *got != want {
					t.Errorf("%s: %s has the place %+v, want %+v", name, record.URL, got, want)
				}
			}
		}
		if lists < 3 {
			t.Errorf("%s: only %d list pages have records", name, lists)
		}
	}
}

func TestTheOrderOfTheRecordsIsTheOrderOfTheListPageWithWhatItFolds(t *testing.T) {
	urls := func(s snapshot.Snapshot, path string) []string {
		var out []string
		for _, v := range records(build(t, s, path).Body) {
			out = append(out, v.URL)
		}
		return out
	}
	for path, want := range map[string][]string{
		// The deprecated item stands last, behind its disclosure.
		"/work/": {"/work/refund-api-k3ne", "/work/refund-email-c5rt", "/work/refund-ledger-q7wd", "/work/refund-report-x4dn", "/work/refund-bundle-p4kg"},
		// The open decision, the settled decisions, then the deprecated one.
		"/decisions/": {"/decisions/ledger-owner-m3ab", "/decisions/refund-window-7k2f", "/decisions/hostile-hst2", "/decisions/old-window-awz4"},
		// The commits of an item in their order, its pull request, then its
		// comments.
		"/deliveries/": {"/deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm", "/deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt", "/deliveries/refund-api-k3ne/pull-request", "/deliveries/refund-api-k3ne/comments/nte5", "/deliveries/refund-api-k3ne/comments/wnd4"},
		"/critiques/":  {"/critiques/refund-plan-phue"},
		"/diagrams/":   {"/notes/idea"},
	} {
		if got := urls(refunds(t), path); !equal(got, want) {
			t.Errorf("%s lists %v, want %v", path, got, want)
		}
	}
	// The newest run of the newest day comes first.
	if got := urls(refunds(t), "/log/"); len(got) != 9 || got[0] != "/log/2026-11-15-validating-work-item-66cz" || got[8] != "/log/2026-11-08-recording-handoff-a2b3" {
		t.Errorf("the log lists %v", got)
	}
	// An earlier verdict stands after the verdict of each item.
	if got := urls(earlier(t), "/verdicts/"); !equal(got, []string{"/verdicts/refund-email-c5rt", "/verdicts/refund-ledger-q7wd", "/verdicts/refund-api-k3ne"}) {
		t.Errorf("the validation page lists %v", got)
	}
	if got := records(build(t, refunds(t), "/").Body); got != nil {
		t.Errorf("the overview has the records %v", got)
	}
}

func TestADocumentThatNoListShowsAsARecordHasNoPlace(t *testing.T) {
	for _, path := range []string{"/plan", "/close-out", "/implementation/refund-api-k3ne/notes"} {
		if got := build(t, refunds(t), path).Frame.Sequence; got != nil {
			t.Errorf("%s has the place %+v", path, got)
		}
	}
	// A current package is the head of its rows, not a row.
	if got := build(t, loyalty(t), "/work/points-rollout-h4nb").Frame.Sequence; got != nil {
		t.Errorf("the package file has the place %+v", got)
	}
	if got := build(t, refunds(t), "/work/").Frame.Sequence; got != nil {
		t.Errorf("the list page has the place %+v", got)
	}
	if got := (List{Columns: []Column{{"Note", Note}}}).titles(); got != nil {
		t.Errorf("a list without a column of titles names %v", got)
	}
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
