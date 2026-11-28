//go:build integration

package parity_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/wiring"
)

// base is a valid eval bundle with a work package, ready and waiting work
// items, depends_on and decisions.
const base = "defining-work-items/evals/files/writes-an-approved-cut-under-an-existing-package/plans/invoice-feed"

const (
	portal  = "work/portal-invoice-feed-c5rt.md"
	publish = "work/publish-invoice-events-m2qd.md"
	retire  = "work/retire-nightly-export-q7wd.md"
	method  = "decisions/delivery-method-b3ne.md"
)

// The files that a case adds to the base bundle: each is valid with the base,
// so a case that edits one of them breaks one rule.
const (
	researchPath    = "research/feed-facts-k4wd.md"
	correctionPath  = "research/feed-facts-corrected-m2qd.md"
	misplacedPath   = "research/feed-note-q7wd.md"
	critiquePath    = "critiques/feed-review-k4wd.md"
	revisionPath    = "log/2026-10-23-revising-plan-k4wd.md"
	closeOutPath    = "close-out.md"
	notesPath       = "implementation/portal-invoice-feed-c5rt/notes.md"
	verdictPath     = "verdicts/portal-invoice-feed-c5rt.md"
	commentPath     = "deliveries/portal-invoice-feed-c5rt/comments/k4wd.md"
	commitsDir      = "deliveries/portal-invoice-feed-c5rt/commit-messages/"
	renamePath      = commitsDir + "rename-the-list-k4wd.md"
	movePath        = commitsDir + "move-the-feed-m2qd.md"
	shipPath        = commitsDir + "list-the-invoices-q7wd.md"
	planLogPath     = "log/2026-10-22-writing-plan-a2b3.md"
	generatedHeader = "generated: {by: test/0.1.0, at: 2026-10-23T09:00:00+02:00}\n"
)

var extras = map[string]string{
	renamePath: commitMessage("rename the list", "paths:\n  - src/list.ts\n  - src/invoices.ts\n"),
	movePath:   commitMessage("move the feed", "follows: deliveries/portal-invoice-feed-c5rt/commit-messages/rename-the-list-k4wd\npaths:\n  - src/feed.ts\n"),
	shipPath:   commitMessage("list the invoices", "follows: deliveries/portal-invoice-feed-c5rt/commit-messages/move-the-feed-m2qd\n"),
	researchPath: "---\ntype: Workflow Research\nschema: workflow/research/1\ntitle: Feed facts\ndescription: What the feed accepts today.\n" + generatedHeader +
		"subject: What the invoice feed accepts\nquestions:\n  - id: feed-format\n    text: Which format does the feed accept?\npage_corrections:\n  - id: p1\n    page: docs/feed.md\n    text: The page names the old format.\n---\n\n# Bottom line\n\nThe feed accepts JSON.\n",
	correctionPath: "---\ntype: Workflow Research\nschema: workflow/research/1\ntitle: Feed facts corrected\ndescription: The feed accepts JSON lines.\n" + generatedHeader +
		"subject: What the invoice feed accepts\nquestions: []\ncorrects:\n  - research/feed-facts-k4wd\npage_corrections: []\n---\n\n# Bottom line\n\nThe feed accepts JSON lines.\n",
	misplacedPath: "---\ntype: Workflow Decision\nschema: workflow/decision/1\ntitle: Feed note\ndescription: A decision in the research directory.\n" + generatedHeader +
		"state: settled\nanswers: []\n---\n\n# Decision\n\nWhen an invoice is issued, the system shall publish it.\n",
	critiquePath: "---\ntype: Workflow Critique\nschema: workflow/critique/1\ntitle: Feed review\ndescription: A review of the invoice feed plan.\n" + generatedHeader +
		"plan: plan\nlenses:\n  - red-team\nblind: false\nfindings:\n  - id: f1\n    title: Events may repeat\n    severity: high\n    confidence: likely\n    pass: first\n    review: confirmed\n    section: \"# Scope\"\n    failure_mode: A consumer that sees an event twice lists the invoice twice.\n    evidence: The plan names no deduplication.\n    direction: Name how the portal deduplicates events.\n" +
		"  - id: f2\n    title: Events may arrive late\n    severity: low\n    confidence: possible\n    pass: second\n    section: \"# Scope\"\n    failure_mode: A late event leaves the portal behind.\n    evidence: The plan names no latency bound.\n    direction: Name a latency bound.\n---\n\n# First pass\n\nEvents may repeat.\n\n# Second pass\n\nEvents may arrive late.\n",
	revisionPath: "---\ntype: Workflow Log Entry\nschema: workflow/log-entry/1\ntitle: Review folded\ndescription: Folded the review of the feed plan.\n" + generatedHeader +
		"skill: revising-plan\naction: Update\ndispositions:\n  - source: critiques/feed-review-k4wd\n    item: f1\n    disposition: applied\n    rationale: The plan names the deduplication.\n    touched: []\n" +
		"  - source: research/feed-facts-k4wd\n    item: p1\n    disposition: not-applied\n    rationale: The page stays as it is.\n    touched: []\n---\n\nFolded the review.\n",
	closeOutPath: "---\ntype: Workflow Close-out Record\nschema: workflow/close-out/1\ntitle: Close-out of the feed\ndescription: The feed is done.\n" + generatedHeader +
		"plan: plan\npackage: work/invoice-feed-rollout-k3ne\nresult: met\nsource: independent\ncriteria:\n  - criterion: An invoice is visible in the portal.\n    success_criterion: s1\n    status: met\n    evidence: Opened the portal for a test customer.\nblockers: []\nregister: []\nseeds: []\n---\n\n# Result\n\nThe feed is done.\n",
	notesPath: "---\ntype: Workflow Implementation Notes\nschema: workflow/implementation-notes/1\ntitle: Notes of the portal feed\ndescription: How the portal feed was built.\n" + generatedHeader +
		"work: work/portal-invoice-feed-c5rt\nworktree: ../portal\nbranch: portal-feed\ntasks:\n  - id: list\n    concern: The list\n    summary: Listed the invoices.\ndecision_notes: []\nchecks: []\nself_check:\n  - criterion: c1\n    result: met\n---\n\n# Notes\n\nListed the invoices.\n",
	verdictPath: "---\ntype: Workflow Verdict\nschema: workflow/verdict/1\ntitle: Verdict of the portal feed\ndescription: One criterion passed.\n" + generatedHeader +
		"work: work/portal-invoice-feed-c5rt\nworktree_hash_method: git\nworktree_hash: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nchange_hash_method: git\nchange_hash: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\nsource: independent\nresults:\n  - criterion: c1\n    result: pass\n    evidence: Opened the invoices page.\n---\n\n# Verdict\n\nOne criterion passed.\n",
	commentPath: "---\ntype: Workflow Inline Comment\nschema: workflow/inline-comment/1\ntitle: Comment on the list\ndescription: Why the list reads the feed.\n" + generatedHeader +
		"work: work/portal-invoice-feed-c5rt\npath: src/list.ts\nline: 12\nside: right\nmarker: list-feed\nlabel: decision\ndecision: decisions/delivery-method-b3ne\n---\n\nThe list reads the feed.\n",
}

// commitMessage is a commit message of the portal work item with the given
// order keys.
func commitMessage(subject, order string) string {
	return "---\ntype: Workflow Commit Message\nschema: workflow/commit-message/1\ntitle: " + subject + "\ndescription: One commit of the portal feed.\n" + generatedHeader +
		"work: work/portal-invoice-feed-c5rt\nbranch: portal-feed\n" + order + "---\n\nfeat(portal): " + subject + "\n"
}

// with returns the files of extras that a case adds.
func with(paths ...string) map[string]string {
	files := map[string]string{}
	for _, path := range paths {
		files[path] = extras[path]
	}
	return files
}

// edit is one change to a copy of the base bundle.
type edit struct {
	file string
	old  string
	new  string
}

// mutation breaks the base bundle in one way. rename moves a file before the
// edits apply; create adds a file.
type mutation struct {
	name   string
	edits  []edit
	rename [2]string
	create map[string]string
	// finds is the text of a roadmap finding that a family case must add.
	finds string
}

var mutations = []mutation{
	{name: "ready work that waits on a decision", edits: []edit{{retire, "readiness: waiting", "readiness: ready"}}},
	{name: "waiting work without waits_on", edits: []edit{{retire, "waits_on:\n  - decisions/nightly-retention-7k2f\n", ""}}},
	{name: "a depends_on cycle", edits: []edit{{publish, "criteria:", "depends_on:\n  - work/portal-invoice-feed-c5rt\ncriteria:"}}},
	{name: "a relation to its own file", edits: []edit{{portal, "  - work/publish-invoice-events-m2qd", "  - work/portal-invoice-feed-c5rt"}}},
	{name: "a relation to a missing file", edits: []edit{{portal, "  - work/publish-invoice-events-m2qd", "  - work/missing-item-zz22"}}},
	{name: "a parent that is no work package", edits: []edit{{portal, "kind: work-item", "kind: work-item\nparent: work/publish-invoice-events-m2qd"}}},
	{name: "a decision list naming work", edits: []edit{{publish, "  - decisions/delivery-method-b3ne", "  - work/portal-invoice-feed-c5rt"}}},
	{name: "a schema name outside the pattern", edits: []edit{{publish, "schema: workflow/work-item/1", "schema: workflow/work-item/one"}}},
	{name: "a schema version without a schema file", edits: []edit{{publish, "schema: workflow/work-item/1", "schema: workflow/work-item/2"}}},
	{name: "a value outside an enum", edits: []edit{{portal, "readiness: ready", "readiness: soon"}}},
	{name: "a missing required key", edits: []edit{{portal, "title: Show the feed in the portal\n", ""}}},
	{name: "a criterion id outside the pattern", edits: []edit{{portal, "  - id: c1", "  - id: x1"}}},
	{name: "an empty team", edits: []edit{{portal, "team: Portal", "team: \"\""}}},
	{name: "a repeated depends_on entry", edits: []edit{{portal, "  - work/publish-invoice-events-m2qd", "  - work/publish-invoice-events-m2qd\n  - work/publish-invoice-events-m2qd"}}},
	{name: "a list where a string belongs", edits: []edit{{portal, "team: Portal", "team: [Portal]"}}},
	{name: "an empty criteria list", edits: []edit{{portal, "criteria:\n  - id: c1\n    text: A published invoice is listed on the portal invoices page.\n    verification: Open the invoices page for a test customer.\n", "criteria: []\n"}}},
	{name: "a repeated criterion id", edits: []edit{{portal, "criteria:\n", "criteria:\n  - id: c1\n    text: Another.\n    verification: Look.\n"}}},
	{name: "a timestamp without an offset", edits: []edit{{portal, "at: 2026-10-22T09:00:00+02:00", "at: 2026-10-22T09:00:00"}}},
	{name: "a footnote without a source", edits: []edit{{portal, "\n---\n", "\n---\n\nSee the feed.[^feed]\n\n[^feed]: The feed.\n"}}},
	{name: "a source that is never cited", edits: []edit{{portal, "kind: work-item", "kind: work-item\nsources:\n  - {resource: https://example.org/feed, id: feed}"}}},
	{name: "a superseded_by without deprecation", edits: []edit{{method, "owner: Billing", "owner: Billing\nsuperseded_by: decisions/nightly-retention-7k2f"}}},
	{name: "a deprecated decision without a replacement", edits: []edit{{method, "owner: Billing", "owner: Billing\nstatus: deprecated"}}},
	{name: "a YAML anchor", edits: []edit{{portal, "team: Portal", "team: &team Portal"}}},
	{name: "a YAML alias without an anchor", edits: []edit{{portal, "team: Portal", "team: *team"}}},
	{name: "a YAML flow pair", edits: []edit{{portal, "team: Portal", "team: Portal\ntags: [a: 1]"}}},
	{name: "a duplicate key", edits: []edit{{portal, "team: Portal", "team: Portal\nteam: Billing"}}},
	{name: "a frontmatter that never closes", edits: []edit{{portal, "verification: Open the invoices page for a test customer.\n---", "verification: Open the invoices page for a test customer."}}},
	{name: "a file without frontmatter", edits: []edit{{portal, "---\ntype: Workflow Work Item", "type: Workflow Work Item"}}},
	{name: "a file without a type", edits: []edit{{portal, "type: Workflow Work Item\n", ""}}},
	{name: "a work item in the decisions directory", rename: [2]string{portal, "decisions/portal-invoice-feed-c5rt.md"}},
	{name: "a work file name without a suffix", rename: [2]string{portal, "work/PortalFeed.md"}},
	{name: "a root index of another version", create: map[string]string{"index.md": "---\nokf_version: \"0.1\"\n---\n"}},
	{name: "frontmatter in a nested index", create: map[string]string{"work/index.md": "---\ntype: Index\n---\n"}},
	// The keys and rules of the typed bundle keys.
	{name: "a repeated success criterion id", edits: []edit{{"plan.md", "success_criteria:\n", "success_criteria:\n  - id: s1\n    text: Another.\n"}}},
	{name: "a repeated finding id", create: with(critiquePath), edits: []edit{{critiquePath, "id: f2", "id: f1"}}},
	{name: "a repeated page correction id", create: with(researchPath), edits: []edit{{researchPath, "page_corrections:\n", "page_corrections:\n  - id: p1\n    page: docs/other.md\n    text: Another.\n"}}},
	{name: "an answer of a file that is no research file", create: with(misplacedPath), edits: []edit{{method, "answers: []", "answers:\n  - research: research/feed-note-q7wd\n    question: feed-format"}}},
	{name: "an answer of a deprecated research file", create: with(researchPath, correctionPath), edits: []edit{{researchPath, "subject:", "status: deprecated\nsuperseded_by: research/feed-facts-corrected-m2qd\nsubject:"}, {correctionPath, "corrects:\n  - research/feed-facts-k4wd\n", ""}, {method, "answers: []", "answers:\n  - research: research/feed-facts-k4wd\n    question: feed-format"}}},
	{name: "an answer of a corrected research file", create: with(researchPath, correctionPath), edits: []edit{{method, "answers: []", "answers:\n  - research: research/feed-facts-k4wd\n    question: feed-format"}}},
	{name: "an answer of a question the research lacks", create: with(researchPath), edits: []edit{{method, "answers: []", "answers:\n  - research: research/feed-facts-k4wd\n    question: no-such-question"}}},
	{name: "an answer of a missing research file", edits: []edit{{method, "answers: []", "answers:\n  - research: research/missing-zz22\n    question: feed-format"}}},
	{name: "an acceptance of a file that is no work item", create: map[string]string{"work/feed-note-k4wd.md": extras[misplacedPath]}, edits: []edit{{method, "answers: []", "answers: []\naccepts:\n  - work: work/feed-note-k4wd\n    criterion: c1"}}},
	{name: "an acceptance of a missing work item", edits: []edit{{method, "answers: []", "answers: []\naccepts:\n  - work: work/missing-item-zz22\n    criterion: c1"}}},
	{name: "an acceptance of a criterion the work item lacks", edits: []edit{{method, "answers: []", "answers: []\naccepts:\n  - work: work/portal-invoice-feed-c5rt\n    criterion: c9"}}},
	{name: "an acceptance on a decision that is not settled", edits: []edit{{method, "state: settled\nowner: Billing\nanswers: []", "state: paused\nowner: Billing\nanswers: []\naccepts:\n  - work: work/portal-invoice-feed-c5rt\n    criterion: c1"}}},
	{name: "an acceptance on a decision that no person verified", edits: []edit{{method, "verified: {by: human:jdoe, at: 2026-10-22T09:00:00+02:00}\n", ""}, {method, "answers: []", "answers: []\naccepts:\n  - work: work/portal-invoice-feed-c5rt\n    criterion: c1"}}},
	{name: "a disposition of a finding the critique lacks", create: with(critiquePath, researchPath, revisionPath), edits: []edit{{revisionPath, "item: f1", "item: f9"}}},
	{name: "a disposition of a page correction the research lacks", create: with(critiquePath, researchPath, revisionPath), edits: []edit{{revisionPath, "item: p1", "item: p9"}}},
	{name: "a close-out criterion the plan lacks", create: with(closeOutPath), edits: []edit{{closeOutPath, "success_criterion: s1", "success_criterion: s9"}}},
	{name: "a self-check criterion the work item lacks", create: with(notesPath), edits: []edit{{notesPath, "criterion: c1", "criterion: c9"}}},
	{name: "a plan without success criteria", edits: []edit{{"plan.md", "success_criteria:\n  - id: s1\n    text: An invoice issued in the test environment is visible in the portal within 60 seconds.\n", ""}}},
	{name: "a decision without answers", edits: []edit{{method, "answers: []\n", ""}}},
	{name: "a revising-plan log entry without dispositions", create: with(critiquePath, researchPath, revisionPath), edits: []edit{{revisionPath, "dispositions:\n  - source: critiques/feed-review-k4wd\n    item: f1\n    disposition: applied\n    rationale: The plan names the deduplication.\n    touched: []\n  - source: research/feed-facts-k4wd\n    item: p1\n    disposition: not-applied\n    rationale: The page stays as it is.\n    touched: []\n", ""}}},
	{name: "dispositions on a log entry of another skill", edits: []edit{{planLogPath, "action: Creation", "action: Creation\ndispositions: []"}}},
	{name: "a second-pass finding with a review", create: with(critiquePath), edits: []edit{{critiquePath, "    pass: second\n", "    pass: second\n    review: confirmed\n"}}},
	{name: "a git change hash method without a change hash", create: with(verdictPath), edits: []edit{{verdictPath, "change_hash: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\n", ""}}},
	{name: "a git worktree hash method without a worktree hash", create: with(verdictPath), edits: []edit{{verdictPath, "worktree_hash: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n", ""}}},
	{name: "a none change hash method with a change hash", create: with(verdictPath), edits: []edit{{verdictPath, "change_hash_method: git", "change_hash_method: none"}}},
	{name: "a gated close-out criterion without an owner", create: with(closeOutPath), edits: []edit{{closeOutPath, "status: met", "status: gated\n    gate: A review of the portal."}}},
	{name: "an inline comment labelled decision without a decision", create: with(commentPath), edits: []edit{{commentPath, "decision: decisions/delivery-method-b3ne\n", ""}}},
	{name: "an inline comment decision that is no decision", create: with(commentPath), edits: []edit{{commentPath, "decision: decisions/delivery-method-b3ne", "decision: work/portal-invoice-feed-c5rt"}}},
	{name: "two first commit messages", create: with(renamePath, movePath, shipPath), edits: []edit{{movePath, "follows: deliveries/portal-invoice-feed-c5rt/commit-messages/rename-the-list-k4wd\n", ""}}},
	{name: "two commit messages that follow one", create: with(renamePath, movePath, shipPath), edits: []edit{{shipPath, "move-the-feed-m2qd", "rename-the-list-k4wd"}}},
	{name: "a follows cycle", create: with(renamePath, movePath, shipPath), edits: []edit{{renamePath, "paths:", "follows: deliveries/portal-invoice-feed-c5rt/commit-messages/list-the-invoices-q7wd\npaths:"}}},
	{name: "a follows of another type", create: with(renamePath, movePath, shipPath, commentPath), edits: []edit{{shipPath, "commit-messages/move-the-feed-m2qd", "comments/k4wd"}}},
	{name: "a follows of a missing commit message", create: with(renamePath, movePath, shipPath), edits: []edit{{shipPath, "move-the-feed-m2qd", "gone-zz22"}}},
	{name: "a commit message without paths before the last", create: with(renamePath, movePath, shipPath), edits: []edit{{movePath, "paths:\n  - src/feed.ts\n", ""}}},
	{name: "a last commit message with paths", create: with(renamePath, movePath, shipPath), edits: []edit{{shipPath, "branch: portal-feed\n", "branch: portal-feed\npaths:\n  - src/rest.ts\n"}}},
	{name: "a path in two commits", create: with(renamePath, movePath, shipPath), edits: []edit{{movePath, "  - src/feed.ts\n", "  - src/feed.ts\n  - src/list.ts\n"}}},
	{name: "a commit message of another work item", create: with(renamePath, movePath, shipPath), edits: []edit{{shipPath, "work: work/portal-invoice-feed-c5rt", "work: work/publish-invoice-events-m2qd"}}},
	{name: "a commit message at the place of one message", create: map[string]string{"deliveries/portal-invoice-feed-c5rt/commit-message.md": commitMessage("list the invoices", "")}},
	{name: "a self-check result outside the enum", create: with(notesPath), edits: []edit{{notesPath, "result: met", "result: done"}}},
}

// familyBase is a valid eval family: the roadmap lists three changes, and the
// two that depend on the first have a member bundle each.
const familyBase = "recording-handoff/evals/files/a-new-change-joins-the-family-roadmap/plans/transit-fares"

const (
	roadmapPath = "roadmap.md"
	// lastChange is the last entry of the roadmap of the base family.
	lastChange = "  - bundle: rider-refunds\n    depends_on:\n      - fare-capping\n"
)

// The cases of the roadmap rules: each edits roadmap.md of the base family.
var familyMutations = []mutation{
	{name: "a member bundle that is not listed", edits: []edit{{roadmapPath, lastChange, ""}}, finds: "member bundle is not listed in changes: rider-refunds"},
	{name: "a bundle that is no member", edits: []edit{{roadmapPath, "bundle: rider-refunds", "bundle: rider-refund"}}, finds: "bundle names no member bundle: rider-refund"},
	{name: "a depends_on name that is no member", edits: []edit{{roadmapPath, "      - fare-capping\n", "      - fare-capping\n      - ghost-change\n"}}, finds: "depends_on names no member bundle: ghost-change"},
	{name: "a bundle that is listed twice", edits: []edit{{roadmapPath, lastChange, "  - bundle: zone-pricing\n    depends_on: []\n" + lastChange}}, finds: "bundle is listed twice: zone-pricing"},
	{name: "a change that depends on itself", edits: []edit{{roadmapPath, "depends_on: []", "depends_on: [fare-capping]"}}, finds: "depends_on refers to the change itself: fare-capping"},
	{name: "a depends_on cycle between changes", edits: []edit{{roadmapPath, "depends_on: []", "depends_on: [zone-pricing]"}}, finds: "depends_on forms a cycle: fare-capping, zone-pricing"},
	{name: "a depends_on cycle through a duplicate entry", edits: []edit{{roadmapPath, lastChange, lastChange + "  - bundle: fare-capping\n    depends_on: [rider-refunds]\n"}}, finds: "depends_on forms a cycle: fare-capping, rider-refunds"},
	{name: "a roadmap without changes", edits: []edit{{roadmapPath, "changes:", "entries:"}}, finds: "changes"},
	{name: "a roadmap change without depends_on", edits: []edit{{roadmapPath, "    depends_on: []\n", ""}}, finds: "depends_on"},
	{name: "a repeated depends_on name", edits: []edit{{roadmapPath, "      - fare-capping\n", "      - fare-capping\n      - fare-capping\n"}}, finds: "repeats item"},
	{name: "a bundle name outside the kebab pattern", edits: []edit{{roadmapPath, "bundle: zone-pricing", "bundle: Zone_Pricing"}}, finds: "Zone_Pricing"},
	{name: "a roadmap of another type", edits: []edit{{roadmapPath, "type: Workflow Roadmap", "type: Workflow Plan"}}, finds: "must be \"Workflow Roadmap\""},
	{name: "a roadmap without frontmatter", edits: []edit{{roadmapPath, "---\ntype: Workflow Roadmap", "type: Workflow Roadmap"}}, finds: "frontmatter"},
}

// checked counts the findings of the validator outside the generated files,
// which it leaves out for a directory whose files already have an error.
func checked(ref reference) int {
	count := 0
	for _, f := range ref.Findings {
		if !strings.HasPrefix(f.Message, "generated file ") {
			count++
		}
	}
	return count
}

func copyBundle(t *testing.T, from string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "bundle")
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
	return to
}

func apply(t *testing.T, dir string, m mutation) {
	t.Helper()
	if m.rename[0] != "" {
		if err := os.Rename(filepath.Join(dir, m.rename[0]), filepath.Join(dir, m.rename[1])); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range m.create {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range m.edits {
		file := filepath.Join(dir, e.file)
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), e.old) {
			t.Fatalf("%s holds no %q", e.file, e.old)
		}
		if err := os.WriteFile(file, []byte(strings.Replace(string(data), e.old, e.new, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestTheLibraryAgreesWithTheValidatorOnBrokenBundles breaks a valid bundle in
// one way per case. Each case must add a finding of the validator and of the
// library, so no case passes because nothing was found.
func TestTheLibraryAgreesWithTheValidatorOnBrokenBundles(t *testing.T) {
	skills := skillsDirectory(t)
	defaults, err := wiring.DefaultSchemas(skills)
	if err != nil {
		t.Fatal(err)
	}
	schemas := wiring.Schemas{Defaults: defaults}
	origin := filepath.Join(skills, filepath.FromSlash(base))
	before := validate(t, skills, origin)
	baseline, err := wiring.Open(origin, schemas)
	if err != nil {
		t.Fatal(err)
	}
	compare(t, "base", within(""), baseline, before)
	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			dir := copyBundle(t, origin)
			apply(t, dir, m)
			after := validate(t, skills, dir)
			result, err := wiring.Open(dir, schemas)
			if err != nil {
				t.Fatal(err)
			}
			compare(t, m.name, within(""), result, after)
			if checked(after) <= checked(before) {
				t.Errorf("the validator finds nothing new: %v", after.Findings)
			}
			if len(result.Findings) <= len(baseline.Findings) {
				t.Errorf("the library finds nothing new; the validator reports %v", after.Findings)
			}
		})
	}
}

// roadmapFindings returns the findings on the roadmap in the report of the
// validator or of the library.
func roadmapFindings(ref reference) []string {
	var out []string
	for _, f := range ref.Findings {
		if path, ok := roadmapScope(f.Path); ok && f.Severity == "error" {
			out = append(out, path+": "+f.Message)
		}
	}
	return out
}

// TestTheLibraryAgreesWithTheValidatorOnBrokenRoadmaps breaks the roadmap of a
// valid family in one way per case. Each case must add a roadmap error of the
// validator and a failing roadmap finding of the library, and the library must
// name the expected problem.
func TestTheLibraryAgreesWithTheValidatorOnBrokenRoadmaps(t *testing.T) {
	skills := skillsDirectory(t)
	defaults, err := wiring.DefaultSchemas(skills)
	if err != nil {
		t.Fatal(err)
	}
	schemas := wiring.Schemas{Defaults: defaults}
	origin := filepath.Join(skills, filepath.FromSlash(familyBase))
	before := validate(t, skills, origin)
	baseline, isFamily, err := wiring.OpenFamily(origin, schemas)
	if err != nil || !isFamily {
		t.Fatalf("the base is no family: %v", err)
	}
	compareRoadmap(t, "base", baseline.RoadmapFindings, before)
	if baseline.Roadmap == nil || len(baseline.Roadmap.Changes) == 0 {
		t.Fatalf("the base roadmap has no typed changes: %+v", baseline.Roadmap)
	}
	if len(baseline.RoadmapFindings) != 0 || len(roadmapFindings(before)) != 0 {
		t.Fatalf("the base roadmap has findings: %v, validator %v", baseline.RoadmapFindings, before.Findings)
	}
	for _, m := range familyMutations {
		t.Run(m.name, func(t *testing.T) {
			dir := copyBundle(t, origin)
			apply(t, dir, m)
			after := validate(t, skills, dir)
			result, _, err := wiring.OpenFamily(dir, schemas)
			if err != nil {
				t.Fatal(err)
			}
			compareRoadmap(t, m.name, result.RoadmapFindings, after)
			if len(roadmapFindings(after)) == 0 {
				t.Errorf("the validator finds nothing new on the roadmap: %v", after.Findings)
			}
			if !report.Fails(result.RoadmapFindings) {
				t.Errorf("the library finds no failure on the roadmap; the validator reports %v", after.Findings)
			}
			if result.Roadmap != nil {
				t.Errorf("the library decodes a roadmap that fails: %+v", result.Roadmap)
			}
			named := false
			for _, f := range result.RoadmapFindings {
				named = named || strings.Contains(f.Message, m.finds)
			}
			if !named {
				t.Errorf("no roadmap finding names %q: %v", m.finds, result.RoadmapFindings)
			}
		})
	}
}
