//go:build integration

package parity_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	planLogPath     = "log/2026-10-22-writing-plan-a2b3.md"
	generatedHeader = "generated: {by: test/0.1.0, at: 2026-10-23T09:00:00+02:00}\n"
)

var extras = map[string]string{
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
	{name: "a self-check result outside the enum", create: with(notesPath), edits: []edit{{notesPath, "result: met", "result: done"}}},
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
	compare(t, "base", "", baseline, before)
	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			dir := copyBundle(t, origin)
			apply(t, dir, m)
			after := validate(t, skills, dir)
			result, err := wiring.Open(dir, schemas)
			if err != nil {
				t.Fatal(err)
			}
			compare(t, m.name, "", result, after)
			if checked(after) <= checked(before) {
				t.Errorf("the validator finds nothing new: %v", after.Findings)
			}
			if len(result.Findings) <= len(baseline.Findings) {
				t.Errorf("the library finds nothing new; the validator reports %v", after.Findings)
			}
		})
	}
}
