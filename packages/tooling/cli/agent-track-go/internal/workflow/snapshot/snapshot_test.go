package snapshot

import (
	"embed"
	"encoding/json"
	"flag"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/workflowtest"
)

var updateGolden = flag.Bool("update-snapshot-golden", false, "regenerate the Snapshot golden files")

// goldens holds the derived part of the Snapshot of each fixture, so a normal
// run reads no file; only -update-snapshot-golden writes to testdata.
//
//go:embed testdata
var goldens embed.FS

var (
	// at is the instant of the first read; every log entry of the fixtures is
	// older.
	at = time.Date(2026, time.November, 20, 12, 0, 0, 0, time.UTC)
	// logged is an instant before the latest log entry of order-refunds.
	logged = time.Date(2026, time.November, 15, 9, 0, 0, 0, time.UTC)
)

// readOf reads the files of a bundle in memory under the schemas of
// workflowtest, as the reader does on the host.
func readOf(t *testing.T, at string, files map[string]string) Read {
	t.Helper()
	stored := map[string]string{}
	for p, text := range workflowtest.Schemas() {
		stored[p] = text
	}
	for p, text := range files {
		stored[path.Join("bundle", p)] = text
	}
	disk := memfs.New(stored)
	registry, err := open.Registry(open.Directories{}, open.Directories{Files: disk, Paths: []string{workflowtest.SchemaDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	source, result, err := open.Bundle(disk, goyaml.New(), "bundle", registry)
	if err != nil {
		t.Fatal(err)
	}
	return Read{Path: at, Source: source, Result: result, Times: map[string]time.Time{}}
}

func fixture(t *testing.T, name string) map[string]string {
	t.Helper()
	files, err := workflowtest.Files(name)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// refunds is the read of order-refunds with a hash of the work of the email
// item that differs from its verdict's, so that item has a changed verdict
// beside the self-checked API item and the failing ledger item.
func refunds(t *testing.T) Read {
	t.Helper()
	read := readOf(t, "plans/order-refunds", fixture(t, "order-refunds"))
	read.Checks = map[workflow.ConceptID]treecheck.Result{"work/refund-email-c5rt": {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4"}, At: logged}}
	for p := range fixture(t, "order-refunds") {
		read.Times[p] = logged
	}
	return read
}

// golden is the part of a bundle that this package derives, for the golden
// files; the typed model and the traces are the library's.
type golden struct {
	Path, Name     string
	State          State
	OutOfDateSince time.Time `json:",omitzero"`
	RunInProgress  bool
	Findings       []string
	Phases         []Phase
	Counts         Counts
	Attention      []Attention
	Items          []goldenItem
	Packages       []goldenPackage
}

type goldenItem struct {
	Work   workflow.ConceptID
	Stage  progress.Stage
	Class  ProofClass
	Proof  progress.Proof
	Step   next.Step
	Reason next.Reason
	State  ItemState
}

type goldenPackage struct {
	ID     workflow.ConceptID
	Step   next.Step
	Reason next.Reason
	State  PackageState
}

func project(b Bundle) golden {
	g := golden{Path: b.Path, Name: b.Name, State: b.State(), OutOfDateSince: b.OutOfDateSince, RunInProgress: b.RunInProgress(), Findings: []string{}}
	for _, f := range b.Findings {
		g.Findings = append(g.Findings, f.String())
	}
	if b.View == nil {
		return g
	}
	g.Phases, g.Counts, g.Attention = b.View.Phases, b.View.Counts, b.View.Attention
	for _, item := range b.View.Items {
		g.Items = append(g.Items, goldenItem{item.Work, item.Stage, item.Class, item.Proof, item.Next.Step, item.Next.Reason, item.State})
	}
	for _, p := range b.View.Packages {
		g.Packages = append(g.Packages, goldenPackage{p.ID, p.Next.Step, p.Next.Reason, p.State})
	}
	return g
}

func checkGolden(t *testing.T, name string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	file := path.Join("testdata", name+".golden.json")
	if *updateGolden {
		if err := os.WriteFile(file, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := goldens.ReadFile(file)
	if err != nil {
		t.Fatalf("read golden %s (run with -update-snapshot-golden to generate): %v", file, err)
	}
	if string(data) != string(want) {
		t.Errorf("Snapshot of %s =\n%s\nwant\n%s", name, data, want)
	}
}

func TestSnapshotOfTheFixtureBundle(t *testing.T) {
	s := OfBundle(Snapshot{}, refunds(t), at)
	if s.Path != "plans/order-refunds" || !s.At.Equal(at) || s.Family != nil || len(s.Bundles) != 1 {
		t.Fatalf("snapshot = %+v", s)
	}
	checkGolden(t, "order-refunds", project(s.Bundles[0]))
}

// TestEachItemCarriesTheTreeCheckOfTheCaller keeps the state, the reason and
// the time of a check beside the proof that the check's hash derives.
func TestEachItemCarriesTheTreeCheckOfTheCaller(t *testing.T) {
	read := refunds(t)
	for _, item := range OfBundle(Snapshot{}, read, at).Bundles[0].View.Items {
		want := read.Checks[item.Work]
		if item.Check != want {
			t.Errorf("%s: check %+v, want %+v", item.Work, item.Check, want)
		}
		if item.Work == "work/refund-email-c5rt" && (item.Check.State != treecheck.Hashed || !item.Check.At.Equal(logged) || item.Proof.Freshness != progress.Differs) {
			t.Errorf("email: check %+v, proof %+v; want the hash compared", item.Check, item.Proof)
		}
	}
}

// TestEveryCountFollowsItsRule states, for the fixture bundle, the value each
// rule of Counts gives when it is applied by hand to the files.
func TestEveryCountFollowsItsRule(t *testing.T) {
	c := OfBundle(Snapshot{}, refunds(t), at).Bundles[0].View.Counts
	for _, rule := range []struct {
		name      string
		got, want int
	}{
		{"questions of the current research: refund-window and ledger-owner", c.Questions, 2},
		{"questions a current decision answers: refund-window", c.Answered, 1},
		{"current decisions: refund-window and ledger-owner", c.Decisions, 2},
		{"settled decisions: refund-window", c.Settled, 1},
		{"success criteria of the plan: s1 and s2", c.SuccessCriteria, 2},
		{"FIXME notes, page corrections and research corrections: two notes, p1 and p2", c.Revisions, 4},
		{"of them with a disposition: the decision note and p1", c.Revised, 2},
		{"critique findings: f1 and f2", c.Findings, 2},
		{"findings with a disposition: f1", c.Dispositioned, 1},
		{"current work items: api, email, ledger and report", c.WorkItems, 4},
		{"ready work items: api, email and ledger", c.Ready, 3},
		{"waiting work items: report", c.Waiting, 1},
		{"unvalidated: report", c.Classes[Unvalidated], 1},
		{"failing: ledger", c.Classes[Failing], 1},
		{"self-checked: api", c.Classes[SelfChecked], 1},
		{"changed: email", c.Classes[Changed], 1},
		{"proven", c.Classes[Proven], 0},
		{"items with delivery text", c.Prepared, 0},
		{"criteria of the close-out", c.CloseOutCriteria, 0},
		{"entries of the attention list: ledger-owner, ledger c2, f2, the ledger-owner question, p2 and the plan note", c.NeedsYou, 6},
	} {
		if rule.got != rule.want {
			t.Errorf("%s: %d, want %d", rule.name, rule.got, rule.want)
		}
	}
}

// TestTheAttentionListHoldsEveryOpenEntry checks each need of the fixture
// bundle, in the order of the needs.
func TestTheAttentionListHoldsEveryOpenEntry(t *testing.T) {
	want := []Attention{
		{Need: DecisionOpen, Document: "decisions/ledger-owner-m3ab", Text: "Owner of the refund ledger entries"},
		{Need: CriterionFailing, Document: "work/refund-ledger-q7wd", Item: "c2", Text: "A retried refund writes no second entry."},
		{Need: FindingOpen, Document: "critiques/refund-plan-phue", Item: "f2", Text: "A double refund is possible"},
		{Need: QuestionOpen, Document: "research/refund-sources-4hki", Item: "ledger-owner", Text: "Which team owns the refund entries of the ledger?"},
		{Need: PageCorrectionOpen, Document: "research/refund-sources-4hki", Item: "p2", Text: "The ledger page lists a refund table that no longer exists."},
		{Need: NoteOpen, Document: "plan", Line: 25, Text: "FIXME: name the team that owns the refund window"},
	}
	got := OfBundle(Snapshot{}, refunds(t), at).Bundles[0].View.Attention
	if !reflect.DeepEqual(got, want) {
		t.Errorf("attention =\n%+v\nwant\n%+v", got, want)
	}
}

// TestTheAttentionListLeavesOutAnAcceptedCriterion reads store-credit, whose
// c2 fails and a decision accepts it, and whose c3 is blocked and accepted only
// by a deprecated decision; without the accepting decision c2 needs the
// person again.
func TestTheAttentionListLeavesOutAnAcceptedCriterion(t *testing.T) {
	c2 := Attention{Need: CriterionFailing, Document: "work/credit-api-c5rt", Item: "c2", Text: "The credit API answers within 50 ms."}
	c3 := Attention{Need: CriterionFailing, Document: "work/credit-api-c5rt", Item: "c3", Text: "The credit shows in the shopper's wallet."}
	files := fixture(t, "store-credit")
	if got := OfBundle(Snapshot{}, readOf(t, "plans/store-credit", files), at).Bundles[0].View.Attention; !reflect.DeepEqual(got, []Attention{c3}) {
		t.Errorf("attention = %+v, want only c3", got)
	}
	kept := files["decisions/credit-latency-kept-k4wd.md"]
	files["decisions/credit-latency-kept-k4wd.md"] = strings.Replace(kept, "accepts:\n  - work: work/credit-api-c5rt\n    criterion: c2\n", "", 1)
	if got := OfBundle(Snapshot{}, readOf(t, "plans/store-credit", files), at).Bundles[0].View.Attention; !reflect.DeepEqual(got, []Attention{c2, c3}) {
		t.Errorf("attention without the acceptance = %+v, want c2 and c3", got)
	}
}

// familyOf reads the files of a family in memory under the schemas of
// workflowtest, as the reader does on the host.
func familyOf(t *testing.T, at string, files map[string]string) FamilyRead {
	t.Helper()
	stored := map[string]string{}
	for p, text := range workflowtest.Schemas() {
		stored[p] = text
	}
	for p, text := range files {
		stored[path.Join("family", p)] = text
	}
	disk := memfs.New(stored)
	registry, err := open.Registry(open.Directories{}, open.Directories{Files: disk, Paths: []string{workflowtest.SchemaDirectory}})
	if err != nil {
		t.Fatal(err)
	}
	family, isFamily, err := open.Family(disk, goyaml.New(), "family", registry)
	if err != nil || !isFamily {
		t.Fatalf("family %v, error %v", isFamily, err)
	}
	read := FamilyRead{Path: at, Roadmap: family.Roadmap, Findings: family.RoadmapFindings}
	for _, m := range family.Members {
		read.Members = append(read.Members, Read{Path: path.Join(at, m.Name), Name: m.Name, Source: m.Source, Result: m.Result})
	}
	return read
}

func TestSnapshotOfTheFixtureFamily(t *testing.T) {
	s := OfFamily(Snapshot{}, familyOf(t, "plans/shop", fixture(t, "shop")), at)
	if s.Path != "plans/shop" || s.Family == nil || s.Family.State() != Valid || len(s.Family.Findings) != 0 || len(s.Bundles) != 2 {
		t.Fatalf("snapshot = %+v", s)
	}
	if s.Bundles[0].Name != "payments-api" || s.Bundles[1].Name != "checkout-ui" {
		t.Errorf("bundles %q, %q; want the order of the roadmap, not the name order", s.Bundles[0].Name, s.Bundles[1].Name)
	}
	var out []golden
	for _, b := range s.Bundles {
		out = append(out, project(b))
	}
	checkGolden(t, "shop", out)
}

func TestTheSameReadAtALaterInstantShowsTheSame(t *testing.T) {
	later := at.Add(time.Hour)
	first := OfBundle(Snapshot{}, refunds(t), at)
	if again := OfBundle(first, refunds(t), later); !Same(first, again) {
		t.Error("the same files read again do not show the same")
	}
	shop := OfFamily(Snapshot{}, familyOf(t, "plans/shop", fixture(t, "shop")), at)
	if again := OfFamily(shop, familyOf(t, "plans/shop", fixture(t, "shop")), later); !Same(shop, again) {
		t.Error("the same family read again does not show the same")
	}
	files := fixture(t, "order-refunds")
	files["plan.md"] = strings.Replace(files["plan.md"], "title: ", "title: Edited ", 1)
	if edited := OfBundle(first, readOf(t, "plans/order-refunds", files), later); Same(first, edited) {
		t.Error("an edited plan shows the same")
	}
	if Same(first, shop) {
		t.Error("two bundles show the same")
	}
}
