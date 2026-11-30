package snapshot

import (
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// broken replaces the plan of a bundle with a file without frontmatter, which
// fails the read.
func broken(files map[string]string) map[string]string {
	out := map[string]string{}
	for p, text := range files {
		out[p] = text
	}
	out["plan.md"] = "no frontmatter\n"
	return out
}

func TestAnInvalidReadKeepsTheLastValidView(t *testing.T) {
	first := OfBundle(Snapshot{}, refunds(t), at)
	kept := first.Bundles[0].View

	failing := readOf(t, "plans/order-refunds", broken(fixture(t, "order-refunds")))
	second := OfBundle(first, failing, at.Add(time.Minute))
	b := second.Bundles[0]
	if b.State() != OutOfDate || b.View != kept || !b.OutOfDateSince.Equal(at.Add(time.Minute)) || len(b.Findings) == 0 || findings.Worst(b.Findings) != findings.Fail {
		t.Fatalf("after a failing read: %+v", b)
	}
	if !second.At.Equal(at.Add(time.Minute)) || !b.View.At.Equal(at) {
		t.Errorf("snapshot at %v, view at %v; want the read and the instant of the valid read", second.At, b.View.At)
	}

	third := OfBundle(second, failing, at.Add(2*time.Minute))
	if b := third.Bundles[0]; b.View != kept || !b.OutOfDateSince.Equal(at.Add(time.Minute)) {
		t.Errorf("after a second failing read: out of date since %v, want the first failing read", b.OutOfDateSince)
	}

	fourth := OfBundle(third, refunds(t), at.Add(3*time.Minute))
	if b := fourth.Bundles[0]; b.State() != Valid || b.View == kept || !b.OutOfDateSince.IsZero() || !b.View.At.Equal(at.Add(3*time.Minute)) {
		t.Errorf("after a valid read again: %+v", b)
	}
	if first.Bundles[0].State() != Valid || second.Bundles[0].State() != OutOfDate {
		t.Error("a later read changed an earlier Snapshot")
	}
}

func TestABundleThatWasNeverValidHoldsOnlyItsFindings(t *testing.T) {
	failing := readOf(t, "plans/order-refunds", broken(fixture(t, "order-refunds")))
	failing.Times = map[string]time.Time{"plan.md": at}
	other := OfBundle(Snapshot{}, refunds(t), at)
	other.Bundles[0].Path = "plans/other"
	for _, previous := range []Snapshot{{}, other} {
		b := OfBundle(previous, failing, at).Bundles[0]
		if b.State() != Invalid || b.View != nil || b.RunInProgress() || !b.OutOfDateSince.IsZero() || len(b.Findings) == 0 {
			t.Errorf("never valid: %+v", b)
		}
	}
}

func TestEachMemberOfAFamilyKeepsItsOwnView(t *testing.T) {
	files := fixture(t, "shop")
	first := OfFamily(Snapshot{}, familyOf(t, "plans/shop", files), at)

	files["checkout-ui/plan.md"] = "no frontmatter\n"
	files["roadmap.md"] = "no frontmatter\n"
	read := familyOf(t, "plans/shop", files)
	if read.Roadmap != nil || len(read.Findings) == 0 {
		t.Fatalf("roadmap %+v, findings %v; want a failing roadmap", read.Roadmap, read.Findings)
	}
	second := OfFamily(first, read, at.Add(time.Minute))
	if f := second.Family; f.State() != OutOfDate || f.Roadmap != first.Family.Roadmap || !f.OutOfDateSince.Equal(at.Add(time.Minute)) || len(f.Findings) == 0 {
		t.Errorf("family after a failing roadmap: %+v", f)
	}
	payments, checkout := second.Bundles[0], second.Bundles[1]
	if payments.Name != "payments-api" || payments.State() != Valid || payments.View == first.Bundles[0].View {
		t.Errorf("payments-api = %+v, want its own valid read", payments)
	}
	if checkout.Name != "checkout-ui" || checkout.State() != OutOfDate || checkout.View != first.Bundles[1].View || len(checkout.Findings) == 0 {
		t.Errorf("checkout-ui = %+v, want its last valid view", checkout)
	}

	third := OfFamily(second, read, at.Add(2*time.Minute))
	if !third.Family.OutOfDateSince.Equal(at.Add(time.Minute)) {
		t.Errorf("roadmap out of date since %v, want the first failing read", third.Family.OutOfDateSince)
	}
}

func TestAFamilyWithoutAValidRoadmapListsItsBundlesInNameOrder(t *testing.T) {
	files := fixture(t, "shop")
	files["roadmap.md"] = "no frontmatter\n"
	s := OfFamily(Snapshot{}, familyOf(t, "plans/shop", files), at)
	if s.Family.State() != Invalid || s.Family.Roadmap != nil || s.Bundles[0].Name != "checkout-ui" || s.Bundles[1].Name != "payments-api" {
		t.Errorf("family %+v, bundles %q, %q", s.Family, s.Bundles[0].Name, s.Bundles[1].Name)
	}
}

func TestABundleTheRoadmapDoesNotListFollowsTheListedOnes(t *testing.T) {
	read := familyOf(t, "plans/shop", fixture(t, "shop"))
	read.Roadmap = &workflow.Roadmap{Changes: []workflow.RoadmapChange{{Bundle: "payments-api"}, {Bundle: "gone"}}}
	s := OfFamily(Snapshot{}, read, at)
	if len(s.Bundles) != 2 || s.Bundles[0].Name != "payments-api" || s.Bundles[1].Name != "checkout-ui" {
		t.Errorf("bundles = %+v", s.Bundles)
	}
}

// latestLog is the instant of the latest log entry of order-refunds.
var latestLog = time.Date(2026, time.November, 15, 10, 0, 0, 0, time.UTC)

// withTimes returns the read of order-refunds with the file times of
// refunds, and the given files set over them.
func withTimes(t *testing.T, changes map[string]time.Time) Read {
	t.Helper()
	read := refunds(t)
	for file, at := range changes {
		read.Times[file] = at
	}
	return read
}

// withLogEntry returns the files with one more log entry generated at the
// given instant.
func withLogEntry(t *testing.T, files map[string]string, generated time.Time) map[string]string {
	t.Helper()
	out := maps.Clone(files)
	out["log/"+generated.Format("2006-01-02")+"-recording-handoff-b2c3.md"] = fmt.Sprintf("---\ntype: Workflow Log Entry\nschema: workflow/log-entry/1\ntitle: Later run\ndescription: Later run.\ngenerated: {by: recording-handoff/7.0.0, at: %s}\nskill: recording-handoff\naction: Initialization\n---\n\nLater run.\n", generated.Format(time.RFC3339))
	return out
}

// reads folds the reads in order into one Snapshot, one minute apart from
// the instant at, and returns the bundle after each fold.
func reads(rs ...Read) []Bundle {
	var out []Bundle
	var s Snapshot
	for i, r := range rs {
		s = OfBundle(s, r, at.Add(time.Duration(i)*time.Minute))
		out = append(out, s.Bundles[0])
	}
	return out
}

func TestTheFirstReadOfABundleMarksNoRunWhateverItsFileTimes(t *testing.T) {
	newer := withTimes(t, map[string]time.Time{"plan.md": latestLog.Add(time.Hour)})
	unlogged := readOf(t, "b", map[string]string{"notes.md": "---\ntype: Note\n---\n"})
	unlogged.Times = map[string]time.Time{"notes.md": logged}
	for name, read := range map[string]Read{"files newer than the latest log entry": newer, "no log entry": unlogged} {
		if b := OfBundle(Snapshot{}, read, at).Bundles[0]; b.RunInProgress() || !b.RunChange.IsZero() {
			t.Errorf("%s: run since %v, want no run on the first read", name, b.RunChange)
		}
	}
}

func TestARunIsInProgressWhenAFileChangesAfterTheLatestLogEntry(t *testing.T) {
	written := latestLog.Add(time.Second)
	tests := []struct {
		name    string
		changes map[string]time.Time
		want    bool
	}{
		{"nothing changes", nil, false},
		{"a document is written after the log entry", map[string]time.Time{"decisions/refund-window-7k2f.md": written}, true},
		{"a diagram is new after the log entry", map[string]time.Time{"diagrams/flow.svg": written}, true},
		{"a document changes within the second of the log entry", map[string]time.Time{"plan.md": latestLog.Add(900 * time.Millisecond)}, false},
		{"a document changes to a time before the log entry", map[string]time.Time{"plan.md": logged.Add(time.Minute)}, false},
		{"the log and the generated files change", map[string]time.Time{"log/2026-11-15-x-aaaa.md": written, "index.md": written, "work/index.md": written, "log.md": written}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := reads(refunds(t), withTimes(t, tt.changes))[1]
			if got.RunInProgress() != tt.want {
				t.Errorf("run in progress = %v, want %v", got.RunInProgress(), tt.want)
			}
			if tt.want && !got.RunChange.Equal(written) {
				t.Errorf("run since %v, want the time of the change %v", got.RunChange, written)
			}
		})
	}
}

func TestTheRunStartsAtTheLatestChangeOfTheRead(t *testing.T) {
	second := withTimes(t, map[string]time.Time{"plan.md": latestLog.Add(time.Minute), "decisions/refund-window-7k2f.md": latestLog.Add(time.Hour + 500*time.Millisecond)})
	if got := reads(refunds(t), second)[1].RunChange; !got.Equal(latestLog.Add(time.Hour)) {
		t.Errorf("run since %v, want the latest change in whole seconds", got)
	}
}

func TestARemovedFileMarksARunFromTheInstantOfTheEarlierRead(t *testing.T) {
	second := refunds(t)
	delete(second.Times, "plan.md")
	if got := reads(refunds(t), second)[1].RunChange; !got.Equal(at) {
		t.Errorf("run since %v, want the instant of the earlier read %v", got, at)
	}
	onlyLog := refunds(t)
	onlyLog.Times["log/2026-11-15-x-aaaa.md"] = logged
	third := refunds(t)
	if b := reads(onlyLog, third)[1]; b.RunInProgress() {
		t.Errorf("a removed log entry marked a run since %v", b.RunChange)
	}
}

func TestARunStaysInProgressUntilANewerLogEntryAppears(t *testing.T) {
	written := latestLog.Add(time.Hour)
	changed := withTimes(t, map[string]time.Time{"plan.md": written})
	bundles := reads(refunds(t), changed, changed, changed)
	if !bundles[1].RunInProgress() || !bundles[2].RunInProgress() || !bundles[2].RunChange.Equal(written) {
		t.Errorf("run since %v then %v, want the run kept with the same change", bundles[1].RunChange, bundles[2].RunChange)
	}

	logAfter := readOf(t, "plans/order-refunds", withLogEntry(t, fixture(t, "order-refunds"), written.Add(time.Minute)))
	logAfter.Times = maps.Clone(changed.Times)
	logAfter.Times["log/later.md"] = written.Add(time.Minute)
	bundles = reads(refunds(t), changed, logAfter)
	if !bundles[1].RunInProgress() || bundles[2].RunInProgress() {
		t.Errorf("run since %v then %v, want the run cleared by a newer log entry", bundles[1].RunChange, bundles[2].RunChange)
	}
}

func TestARunStaysInProgressWhileAChangeIsNewerThanTheLatestLogEntry(t *testing.T) {
	first, second := latestLog.Add(time.Hour), latestLog.Add(3*time.Hour)
	early := withTimes(t, map[string]time.Time{"plan.md": first})
	late := withTimes(t, map[string]time.Time{"plan.md": first, "decisions/refund-window-7k2f.md": second})
	between := readOf(t, "plans/order-refunds", withLogEntry(t, fixture(t, "order-refunds"), latestLog.Add(2*time.Hour)))
	between.Times = maps.Clone(late.Times)
	between.Times["log/between.md"] = latestLog.Add(2 * time.Hour)
	bundles := reads(refunds(t), early, late, between)
	if !bundles[2].RunChange.Equal(second) || !bundles[3].RunInProgress() {
		t.Errorf("run change %v then %v, want the newest change kept past an older log entry", bundles[2].RunChange, bundles[3].RunChange)
	}
}

func TestALogEntryOfTheSameSecondAsTheChangeEndsTheRun(t *testing.T) {
	written := latestLog.Add(time.Hour)
	changed := withTimes(t, map[string]time.Time{"plan.md": written.Add(400 * time.Millisecond)})
	same := readOf(t, "plans/order-refunds", withLogEntry(t, fixture(t, "order-refunds"), written))
	same.Times = maps.Clone(changed.Times)
	same.Times["log/same.md"] = written
	bundles := reads(refunds(t), changed, same)
	if !bundles[1].RunInProgress() || bundles[2].RunInProgress() {
		t.Errorf("run change %v then %v, want the run ended by a log entry of the same second", bundles[1].RunChange, bundles[2].RunChange)
	}
}

func TestARunInAFailingReadUsesTheKeptViewAndTheTimesOfTheRead(t *testing.T) {
	failing := readOf(t, "plans/order-refunds", broken(fixture(t, "order-refunds")))
	failing.Times = maps.Clone(refunds(t).Times)
	failing.Times["decisions/refund-window-7k2f.md"] = latestLog.Add(time.Hour)
	b := reads(refunds(t), failing, failing)
	if b[1].State() != OutOfDate || !b[1].RunInProgress() || !b[2].RunInProgress() {
		t.Errorf("state %s, run since %v then %v; want a run on the kept view", b[1].State(), b[1].RunChange, b[2].RunChange)
	}
	never := readOf(t, "b", broken(fixture(t, "order-refunds")))
	never.Times = map[string]time.Time{"a.md": at}
	later := never
	later.Times = map[string]time.Time{"a.md": at.Add(time.Hour)}
	if b := reads(never, later)[1]; b.View != nil || b.RunInProgress() {
		t.Errorf("a bundle without a view marked a run since %v", b.RunChange)
	}
}

func TestOnlyTheMemberOfAFamilyThatChangedShowsTheRun(t *testing.T) {
	stamp := func(read FamilyRead, changes map[string]map[string]time.Time) FamilyRead {
		members := make([]Read, len(read.Members))
		for i, m := range read.Members {
			m.Times = map[string]time.Time{"plan.md": logged}
			for file, at := range changes[m.Name] {
				m.Times[file] = at
			}
			members[i] = m
		}
		read.Members = members
		return read
	}
	base := familyOf(t, "plans/shop", fixture(t, "shop"))
	first := OfFamily(Snapshot{}, stamp(base, nil), at)
	second := OfFamily(first, stamp(base, map[string]map[string]time.Time{"payments-api": {"plan.md": at.Add(time.Hour)}}), at.Add(time.Minute))
	got := map[string]bool{}
	for _, b := range second.Bundles {
		got[b.Name] = b.RunInProgress()
	}
	if !got["payments-api"] || got["checkout-ui"] || len(got) != 2 {
		t.Errorf("run in progress by member = %v, want only payments-api", got)
	}
	unlogged := OfFamily(second, stamp(base, map[string]map[string]time.Time{"payments-api": {"plan.md": at.Add(time.Hour)}, "checkout-ui": {"notes.md": at}}), at.Add(2*time.Minute))
	for _, b := range unlogged.Bundles {
		if !b.RunInProgress() {
			t.Errorf("bundle %s: no run, want the kept run of payments-api and the new file of checkout-ui", b.Name)
		}
	}
}

func TestEveryProofFallsInOneClass(t *testing.T) {
	independent := func(outcome, effective progress.Outcome, freshness progress.Freshness) progress.Proof {
		return progress.Proof{Source: workflow.Independent, Outcome: outcome, Effective: effective, Freshness: freshness}
	}
	tests := []struct {
		proof progress.Proof
		want  ProofClass
	}{
		{progress.Proof{Outcome: progress.Unvalidated, Effective: progress.Unvalidated}, Unvalidated},
		{independent(progress.Failed, progress.Failed, progress.Matches), Failing},
		{independent(progress.Incomplete, progress.Incomplete, progress.Matches), Incomplete},
		{independent(progress.Failed, progress.Incomplete, progress.Matches), Incomplete},
		{progress.Proof{Source: workflow.SelfCheck, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Matches}, SelfChecked},
		{progress.Proof{Source: workflow.SelfCheck, Outcome: progress.Failed, Effective: progress.Passed, Freshness: progress.Matches}, SelfChecked},
		{independent(progress.Passed, progress.Passed, progress.Differs), Changed},
		{independent(progress.Failed, progress.Passed, progress.Differs), Changed},
		{independent(progress.Passed, progress.Passed, progress.NotChecked), Passed},
		{independent(progress.Passed, progress.Passed, progress.NotCheckable), Passed},
		{independent(progress.Passed, progress.Passed, progress.Matches), Proven},
		{independent(progress.Failed, progress.Passed, progress.Matches), Accepted},
		{independent(progress.Failed, progress.Passed, progress.NotChecked), Accepted},
		{independent(progress.Failed, progress.Passed, progress.NotCheckable), Accepted},
	}
	for _, tt := range tests {
		if got := classOf(tt.proof); got != tt.want {
			t.Errorf("class of %+v = %s, want %s", tt.proof, got, tt.want)
		}
	}
}

const generated = "generated: {by: s/1.0.0, at: 2026-11-10T10:00:00Z}\n"

func document(kind, schema, title, rest string) string {
	return "---\ntype: Workflow " + kind + "\nschema: workflow/" + schema + "/1\ntitle: " + title + "\ndescription: d\n" + generated + rest + "---\n"
}

// delivered is a bundle whose one current item is proven and delivered and
// whose package is closed out, beside a deprecated item and a superseded
// decision that count nowhere.
var delivered = map[string]string{
	"plan.md":                                              document("Plan", "plan", "Feed", "success_criteria:\n  - {id: s1, text: t}\n"),
	"decisions/feed-7k2f.md":                               document("Decision", "decision", "Feed", "state: settled\nanswers: []\nsupersedes: [decisions/old-m3ab]\n"),
	"decisions/old-m3ab.md":                                document("Decision", "decision", "Old", "status: deprecated\nstate: open\nanswers: []\nsuperseded_by: decisions/feed-7k2f\n"),
	"work/rollout-k3ne.md":                                 document("Work Item", "work-item", "Rollout", "kind: work-package\nreadiness: ready\n"),
	"work/publish-m2qd.md":                                 document("Work Item", "work-item", "Publish", "kind: work-item\nparent: work/rollout-k3ne\nreadiness: ready\nrepository: r\ncriteria:\n  - {id: c1, text: t, verification: v}\n"),
	"work/retired-q7wd.md":                                 document("Work Item", "work-item", "Retired", "status: deprecated\nkind: work-item\nparent: work/rollout-k3ne\nreadiness: ready\n"),
	"implementation/publish-m2qd/notes.md":                 document("Implementation Notes", "implementation-notes", "Notes", "work: work/publish-m2qd\n"),
	"verdicts/publish-m2qd.md":                             document("Verdict", "verdict", "Verdict", "work: work/publish-m2qd\nworktree_hash_method: git\nworktree_hash: a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1\nchange_hash_method: none\nsource: independent\nresults:\n  - {criterion: c1, result: pass, evidence: e}\n"),
	"deliveries/publish-m2qd/commit-messages/ship-m2qd.md": document("Commit Message", "commit-message", "Commit", "work: work/publish-m2qd\nbranch: b\n"),
	"close-out.md":                                         document("Close-out Record", "close-out", "Close-out", "plan: plan\npackage: work/rollout-k3ne\nresult: met\nsource: independent\ncriteria:\n  - {criterion: Live, success_criterion: s1, status: met, evidence: e}\n  - {criterion: Fast, success_criterion: s1, status: gated, evidence: e}\n"),
	"log/2026-11-10-s-a2b3.md":                             document("Log Entry", "log-entry", "Log", "skill: s\naction: Creation\n"),
}

func TestPhasesOfADeliveredBundle(t *testing.T) {
	read := readOf(t, "plans/feed", delivered)
	read.Checks = map[workflow.ConceptID]treecheck.Result{"work/publish-m2qd": {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"}}}
	b := OfBundle(Snapshot{}, read, at).Bundles[0]
	if b.View == nil {
		t.Fatalf("findings %v", b.Findings)
	}
	v := b.View
	want := []Phase{
		{Research, NotStarted, 0, 0},
		{Decisions, Done, 1, 1},
		{Plan, Done, 0, 0},
		{Critique, NotStarted, 0, 0},
		{Work, Done, 1, 1},
		{Validation, Done, 1, 1},
		{Delivery, Done, 1, 1},
		{CloseOut, Done, 1, 2},
	}
	if !reflect.DeepEqual(v.Phases, want) {
		t.Errorf("phases =\n%+v\nwant\n%+v", v.Phases, want)
	}
	if v.Counts.Classes[Proven] != 1 || v.Counts.WorkItems != 1 || len(v.Attention) != 0 || len(v.Items) != 1 || v.Items[0].Class != Proven {
		t.Errorf("counts %+v, attention %+v, items %+v", v.Counts, v.Attention, v.Items)
	}
	if len(v.Packages) != 1 || v.Packages[0].ID != "work/rollout-k3ne" || v.Packages[0].Next.Reason != "closed-out" {
		t.Errorf("packages = %+v", v.Packages)
	}
	if len(v.Activity) != 1 || len(v.Provenance) == 0 || len(v.Trace.Criteria) != 1 || len(v.Trace.Links) == 0 {
		t.Errorf("activity %d, provenance %d, criteria %d, links %d", len(v.Activity), len(v.Provenance), len(v.Trace.Criteria), len(v.Trace.Links))
	}
}

func TestEachNeedWaitsInThePhaseWhoseStatusItTurns(t *testing.T) {
	for need, want := range map[Need]PhaseName{
		DecisionOpen:           Decisions,
		CriterionFailing:       Validation,
		FindingOpen:            Critique,
		QuestionOpen:           Research,
		PageCorrectionOpen:     Plan,
		ResearchCorrectionOpen: Plan,
		NoteOpen:               Plan,
	} {
		if got := need.Phase(); got != want {
			t.Errorf("the need %q waits in the phase %q, want %q", need, got, want)
		}
	}
	if got := Need("other").Phase(); got != "" {
		t.Errorf("an unknown need waits in the phase %q", got)
	}
}

func TestPhasesOfABundleThatHasJustStarted(t *testing.T) {
	files := map[string]string{
		"plan.md":                  document("Plan", "plan", "Feed", ""),
		"research/old-4hki.md":     document("Research", "research", "Old facts", "subject: s\nquestions: []\npage_corrections: []\n"),
		"research/newer-m3ab.md":   document("Research", "research", "Newer facts", "subject: s\nquestions: []\npage_corrections: []\ncorrects: [research/old-4hki]\n"),
		"work/draft-k3ne.md":       document("Work Item", "work-item", "Draft", "kind: work-item\nreadiness: ready\ncriteria:\n  - {id: c1, text: t, verification: v}\n"),
		"verdicts/draft-k3ne.md":   document("Verdict", "verdict", "Verdict", "work: work/draft-k3ne\nworktree_hash_method: none\nchange_hash_method: none\nsource: independent\nresults:\n  - {criterion: c1, result: blocked, evidence: e}\n"),
		"log/2026-11-10-s-a2b3.md": document("Log Entry", "log-entry", "Log", "skill: s\naction: Creation\n"),
	}
	v := OfBundle(Snapshot{}, readOf(t, "plans/feed", files), at).Bundles[0].View
	if v == nil {
		t.Fatal("the bundle is not valid")
	}
	want := []Attention{
		{Need: CriterionFailing, Document: "work/draft-k3ne", Item: "c1", Text: "t"},
		{Need: ResearchCorrectionOpen, Document: "research/newer-m3ab", Text: "Newer facts"},
	}
	if !reflect.DeepEqual(v.Attention, want) {
		t.Errorf("attention =\n%+v\nwant\n%+v", v.Attention, want)
	}
	phases := map[PhaseName]PhaseStatus{}
	for _, p := range v.Phases {
		phases[p.Name] = p.Status
	}
	if phases[Research] != Done || phases[Plan] != NeedsYou || phases[Validation] != NeedsYou || phases[Decisions] != NotStarted {
		t.Errorf("phases = %+v", v.Phases)
	}

	delete(files, "research/newer-m3ab.md")
	files["verdicts/draft-k3ne.md"] = document("Verdict", "verdict", "Verdict", "work: work/draft-k3ne\nworktree_hash_method: none\nchange_hash_method: none\nsource: self-check\nresults:\n  - {criterion: c1, result: pass, evidence: e}\n")
	v = OfBundle(Snapshot{}, readOf(t, "plans/feed", files), at).Bundles[0].View
	for _, p := range v.Phases {
		phases[p.Name] = p.Status
	}
	if phases[Plan] != InProgress || phases[Validation] != InProgress || len(v.Attention) != 0 {
		t.Errorf("phases %+v, attention %+v; want a plan without success criteria and a self-checked item in progress", v.Phases, v.Attention)
	}
}
