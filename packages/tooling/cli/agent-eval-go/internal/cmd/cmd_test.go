package cmd_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/agents"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/types"
	"github.com/xonovex/platform/packages/library/shared-config-go/pkg/configtest"
	"github.com/xonovex/platform/packages/library/shared-config-go/pkg/layer"
	"github.com/xonovex/platform/packages/library/shared-config-go/pkg/trust"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/cmd"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/harness"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/predicate"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/protocol/protocoltest"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/registry"
)

var today = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

const triggerDoc = `{"version":1,"skill":"alpha","queries":[
 {"id":"yes","prompt":"load it","shouldTrigger":true,"split":"validation"},
 {"id":"no","prompt":"leave it","shouldTrigger":false,"split":"train"}]}`

const project = `{"version":1,"eval":{"pluginDirs":["plugins"],"defaultProfile":"ci","profiles":{"ci":{"harness":"claude","model":"m"}}}}`

// projectFile is the project agentic.json in the working directory.
const projectFile = "/w/agentic.json"

// stateDir holds the approval ledger of the fixture.
const stateDir = "/home/u/.local/state/agentic"

func baseFiles() map[string]string {
	return map[string]string{
		projectFile: project,
		"/w/plugins/core/.claude-plugin/plugin.json":     `{"name":"core","skills":"./skills/"}`,
		"/w/plugins/core/skills/alpha/SKILL.md":          "a",
		"/w/plugins/core/skills/alpha/eval-trigger.json": triggerDoc,
	}
}

type fixture struct {
	deps cmd.Dependencies
	out  *bytes.Buffer
	fs   fs.FileSystem
	exec *protocoltest.Exec
	// facts are the harness facts the last run built its engine over.
	facts agents.Catalog
}

func selects(by map[string]string) *protocoltest.Exec {
	return &protocoltest.Exec{Respond: func(r harness.Request) (harness.Observation, error) {
		return harness.Observation{Selected: by[r.Prompt], Usage: model.Usage{CostUSD: 0.01, InputTokens: 5}}, nil
	}}
}

func newFixture(t *testing.T, files map[string]string, exec *protocoltest.Exec) *fixture {
	t.Helper()
	fsys := memfs.New(files)
	validator, err := wiring.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{out: &bytes.Buffer{}, fs: fsys, exec: exec}
	nextID := 0
	f.deps = cmd.Dependencies{
		FS: fsys, Validator: validator, ConfigFiles: approved(files), Prompter: &configtest.Prompter{},
		Places: configtest.Places{User: "/home/u/.config/agentic", State: stateDir, Wd: "/w"}, Protocols: registry.Protocols(),
		Engine: func(facts agents.Catalog, _ model.Sandbox) (harness.Executor, *predicate.Registry, error) {
			f.facts = facts
			return exec, registry.Predicates(exec), nil
		},
		Env: map[string]string{}, Dir: "/w",
		Now: func() time.Time { return today }, Out: f.out, Err: &bytes.Buffer{},
		NewRunID: func() string { nextID++; return strconv.Itoa(nextID) },
	}
	return f
}

// approved holds the files and a ledger that approves the project file, so a
// test that is not about the trust gate runs past it.
func approved(files map[string]string) *configtest.Files {
	config := map[string]string{}
	for name, content := range files {
		config[name] = content
	}
	if content, ok := files[projectFile]; ok {
		config[stateDir+"/trust.json"] = `{"version":1,"approvals":[{"digest":"` + layer.Digest([]byte(content)) + `","path":"` + projectFile + `"}]}`
	}
	return configtest.NewFiles(config)
}

// run executes the command and returns the exit status as the binary maps it.
func (f *fixture) run(args ...string) (int, error) {
	f.out.Reset()
	root := cmd.NewRootCommand(f.deps)
	root.SetArgs(args)
	err := root.Execute()
	var exit cmd.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exit):
		return exit.Code, nil
	}
	return 2, err
}

var good = map[string]string{"load it": "target", "leave it": "none"}

func TestTriggerPassesAndRecordsResultsAndCost(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	code, err := f.run("trigger", "alpha", "--runs", "1")
	if err != nil || code != 0 || !strings.Contains(f.out.String(), "PASS") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if calls := f.exec.Calls(); len(calls) != 2 || calls[0].Model != "m" || calls[0].Harness != "claude" {
		t.Fatalf("the profile of the project file applies: %+v", calls)
	}
	id := ""
	entries, _ := f.fs.ReadDir("/w/.agent-eval/results")
	for _, e := range entries {
		if e.IsDir {
			id = e.Name
		}
	}
	if id == "" {
		t.Fatal("no run directory")
	}
	costCode, err := f.run("cost")
	if err != nil || costCode != 0 || !strings.Contains(f.out.String(), "trigger") || !strings.Contains(f.out.String(), "total") {
		t.Fatalf("%v\n%s", err, f.out)
	}
	if _, err := f.run("cost", "--protocol", "output"); err != nil || !strings.Contains(f.out.String(), "0 runs") {
		t.Fatalf("%v\n%s", err, f.out)
	}

	results := "/w/.agent-eval/results/" + id + "/results.json"
	if code, err := f.run("baseline", "record", results); err != nil || code != 0 || !strings.Contains(f.out.String(), "recorded 2 cases") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	// Two trials on each side bound the difference far below the tolerance, so
	// even an identical run of one query run each is a regression.
	if code, err := f.run("baseline", "compare", results); err != nil || code != 1 || !strings.Contains(f.out.String(), "more runs of each case narrow the bound") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestCostIncludesCheckpointsAfterHistoryWriteFailure(t *testing.T) {
	for _, resultsDir := range []string{cmd.DefaultResultsDir, "my-results"} {
		t.Run(resultsDir, func(t *testing.T) {
			f := newFixture(t, baseFiles(), selects(good))
			writeFailure := errors.New("cost history write failed")
			f.deps.ReplaceFile = func(name string, data []byte) error {
				if strings.HasSuffix(name, "/"+cmd.CostFile) {
					return writeFailure
				}
				return f.fs.WriteFile(name, data)
			}
			run := []string{"trigger", "alpha", "--runs", "1", "--results-dir", resultsDir}
			if _, err := f.run(run...); !errors.Is(err, writeFailure) {
				t.Fatalf("run error = %v, want the history write error", err)
			}
			costArgs := []string{"cost"}
			if resultsDir != cmd.DefaultResultsDir {
				costArgs = append(costArgs, "--file", resultsDir+"/"+cmd.CostFile)
			}
			checkCost := func() {
				t.Helper()
				if code, err := f.run(costArgs...); code != 0 || err != nil ||
					!strings.Contains(f.out.String(), "1 runs    2 model runs $0.0200") {
					t.Fatalf("cost = %d, %v\n%s", code, err, f.out)
				}
			}
			checkCost()
			f.deps.ReplaceFile = nil
			if code, err := f.run(append(run, "--resume")...); code != 0 || err != nil {
				t.Fatalf("resume = %d, %v\n%s", code, err, f.out)
			}
			checkCost()
			if len(f.exec.Calls()) != 2 {
				t.Fatalf("resume should reuse the checkpoint, calls = %+v", f.exec.Calls())
			}
		})
	}
}

func TestCostReadsAStandaloneHistoryFile(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	if err := f.fs.WriteFile("/w/snapshot.json", []byte(`{"version":1,"entries":[]}`)); err != nil {
		t.Fatal(err)
	}
	if err := f.fs.WriteFile("/w/other/results.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if code, err := f.run("cost", "--file", "snapshot.json"); code != 0 || err != nil ||
		!strings.Contains(f.out.String(), "0 model runs $0.0000") {
		t.Fatalf("cost = %d, %v\n%s", code, err, f.out)
	}
}

// checkpoints runs the trigger eval once in each results directory and returns
// the results files.
func checkpoints(t *testing.T, f *fixture, dirs int, extra ...string) []string {
	t.Helper()
	var files []string
	for i := range dirs {
		dir := "/w/runs/" + string(rune('a'+i))
		if code, err := f.run(append([]string{"trigger", "alpha", "--runs", "3", "--results-dir", dir, "--format", "json"}, extra...)...); err != nil || code != 0 {
			t.Fatalf("%d %v\n%s", code, err, f.out)
		}
		report := resultReport(t, f.out.Bytes())
		files = append(files, dir+"/"+report.RunID+"/results.json")
	}
	return files
}

func TestBaselinePoolsSeveralRunsOfTheSameInputs(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	// Five runs of two queries at three runs each are 30 passed trials a side, so
	// the bound is -z²/(30 + z²) = -0.0827 and the identical run passes.
	files := checkpoints(t, f, 5)
	if code, err := f.run(append([]string{"baseline", "record"}, files...)...); err != nil || code != 0 || !strings.Contains(f.out.String(), "recorded 2 cases") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	code, err := f.run(append([]string{"baseline", "compare"}, files...)...)
	if err != nil || code != 0 || !strings.Contains(f.out.String(), "baseline: 30/30 passed") || !strings.Contains(f.out.String(), "no regression") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if _, err := f.run("baseline", "compare", files[0], files[0]); err == nil || !strings.Contains(err.Error(), "named twice") {
		t.Fatalf("%v", err)
	}
	data, err := f.fs.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	const copiedResults = "/w/copied-results.json"
	if err := f.fs.WriteFile(copiedResults, data); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"record", "compare"} {
		if _, err := f.run("baseline", action, files[0], copiedResults); err == nil || !strings.Contains(err.Error(), "duplicate run ID") {
			t.Errorf("baseline %s: %v", action, err)
		}
	}
	other := checkpoints(t, f, 1, "--threshold", "0.9")
	if _, err := f.run("baseline", "compare", files[0], other[0]); err == nil || !strings.Contains(err.Error(), "same inputs") {
		t.Fatalf("%v", err)
	}
	if _, err := f.run("baseline", "record", files[0], "--tolerance", "2"); err == nil || !strings.Contains(err.Error(), "tolerance") {
		t.Fatalf("%v", err)
	}
	_ = f.fs.WriteFile("/w/.agent-eval/baseline.json", []byte(`{"version":1,"protocol":"trigger","profile":"ci","inputsDigest":"sha256:0000000000000000000000000000000000000000000000000000000000000000","recordedAt":"2026-01-01T00:00:00Z","tolerance":0.1,"cases":[{"id":"yes","passRate":1,"runs":3}]}`))
	if _, err := f.run("baseline", "compare", files[0]); err == nil || !strings.Contains(err.Error(), "record the baseline again") {
		t.Fatalf("a baseline without trial counts asks to record it again: %v", err)
	}
	_ = f.fs.WriteFile("/w/.agent-eval/baseline.json", []byte(`{"version":1,"protocol":"output","profile":"ci","inputsDigest":"sha256:0000000000000000000000000000000000000000000000000000000000000000","recordedAt":"2026-01-01T00:00:00Z","tolerance":0.1,"cases":[{"id":"yes","runs":3,"trials":{"passed":3,"total":3}}]}`))
	if _, err := f.run("baseline", "compare", files[0]); err == nil || !strings.Contains(err.Error(), "output baseline") {
		t.Fatalf("%v", err)
	}
	if _, err := f.run("baseline", "record", "/w/none.json"); err == nil {
		t.Fatal("an unreadable results file is an error")
	}
}

const outputDoc = `{"version":1,"skill":"alpha","cases":[
 {"id":"one","prompt":"do one","gate":"required","expect":[{"kind":"session","event":"command","match":"ls"}]}]}`

func TestOutputWithTheSkillOnlyMeasuresAndFeedsTheBaseline(t *testing.T) {
	files := baseFiles()
	files["/w/plugins/core/skills/alpha/eval-output.json"] = outputDoc
	exec := &protocoltest.Exec{Respond: func(r harness.Request) (harness.Observation, error) {
		return harness.Observation{TargetInvoked: r.WithSkill, Events: []harness.Event{{Kind: harness.EventCommand, Text: "ls"}}, Usage: model.Usage{CostUSD: 0.01}}, nil
	}}
	f := newFixture(t, files, exec)
	code, err := f.run("output", "alpha", "--runs", "3", "--with-skill-only")
	if err != nil || code != 0 || !strings.Contains(f.out.String(), ": MEASURED") || !strings.Contains(f.out.String(), "no tier verdict") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	for _, c := range exec.Calls() {
		if !c.WithSkill {
			t.Fatalf("a run without the skill started: %+v", c)
		}
	}
	if n := len(exec.Calls()); n != 3 {
		t.Fatalf("three runs of the one case with the skill, got %d", n)
	}
	entries, _ := f.fs.ReadDir("/w/.agent-eval/results")
	var results string
	for _, e := range entries {
		if e.IsDir {
			results = "/w/.agent-eval/results/" + e.Name + "/results.json"
		}
	}
	if code, err := f.run("baseline", "record", results); err != nil || code != 0 || !strings.Contains(f.out.String(), "recorded 1 cases") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	code, err = f.run("baseline", "compare", results)
	if err != nil || !strings.Contains(f.out.String(), "current:  3/3 passed (1.0000), skill loaded in 3/3 runs") || code != 1 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if code, err := f.run("trigger", "alpha", "--with-skill-only"); err == nil && code == 0 {
		t.Fatal("only the output command takes the flag")
	}
}

func TestBaselineCompareFindsARegression(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	_, _ = f.run("trigger", "alpha", "--runs", "1")
	entries, _ := f.fs.ReadDir("/w/.agent-eval/results")
	var results string
	for _, e := range entries {
		if e.IsDir {
			results = "/w/.agent-eval/results/" + e.Name + "/results.json"
		}
	}
	_, _ = f.run("baseline", "record", results)
	f.exec.Respond = func(harness.Request) (harness.Observation, error) {
		return harness.Observation{Selected: "none"}, nil
	}
	// A different threshold is a different run id, so this run is fresh.
	if code, _ := f.run("trigger", "alpha", "--runs", "1", "--threshold", "0.9"); code != 1 {
		t.Fatalf("the failing run exits 1, got %d\n%s", code, f.out)
	}
	recorded := results
	entries, _ = f.fs.ReadDir("/w/.agent-eval/results")
	for _, e := range entries {
		if path := "/w/.agent-eval/results/" + e.Name + "/results.json"; e.IsDir && path != recorded {
			results = path
		}
	}
	code, err := f.run("baseline", "compare", results)
	if err != nil || code != 1 || !strings.Contains(f.out.String(), "changed   yes: 1/1 -> 0/1") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestDryRunRunsNoModel(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	code, err := f.run("trigger", "alpha", "--dry-run")
	if err != nil || code != 0 || !strings.Contains(f.out.String(), "dry run: 2 units planned") || len(f.exec.Calls()) != 0 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestFreshRunsWithMatchingInputsKeepSeparateResultsAndCosts(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	args := []string{"trigger", "alpha", "--runs", "1", "--format", "json"}
	var ids []string
	for i := range 2 {
		f.deps.Now = func() time.Time { return today.Add(time.Duration(i)) }
		if code, err := f.run(args...); err != nil || code != 0 {
			t.Fatalf("%d %v\n%s", code, err, f.out)
		}
		ids = append(ids, resultReport(t, f.out.Bytes()).RunID)
	}
	if ids[0] == ids[1] {
		t.Fatal("fresh runs reused a run ID")
	}
	for _, id := range ids {
		if _, err := f.fs.ReadFile("/w/.agent-eval/results/" + id + "/results.json"); err != nil {
			t.Fatal(err)
		}
	}
	if code, err := f.run(append(args, "--resume")...); err != nil || code != 0 ||
		!strings.Contains(f.out.String(), ids[1]) || len(f.exec.Calls()) != 4 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if code, err := f.run("cost"); err != nil || code != 0 || !strings.Contains(f.out.String(), "4 model runs $0.0400") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func resultReport(t *testing.T, data []byte) model.Results {
	t.Helper()
	var report struct{ Results model.Results }
	if err := json.Unmarshal(data, &report); err != nil || report.Results.RunID == "" {
		t.Fatalf("%v\n%s", err, data)
	}
	return report.Results
}

func TestResumeUsesTheEffectiveTimeout(t *testing.T) {
	files := baseFiles()
	f := newFixture(t, files, selects(good))
	args := []string{"trigger", "alpha", "--runs", "1", "--resume"}
	for _, profile := range []string{project,
		strings.Replace(project, `"model":"m"`, `"model":"m","timeoutSeconds":60`, 1),
		strings.Replace(project, `"model":"m"`, `"model":"m","timeoutSeconds":1`, 1),
	} {
		files[projectFile] = profile
		f.deps.ConfigFiles = approved(files)
		if code, err := f.run(args...); err != nil || code != 0 {
			t.Fatalf("%d %v\n%s", code, err, f.out)
		}
	}
	calls := f.exec.Calls()
	if len(calls) != 4 || calls[0].Caps.Timeout != time.Minute || calls[2].Caps.Timeout != time.Second {
		t.Fatalf("want two calls at each effective timeout, got %+v", calls)
	}
}

func TestResumeMatchesSandboxAndHarnessSettings(t *testing.T) {
	files := baseFiles()
	f := newFixture(t, files, selects(good))
	args := []string{"trigger", "alpha", "--runs", "1", "--resume", "--format", "json"}
	resume := func(extra ...string) model.Results {
		t.Helper()
		if code, err := f.run(append(args, extra...)...); err != nil || code != 0 {
			t.Fatalf("%d %v\n%s", code, err, f.out)
		}
		return resultReport(t, f.out.Bytes())
	}

	host := resume()
	if explicit := resume("--sandbox", "none"); explicit.RunID != host.RunID {
		t.Fatal("explicit host execution did not reuse the default host run")
	}
	isolated := resume("--sandbox", "bwrap")
	if isolated.InputsDigest == host.InputsDigest || isolated.RunID == host.RunID {
		t.Fatal("sandbox execution reused the host run")
	}
	files["/home/u/.config/agentic/harnesses.d/claude.json"] = `{"binary":"/opt/claude"}`
	f.deps.ConfigFiles = approved(files)
	overridden := resume("--sandbox", "bwrap")
	if overridden.InputsDigest == isolated.InputsDigest || overridden.RunID == isolated.RunID || len(f.exec.Calls()) != 6 {
		t.Fatal("changing the harness binary did not start a fresh run")
	}
}

func TestOutputResumeMatchesTheJudgeHarnessSettings(t *testing.T) {
	files := baseFiles()
	files["/w/plugins/core/skills/alpha/eval-output.json"] = `{"version":1,"skill":"alpha","judge":{"harness":"codex","model":"document-judge"},"cases":[{"id":"one","prompt":"evaluate","gate":"required","expect":[{"kind":"llm","criterion":"is good","threshold":0.5}]}]}`
	exec := &protocoltest.Exec{Respond: func(r harness.Request) (harness.Observation, error) {
		if r.Role == harness.RoleJudge {
			return harness.Observation{Structured: `{"assertion_results":[{"text":"is good","passed":true,"evidence":"e"}]}`}, nil
		}
		return harness.Observation{Text: "answer", TargetInvoked: r.WithSkill}, nil
	}}
	f := newFixture(t, files, exec)
	resume := func() model.Results {
		t.Helper()
		if code, err := f.run("output", "alpha", "--runs", "1", "--with-skill-only", "--judge-model", "flag-judge", "--resume", "--format", "json"); err != nil || code != 0 {
			t.Fatalf("%d %v\n%s", code, err, f.out)
		}
		return resultReport(t, f.out.Bytes())
	}

	first := resume()
	calls := exec.Calls()
	if len(calls) != 2 || calls[1].Role != harness.RoleJudge || calls[1].Model != "document-judge" || first.JudgeModel != calls[1].Model {
		t.Fatalf("reported judge model = %q, requests = %+v, want the output document's judge", first.JudgeModel, calls)
	}
	if same := resume(); same.RunID != first.RunID || len(exec.Calls()) != 2 {
		t.Fatal("unchanged judge settings did not reuse the completed run")
	}
	files["/home/u/.config/agentic/harnesses.d/codex.json"] = `{"binary":"/opt/codex"}`
	f.deps.ConfigFiles = approved(files)
	changed := resume()
	if changed.InputsDigest == first.InputsDigest || changed.RunID == first.RunID || len(exec.Calls()) != 4 {
		t.Fatal("changing the judge harness binary did not start a fresh run")
	}
}

func TestPredicateValuesDetermineTheInputsDigest(t *testing.T) {
	files := baseFiles()
	const outputFile = "plugins/core/skills/alpha/eval-output.json"
	files["/w/"+outputFile] = `{"version":1,"skill":"alpha","cases":[{"id":"one","prompt":"evaluate","gate":"required","fixtures":[{"path":"input.txt","contentFile":"fixture.txt"}],"expect":[{"kind":"session","event":"command","match":"test","min":1}]}]}`
	files["/w/plugins/core/skills/alpha/fixture.txt"] = "original fixture"
	files["/w/e/eval.json"] = `{"version":1,"instruction":"AGENTS.md","cases":[{"id":"c","prompt":"p","anchor":{"heading":"Tests"},"expect":{"present":[{"kind":"session","event":"command","match":"test","min":1}]}}]}`
	files["/w/e/AGENTS.md"] = "# R\n\n## Tests\n\nRun tests.\n"
	files["/w/flow.json"] = `{"version":1,"id":"f","agents":[{"id":"a","harness":"claude"}],"steps":[{"id":"s","prompt":"go","agent":"a","expect":[{"kind":"session","event":"command","match":"test","min":1}]}]}`
	for _, tc := range []struct{ protocol, target, file string }{
		{"output", "alpha", outputFile},
		{"instruction", "e/eval.json", "e/eval.json"},
		{"orchestration", "flow.json", "flow.json"},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			f := newFixture(t, files, selects(good))
			digest := func() string {
				t.Helper()
				if code, err := f.run(tc.protocol, tc.target, "--dry-run", "--format", "json"); err != nil || code != 0 {
					t.Fatalf("%d %v\n%s", code, err, f.out)
				}
				return resultReport(t, f.out.Bytes()).InputsDigest
			}

			original := digest()
			if got := digest(); got != original {
				t.Fatalf("reloading the same predicates changed the digest from %s to %s", original, got)
			}
			file := "/w/" + tc.file
			changed := strings.Replace(files[file], `"min":1`, `"min":2`, 1)
			if err := f.fs.WriteFile(file, []byte(changed)); err != nil {
				t.Fatal(err)
			}
			withNewMinimum := digest()
			if withNewMinimum == original {
				t.Fatal("changing the minimum did not change the digest")
			}
			if tc.protocol == "output" {
				if err := f.fs.WriteFile("/w/plugins/core/skills/alpha/fixture.txt", []byte("changed fixture")); err != nil {
					t.Fatal(err)
				}
				if got := digest(); got == withNewMinimum {
					t.Fatal("changing the fixture did not change the digest")
				}
			}
		})
	}
}

func TestBudgetStopExitsThreeAndResumeFinishes(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	code, err := f.run("trigger", "alpha", "--runs", "1", "--max-model-runs", "1")
	if err != nil || code != 3 || !strings.Contains(f.out.String(), "run again with --resume") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	code, err = f.run("trigger", "alpha", "--runs", "1", "--resume", "--format", "json")
	if err != nil || code != 0 || !strings.Contains(f.out.String(), `"pass": true`) || !strings.Contains(f.out.String(), `"resumed": 1`) {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	const costPath = "/w/.agent-eval/results/cost-history.json"
	before, err := f.fs.ReadFile(costPath)
	if err != nil {
		t.Fatal(err)
	}
	f.deps.Now = func() time.Time { return today.Add(time.Hour) }
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--resume"); err != nil || code != 0 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	after, err := f.fs.ReadFile(costPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("cost history changed after reusing a complete run: %s (%v)", after, err)
	}
	if code, err := f.run("cost"); err != nil || code != 0 || !strings.Contains(f.out.String(), "2 model runs $0.0200") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestAFailingQueryExitsOne(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(map[string]string{"load it": "none", "leave it": "none"}))
	if code, err := f.run("trigger", "alpha", "--runs", "1"); err != nil || code != 1 || !strings.Contains(f.out.String(), "FAIL") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestInfrastructureFaultExitsTwo(t *testing.T) {
	f := newFixture(t, baseFiles(), &protocoltest.Exec{Respond: func(harness.Request) (harness.Observation, error) {
		return harness.Observation{}, errors.New("claude is down")
	}})
	if code, err := f.run("trigger", "alpha", "--runs", "1"); err != nil || code != 2 || !strings.Contains(f.out.String(), "INVALID") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestUsageErrors(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	for name, args := range map[string][]string{
		"unknown skill":   {"trigger", "zeta"},
		"bad format":      {"trigger", "alpha", "--format", "xml"},
		"unknown profile": {"trigger", "alpha", "--profile", "nope"},
		"too many runs":   {"trigger", "alpha", "--runs", "9"},
		"no argument":     {"trigger"},
		"missing project": {"trigger", "alpha", "--project", "none.json"},
		"bad plugin dir":  {"trigger", "alpha", "--plugin-dir", "/missing"},
		"baseline none":   {"baseline", "compare", "/w/missing.json"},
		"cost bad file":   {"cost", "--file", "/w/bad.json"},
	} {
		f.fs.WriteFile("/w/bad.json", []byte("{}"))
		if code, err := f.run(args...); code != 2 || err == nil {
			t.Errorf("%s: %d %v", name, code, err)
		}
	}
}

func TestWithoutAProjectFileTheWorkingDirectoryIsTheCatalog(t *testing.T) {
	files := baseFiles()
	delete(files, projectFile)
	f := newFixture(t, files, selects(good))
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--plugin-dir", "plugins"); err != nil || code != 0 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if _, err := f.run("trigger", "alpha", "--runs", "1"); err == nil {
		t.Fatal("the working directory holds no plugin, so the skill is not found")
	}
}

func TestInstructionAndOrchestrationTakePaths(t *testing.T) {
	files := baseFiles()
	files["/w/e/eval.json"] = `{"version":1,"instruction":"AGENTS.md","cases":[{"id":"c","prompt":"p","anchor":{"heading":"Tests"},
	 "expect":{"present":[{"kind":"session","event":"command","match":"test"}],"absent":[{"kind":"session","event":"command","match":"test","max":0}]}}]}`
	files["/w/e/AGENTS.md"] = "# R\n\n## Tests\n\nRun tests.\n"
	files["/w/flow.json"] = `{"version":1,"id":"f","agents":[{"id":"a","harness":"claude"}],"steps":[{"id":"s","prompt":"go","agent":"a"}]}`
	exec := &protocoltest.Exec{Respond: func(r harness.Request) (harness.Observation, error) {
		obs := harness.Observation{}
		if strings.Contains(r.Instructions, "Run tests.") {
			obs.Events = []harness.Event{{Kind: harness.EventCommand, Text: "go test"}}
		}
		return obs, nil
	}}
	f := newFixture(t, files, exec)
	if code, err := f.run("instruction", "e/eval.json", "--min-lift-unused"); err == nil && code == 0 {
		t.Fatal("an unknown flag is an error")
	}
	if code, err := f.run("instruction", "e/eval.json"); err != nil || code != 0 || !strings.Contains(f.out.String(), "mean lift") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if code, err := f.run("orchestration", "flow.json"); err != nil || code != 0 || !strings.Contains(f.out.String(), "1 of 1 flow executions passed") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestRoutingTakesAnOptionalPlugin(t *testing.T) {
	files := baseFiles()
	files["/w/plugins/core/skills/beta/SKILL.md"] = "b"
	files["/w/plugins/core/skills/beta/eval-trigger.json"] = `{"version":1,"skill":"beta","queries":[{"id":"x","prompt":"load it","shouldTrigger":false,"split":"validation"}]}`
	f := newFixture(t, files, selects(map[string]string{"load it": "target"}))
	if code, err := f.run("routing", "--runs", "1"); err != nil || code != 0 || !strings.Contains(f.out.String(), "1 of 1 scenarios") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if _, err := f.run("routing", "nope"); err == nil {
		t.Fatal("unknown plugin")
	}
}

func TestRoutingResumeUsesTheEffectiveBudget(t *testing.T) {
	files := baseFiles()
	files["/w/plugins/core/skills/beta/SKILL.md"] = "b"
	files["/w/plugins/core/skills/beta/eval-trigger.json"] = `{"version":1,"skill":"beta","queries":[{"id":"x","prompt":"load it","shouldTrigger":false,"split":"validation"}]}`
	f := newFixture(t, files, selects(map[string]string{"load it": "target"}))

	for _, args := range [][]string{
		{"routing", "--runs", "1"},
		{"routing", "--runs", "1", "--run-budget-usd", "0.05", "--resume"},
		{"routing", "--runs", "1", "--run-budget-usd", "0.8", "--resume"},
	} {
		if code, err := f.run(args...); err != nil || code != 0 {
			t.Fatalf("%v: %d %v\n%s", args, code, err, f.out)
		}
	}
	calls := f.exec.Calls()
	if len(calls) != 2 || calls[0].Caps.BudgetUSD != 0.05 || calls[1].Caps.BudgetUSD != 0.8 {
		t.Fatalf("want two calls with different budgets, got %+v", calls)
	}
}

func TestMigrateConvertsSkillsBelowAPath(t *testing.T) {
	files := map[string]string{
		"/w/plugins/core/skills/alpha/SKILL.md":          "a",
		"/w/plugins/core/skills/alpha/eval-queries.json": `[{"query":"q","should_trigger":true,"split":"train","rationale":"r"}]`,
		"/w/plugins/core/skills/beta/SKILL.md":           "b",
		"/w/plugins/core/skills/beta/evals.json":         `{"skill_name":"beta","evals":[{"id":1,"prompt":"p","assertions":["a"]}]}`,
	}
	f := newFixture(t, files, selects(nil))
	if code, err := f.run("migrate", "plugins", "--remove-legacy"); err != nil || code != 0 ||
		!strings.Contains(f.out.String(), "2 documents written") || !strings.Contains(f.out.String(), "removed /w/plugins/core/skills/beta/evals.json") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if ok, _ := fs.Exists(f.fs, "/w/plugins/core/skills/alpha/eval-trigger.json"); !ok {
		t.Fatal("trigger document written")
	}
	if _, err := f.run("migrate", "/w/missing"); err == nil {
		t.Fatal("missing path")
	}
	f.fs.WriteFile("/w/plugins/core/skills/gamma/SKILL.md", []byte("g"))
	f.fs.WriteFile("/w/plugins/core/skills/gamma/evals.json", []byte("["))
	if _, err := f.run("migrate", "plugins"); err == nil {
		t.Fatal("a malformed legacy file is an error")
	}
}

func TestCompletionAndVersion(t *testing.T) {
	f := newFixture(t, nil, selects(nil))
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		if code, err := f.run("completion", shell); err != nil || code != 0 || f.out.Len() == 0 {
			t.Errorf("%s: %d %v", shell, code, err)
		}
	}
	if _, err := f.run("completion", "tcsh"); err == nil {
		t.Fatal("unknown shell")
	}
	if _, err := f.run("--version"); err != nil || !strings.Contains(f.out.String(), "dev") {
		t.Fatalf("%v %s", err, f.out)
	}
}

func TestBaselineRecordNeedsACompleteRun(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	_, _ = f.run("trigger", "alpha", "--runs", "1", "--max-model-runs", "1")
	entries, _ := f.fs.ReadDir("/w/.agent-eval/results")
	var results string
	for _, e := range entries {
		if e.IsDir {
			results = "/w/.agent-eval/results/" + e.Name + "/results.json"
		}
	}
	if _, err := f.run("baseline", "record", results); err == nil || !strings.Contains(err.Error(), "only a complete run") {
		t.Fatalf("%v", err)
	}
	if _, err := f.run("baseline", "compare", results); err == nil || !strings.Contains(err.Error(), "only a complete run") {
		t.Fatalf("%v", err)
	}
}

func TestExitErrorNamesItsStatus(t *testing.T) {
	if got := (cmd.ExitError{Code: 3}).Error(); got != "exit status 3" {
		t.Fatal(got)
	}
}

func TestBaselineCompareNeedsARecordedBaseline(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	_, _ = f.run("trigger", "alpha", "--runs", "1")
	entries, _ := f.fs.ReadDir("/w/.agent-eval/results")
	for _, e := range entries {
		if e.IsDir {
			_, err := f.run("baseline", "compare", "/w/.agent-eval/results/"+e.Name+"/results.json")
			if err == nil || !strings.Contains(err.Error(), "baseline record first") {
				t.Fatalf("%v", err)
			}
		}
	}
}

func TestMigrateDoesNotSearchBelowTheWalkDepth(t *testing.T) {
	deep := "/w/a/b/c/d/e/f/g/skills/x/SKILL.md"
	f := newFixture(t, map[string]string{deep: "x", "/w/a/b/c/d/e/f/g/skills/x/evals.json": `{"skill_name":"x","evals":[{"id":1,"prompt":"p","assertions":["a"]}]}`}, selects(nil))
	if code, err := f.run("migrate", "a"); err != nil || code != 0 || !strings.Contains(f.out.String(), "0 documents written") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestAnUnreadableProjectFileIsAUsageError(t *testing.T) {
	files := baseFiles()
	files[projectFile] = `{"version":1,"eval":{"profiles":3}}`
	f := newFixture(t, files, selects(good))
	if code, err := f.run("trigger", "alpha"); code != 2 || err == nil {
		t.Fatalf("%d %v", code, err)
	}
}

// modelless is a project whose profile names no model.
func modelless() map[string]string {
	files := baseFiles()
	files[projectFile] = `{"version":1,"eval":{"pluginDirs":["plugins"],"defaultProfile":"ci","profiles":{"ci":{"harness":"claude"}}}}`
	return files
}

func TestARunWithoutAModelLeavesTheChoiceToTheHarnessAndRecordsThat(t *testing.T) {
	f := newFixture(t, modelless(), selects(good))

	code, err := f.run("trigger", "alpha", "--runs", "1")

	if err != nil || code != 0 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	for _, call := range f.exec.Calls() {
		if call.Model != "" {
			t.Errorf("the request names the model %q, want none so the harness uses its default", call.Model)
		}
	}
	if !strings.Contains(f.out.String(), "model: harness default, judge model: harness default") {
		t.Errorf("the report does not name the harness default:\n%s", f.out)
	}
	entries, _ := f.fs.ReadDir("/w/.agent-eval/results")
	for _, e := range entries {
		if !e.IsDir {
			continue
		}
		data, err := f.fs.ReadFile("/w/.agent-eval/results/" + e.Name + "/results.json")
		if err != nil || !strings.Contains(string(data), `"model": "harness default"`) || !strings.Contains(string(data), `"judgeModel": "harness default"`) {
			t.Errorf("results = %s, %v, want the harness default recorded", data, err)
		}
	}
	cost, err := f.fs.ReadFile("/w/.agent-eval/results/cost-history.json")
	if err != nil || !strings.Contains(string(cost), `"model": "harness default"`) {
		t.Errorf("cost history = %s, %v, want the harness default recorded", cost, err)
	}
}

func TestADryRunNamesTheModelsItWouldUse(t *testing.T) {
	f := newFixture(t, modelless(), selects(good))
	if code, err := f.run("trigger", "alpha", "--dry-run"); err != nil || code != 0 || !strings.Contains(f.out.String(), "model: harness default, judge model: harness default") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}

	f = newFixture(t, modelless(), selects(good))
	f.deps.Env = map[string]string{"CLAUDE_MODEL": "chosen", "JUDGE_MODEL": "judge-chosen"}
	if code, err := f.run("trigger", "alpha", "--dry-run", "--format", "json"); err != nil || code != 0 || !strings.Contains(f.out.String(), `"model": "chosen"`) || !strings.Contains(f.out.String(), `"judgeModel": "judge-chosen"`) {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestAnUnapprovedProjectFileFailsClosedAndTheFlagApprovesIt(t *testing.T) {
	files := baseFiles()
	f := newFixture(t, files, selects(good))
	f.deps.ConfigFiles = configtest.NewFiles(files)
	digest := layer.Digest([]byte(project))
	if _, err := f.run("trigger", "alpha", "--runs", "1"); err == nil || !strings.Contains(err.Error(), "--approve-config-digest "+digest) {
		t.Fatalf("an unapproved project file must stop the run: %v", err)
	}
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--approve-config-digest", digest); err != nil || code != 0 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--dry-run"); err != nil || code != 0 {
		t.Fatalf("the approval is kept: %d %v", code, err)
	}
}

func claudeFacts(t *testing.T, catalog agents.Catalog) *types.AgentConfig {
	t.Helper()
	agent, err := catalog.Get(types.AgentClaude)
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

func TestTheHarnessOverridesOfEveryLayerApply(t *testing.T) {
	files := baseFiles()
	files["/home/u/.config/agentic/harnesses.d/claude.json"] = `{"binary":"/home/u/bin/claude","sandboxArgs":["--user"]}`
	files["/etc/agentic/harnesses.d/claude.json"] = `{"binary":"/opt/claude"}`
	f := newFixture(t, files, selects(good))
	f.deps.Places = configtest.Places{Managed: "/etc/agentic", User: "/home/u/.config/agentic", State: stateDir, Wd: "/w"}
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--dry-run"); err != nil || code != 0 {
		t.Fatalf("%d %v", code, err)
	}
	if got := claudeFacts(t, f.facts); got.Binary != "/opt/claude" || len(got.SandboxArgs) != 1 || got.SandboxArgs[0] != "--user" {
		t.Errorf("the managed override wins and the user override keeps the rest: %+v", got)
	}
}

func TestAnInvalidHarnessOverrideVoidsTheRun(t *testing.T) {
	files := baseFiles()
	files["/home/u/.config/agentic/harnesses.d/claude.json"] = `{"argv":["claude"]}`
	f := newFixture(t, files, selects(good))
	if _, err := f.run("trigger", "alpha", "--runs", "1"); err == nil || !strings.Contains(err.Error(), "harness override /home/u/.config/agentic/harnesses.d/claude.json") {
		t.Fatalf("an override outside the schema must stop the run: %v", err)
	}
	if len(f.exec.Calls()) != 0 {
		t.Error("the run started a model")
	}
}

func TestAProjectHarnessOverrideNeedsItsOwnApproval(t *testing.T) {
	const override = `{"binary":"./tools/claude"}`
	files := baseFiles()
	files["/w/harnesses.d/claude.json"] = override
	f := newFixture(t, files, selects(good))
	digest := layer.Digest([]byte(override))
	if _, err := f.run("trigger", "alpha", "--runs", "1"); !errors.Is(err, trust.ErrNotApproved) || !strings.Contains(err.Error(), "--approve-config-digest "+digest) {
		t.Fatalf("an unapproved project override must stop the run: %v", err)
	}
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--dry-run", "--approve-config-digest", digest); err != nil || code != 0 {
		t.Fatalf("%d %v", code, err)
	}
	if got := claudeFacts(t, f.facts); got.Binary != "./tools/claude" {
		t.Errorf("the approved override applies: %+v", got)
	}
}

func TestAnEngineFaultVoidsTheRun(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	f.deps.Engine = func(agents.Catalog, model.Sandbox) (harness.Executor, *predicate.Registry, error) {
		return nil, nil, errors.New("no leaf")
	}
	if _, err := f.run("trigger", "alpha", "--runs", "1"); err == nil || err.Error() != "no leaf" {
		t.Fatalf("run error = %v, want the engine fault", err)
	}
}

func TestTheBudgetsMergeTheLayersAndTheFlags(t *testing.T) {
	files := baseFiles()
	files["/home/u/.config/agentic/agentic.json"] = `{"version":1,"eval":{"budgets":{"maxModelRuns":1}}}`
	f := newFixture(t, files, selects(good))
	if code, err := f.run("trigger", "alpha", "--runs", "1"); err != nil || code != 3 {
		t.Fatalf("the user cap of one run stops the run: %d %v", code, err)
	}
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--max-model-runs", "2", "--max-cost-usd", "0.5"); err != nil || code != 0 {
		t.Fatalf("a flag sets the limit: %d %v\n%s", code, err, f.out)
	}
	files["/etc/agentic/agentic.json"] = `{"version":1,"eval":{"budgets":{"maxModelRuns":1}}}`
	f = newFixture(t, files, selects(good))
	f.deps.Places = configtest.Places{Managed: "/etc/agentic", User: "/home/u/.config/agentic", State: stateDir, Wd: "/w"}
	if _, err := f.run("trigger", "alpha", "--max-model-runs", "2"); err == nil || !strings.Contains(err.Error(), "maxModelRuns") {
		t.Fatalf("a flag above the managed cap is an error: %v", err)
	}
}

func TestPluginDirsResolveAgainstTheFileThatSetThem(t *testing.T) {
	files := map[string]string{"/w/sub/agentic.json": `{"version":1,"eval":{"pluginDirs":["plugins"],"profiles":{}}}`}
	for name, content := range baseFiles() {
		if rest, ok := strings.CutPrefix(name, "/w/plugins/"); ok {
			files["/w/sub/plugins/"+rest] = content
		}
	}
	f := newFixture(t, files, selects(good))
	f.deps.ConfigFiles = approvedAt(files, "/w/sub/agentic.json")
	if code, err := f.run("trigger", "alpha", "--runs", "1", "--project", "sub/agentic.json"); err != nil || code != 0 {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
}

func TestADefaultProfileThatNamesNoProfileIsAUsageError(t *testing.T) {
	files := baseFiles()
	files[projectFile] = `{"version":1,"eval":{"defaultProfile":"none","profiles":{}}}`
	f := newFixture(t, files, selects(good))
	if _, err := f.run("trigger", "alpha"); err == nil || !strings.Contains(err.Error(), "defaultProfile none names no profile") {
		t.Fatalf("err = %v", err)
	}
}

func TestConfigShow(t *testing.T) {
	f := newFixture(t, baseFiles(), selects(good))
	if code, err := f.run("config", "show"); err != nil || code != 0 || !strings.Contains(f.out.String(), "\"defaultProfile\": \"ci\"") || !strings.Contains(f.out.String(), "\"maxModelRuns\": 24") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	if code, err := f.run("config", "show", "--sources"); err != nil || code != 0 ||
		!strings.Contains(f.out.String(), "eval.defaultProfile = \"ci\"  (project /w/agentic.json)") ||
		!strings.Contains(f.out.String(), "eval.budgets.maxCostUsd = 2  (default)") {
		t.Fatalf("%d %v\n%s", code, err, f.out)
	}
	f.deps.ConfigFiles = configtest.NewFiles(baseFiles())
	if _, err := f.run("config", "show"); err == nil || !strings.Contains(err.Error(), "approve-config-digest") {
		t.Fatalf("an unapproved project file is not shown: %v", err)
	}
}

// approvedAt holds the files and a ledger that approves the file at path.
func approvedAt(files map[string]string, path string) *configtest.Files {
	config := map[string]string{stateDir + "/trust.json": `{"version":1,"approvals":[{"digest":"` + layer.Digest([]byte(files[path])) + `","path":"` + path + `"}]}`}
	for name, content := range files {
		config[name] = content
	}
	return configtest.NewFiles(config)
}
