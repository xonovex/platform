---
type: Workflow Critique
schema: workflow/critique/1
title: Viewer plan, round two
description: Independent red-team, pre-mortem and falsify review of the revised viewer plan; the most serious findings are that neither schema checker supports the if/then rules the required keys need, that the parity criterion asks for equality where the library reports a subset, and that no integration test runs in CI.
generated: {by: critiquing-plan/7.0.0, at: 2026-11-25T23:53:35Z}
plan: plan
lenses:
  - red-team
  - pre-mortem
  - falsify
blind: true
sources:
  - id: round-one
    resource: /critiques/viewer-plan-round-one-phue.md
    title: Viewer plan, round one
  - id: library-agents
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/AGENTS.md
    title: shared-workflow-go instructions
  - id: registry
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/schema/registry.go
    title: Schema registry of the library
  - id: plan-bundle
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/scripts/plan-bundle.py
    title: Reference validator
  - id: ci
    resource: xonovex-platform@d9fe8af9:.github/workflows/ci.yml
    title: CI workflow
  - id: library-moon
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/moon.yml
    title: shared-workflow-go tasks
  - id: parity-test
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/internal/parity/parity_integration_test.go
    title: Parity suite
  - id: tree-hash
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/references/tree-hash.md
    title: Tree hash of a worktree
  - id: gitattributes
    resource: xonovex-platform@d9fe8af9:.gitattributes
    title: Git attributes
  - id: progress-go
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/progress/progress.go
    title: Progress of a work item
  - id: verdict-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/assets/schemas/verdict.schema.json
    title: Verdict schema
  - id: workflow-plugin
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/plugin.json
    title: Workflow plugin manifest
  - id: integrations-plugin
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-integrations/plugin.json
    title: Integrations plugin manifest
  - id: agent-eval
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-eval-go/README.md
    title: agent-eval README
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
  - id: worktree-and-branch
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/implementing-work-item/references/worktree-and-branch.md
    title: Worktree and branch of a work item
  - id: notes-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/implementing-work-item/assets/schemas/implementation-notes.schema.json
    title: Implementation notes schema
  - id: flake
    resource: xonovex-platform@d9fe8af9:flake.nix
    title: Root flake
  - id: research-file
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/researching-change/references/research-file.md
    title: Research file reference
  - id: close-out-template
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-package/assets/templates/close-out.md
    title: Close-out template
findings:
  - id: f1
    title: Fixture bundles invalid today
    severity: high
    confidence: confirmed
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: '"Every bundle in this repository validates" fails before any work: 40 of the 75 evaluation fixture bundles fail the reference validator today, most because they leave out the generated `index.md` and `log.md` on purpose and one because an all-digit `worktree_hash` reads as a YAML integer; fixing them changes the evaluation inputs, exempting them breaks the wording.'
    evidence: "`packages/runtime/plugin/plugin-workflow/skills/validating-work-item/evals/files/a-rerun-replaces-the-verdict/plans/shop-retry` and `packages/runtime/plugin/plugin-workflow/skills/revising-plan/evals/files/nothing-waiting-stops/plans/retry-policy`, both run by the reviewer."
    direction: "Define the kinds of bundle (real, valid fixture, deliberately invalid fixture), state which must validate, and change a fixture only together with a new baseline."
  - id: f2
    title: "Parity criterion asks for equality, the design allows a subset"
    severity: high
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Success criteria"
    failure_mode: '"The validator and the library report the same findings on every fixture" cannot pass, because the library leaves the check of the generated files to the writer and its YAML syntax messages differ by design.'
    evidence: the library rules and the parity suite.
    direction: "State the parity relation with its named exceptions, or record a decision that moves the generated-file check into the library."
  - id: f3
    title: A tree check writes into the object store
    severity: high
    confidence: confirmed
    pass: first
    review: refuted
    section: "# Objective"
    failure_mode: 'The skills'' hash method writes blob and tree objects and LFS objects, so a git check fails "leaves the repository''s files unchanged"; a pure Go hash writes nothing but differs from git for LFS files, normalized line endings, executable bits and symlinks; the objective and the criterion disagree about writes.'
    evidence: the routine and the attributes.
    direction: "Record the check method, add a criterion that the viewer's hash equals the skills' on LFS and normalized files, and make the objective and the criterion agree."
  - id: f4
    title: '"Integration tests in CI" do not run in CI'
    severity: high
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Success criteria"
    failure_mode: "Four criteria name integration tests in CI, but the only CI job runs `:ci-check` on ubuntu and no workflow runs `ci-integration` or `go-test-integration`; the scope adds only a macOS job."
    evidence: the CI job and the integration tasks.
    direction: "Put a Linux job that runs the named integration targets in scope beside the macOS job, with its targets and trigger."
  - id: f5
    title: "`status` cannot keep its output and also stop calling self-checks proven"
    severity: high
    confidence: confirmed
    pass: first
    review: refuted
    section: "# Objective"
    failure_mode: "`status` prints the stage from `progress.Item.Stage()`, which ignores the verdict source and hash; fixing it changes `status`, leaving it makes `status` and the viewer disagree, and one chosen golden fixture can pass while the behavior changes."
    evidence: the stage function and the verdict schema.
    direction: "Decide whether proof is beside the stage or replaces it, and write the golden criterion over named fixtures with self-check, failing and stale verdicts."
  - id: f6
    title: "Bundles outside this repository fail after the release, with no way back"
    severity: high
    confidence: likely
    pass: first
    review: changed
    section: "# Scope"
    failure_mode: "Required keys make every bundle in progress elsewhere invalid after an update, `status` exits 1, and the plan has no migration, version bump or rollback, nor the case of a newer plugin with an older CLI."
    evidence: the scope line on required keys; the verdict schema constant and the plugin version.
    direction: "Bump the versions with a reader for the earlier one, or ship a migration command, and add the release order and a recovery step."
  - id: f7
    title: Bundle content is rendered in a page that holds a session
    severity: high
    confidence: confirmed
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: "Agent-written Markdown can carry raw HTML, `javascript:` links, inline SVG and links or symlinks outside the bundle; the criteria cover only the token and the Host header, and a server bound to `0.0.0.0` passes them."
    evidence: "the plan's security criterion; the free-form worktree path."
    direction: "Add criteria for sanitized rendering with a Content Security Policy, files served only from inside the bundle, a loopback listener and a token that never appears on a command line."
  - id: f8
    title: "Evaluation baselines have no time, owner or budget"
    severity: medium
    confidence: confirmed
    pass: first
    review: changed
    section: Dependencies (missing)
    failure_mode: "Evaluations are paid runs with caps, and the plan does not say when the baseline is recorded, which model runs it or who approves the cost; a late baseline or changed fixtures make the comparison meaningless."
    evidence: the baseline and cost options.
    direction: "Make recording the baselines the first step, with an owner, a model and an approved budget, and keep the fixtures unchanged until then."
  - id: f9
    title: Moving the git method to using-git needs a dependency between plugins
    severity: medium
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Scope"
    failure_mode: "using-git is in `xonovex-core`, `xonovex-workflow` declares no dependency while other plugins do, so a user with only the workflow plugin has operations with no method, and evaluations may run without using-git."
    evidence: the two manifests.
    direction: "Put the plugin dependency or a fallback in scope, and say how the evaluations load the method skill."
  - id: f10
    title: '"Another technology needs only a version-control skill" is not true for agent-cli and the schemas'
    severity: medium
    confidence: likely
    pass: first
    review: confirmed
    section: "# Objective"
    failure_mode: "The viewer's tree check is an agent-cli adapter, so a new technology needs Go code and a CLI release; the verdict schema accepts only git-style hex hashes and the close-out sources embed `tree-<hash>`."
    evidence: the verdict schema and the close-out template.
    direction: "Narrow the objective to the skills, or say how the viewer handles a method it does not know."
  - id: f11
    title: A typed family roadmap and family graphs break the current layout rule
    severity: medium
    confidence: confirmed
    pass: first
    review: refuted
    section: "# Scope"
    failure_mode: "A bundle knows nothing of its family and never links another by a relation key, so edges between bundles need a new cross-bundle rule in both validators and parity, and the plan does not say what an invalid roadmap does to the family."
    evidence: "the layout rule and the validator's family handling."
    direction: "Link a decision on cross-bundle references and on an invalid roadmap or member, with a parity case for each."
  - id: f12
    title: '"Last valid state" has no limit and does not mean "consistent"'
    severity: medium
    confidence: likely
    pass: first
    review: changed
    section: "# Objective"
    failure_mode: "An invalid bundle stays on screen with no sign of age, a bundle invalid at start has nothing to show, a multi-file revision can be valid but half done between two writes, and one invalid family member may freeze the others."
    evidence: the plan objective; the library rules.
    direction: "Add criteria for showing the findings and the age of the shown state, per-bundle staleness in a family and a page for a bundle invalid at start."
  - id: f13
    title: The latency criterion leaves out known failure cases of file watching
    severity: medium
    confidence: possible
    pass: first
    review: changed
    section: "# Differences between variants"
    failure_mode: "inotify does not follow new subdirectories and hits its watch limit, kqueue on macOS takes one descriptor per file against a default limit of 256, atomic renames need directory watches, and a full revalidation of twenty bundles may exceed two seconds on shared runners."
    evidence: "the plan's change-detection row."
    direction: "Add cases for a new directory, a rename write and many files, say how a missed event is detected and whether revalidation is incremental."
  - id: f14
    title: Windows and Intel macOS ship without proof
    severity: medium
    confidence: confirmed
    pass: first
    review: changed
    section: "# Differences between variants"
    failure_mode: "agent-cli ships win32-x64 and darwin-x64 binaries, Windows gets only polling unit tests and the macOS job covers one architecture, while the Nix shell supports neither Windows nor x86_64-darwin."
    evidence: the platform packages and the flake.
    direction: "State the decided support on Windows and darwin-x64 with an owner, and the latency target on Windows."
  - id: f15
    title: An accessibility check in the Nix shell needs a browser that nixpkgs builds only for Linux
    severity: medium
    confidence: likely
    pass: first
    review: changed
    section: "# Scope"
    failure_mode: "axe-core needs a headless browser, the flake also builds a shell for aarch64-darwin, and Chromium in nixpkgs is Linux only, so an unconditional browser breaks the macOS shell and the macOS CI job."
    evidence: "the flake's systems."
    direction: "Name the browser provider for each system, and run the accessibility check only on Linux."
  - id: f16
    title: 'A "changed" verdict can be shown as proven before anyone requests a check'
    severity: medium
    confidence: possible
    pass: first
    review: refuted
    section: "# Success criteria"
    failure_mode: "Checks run only on request, so the unchecked state is undefined, and a removed worktree, a worktree on another machine or an arbitrary recorded path are not covered."
    evidence: the recorded worktree path.
    direction: "Define not checked, worktree missing and outside this machine, and test that none shows as proven."
  - id: f17
    title: The repository check on commands has no defined scope
    severity: low
    confidence: confirmed
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: "Git commands appear in references, templates, `sources.json`, evaluation prompts and fixtures, so a pattern check either fails on them or exempts them undefined, and misses other tools."
    evidence: "`packages/runtime/plugin/plugin-workflow/skills/recording-handoff/evals/files/entry-step-stops-on-missing-precondition/git-state.txt` and `packages/runtime/plugin/plugin-workflow/skills/validating-work-item/sources.json` line 73."
    direction: Name the files the check reads and the files it exempts.
  - id: f18
    title: Text-derived data is outside the parity guarantee
    severity: low
    confidence: likely
    pass: first
    review: changed
    section: "# Objective"
    failure_mode: "Body outlines and FIXME markers come from body text, and Python and Go Markdown parsers differ, so the viewer counts what the validator does not enforce."
    evidence: the scope lines on the FIXME rule and body outlines.
    direction: 'Put these derivations under parity cases, or remove them from the "enforced alike" claim.'
  - id: f19
    title: "The plan has no Work, Dependencies, Sequence or Decisions sections"
    severity: medium
    confidence: confirmed
    pass: first
    review: changed
    section: whole plan
    failure_mode: "Broad scope lines, one team, no order, no waiting items and one decision cited by title leave the token scheme, hash method, family reference form, schema versioning and browser unrecorded, and the old plugin keeps writing this change's bundle during the work."
    evidence: 'the plan''s "Decided by" column and its first success criterion.'
    direction: "Add the work outline with order, owners and decisions by concept ID, and state which plugin version writes this bundle during development."
  - id: f20
    title: A human review is placed in a close-out written by an agent
    severity: low
    confidence: likely
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: "validating-work-package writes the close-out in a fresh read-only context, so it cannot perform or attest a human review, and the plan names no reviewer or date."
    evidence: "the plan's accessibility criterion."
    direction: "Name the reviewer, the date and the record the close-out cites."
  - id: f21
    title: "Both schema checkers reject `if`/`then`"
    severity: high
    confidence: confirmed
    pass: second
    section: "# Scope"
    failure_mode: 'Decision required-keys-5xmk relies on `if`/`then`, but both checkers accept a fixed keyword list without them and report "unsupported schema keyword", so the schemas fail to load, `status` stops on every bundle between the skill change and the library port, and the premise of decision schema-contract-check-bmnf that an older CLI works with newer schemas is false for a new keyword.'
    evidence: "the library's keyword list and the validator's keyword check, confirmed by the lead; decisions required-keys-5xmk and schema-contract-check-bmnf."
    direction: "Add `if`/`then` to both checkers with parity cases, delivered with the schemas, and correct the premise of decision schema-contract-check-bmnf."
  - id: f22
    title: '"A 200 page for every concept" cannot pass on fixtures that are broken on purpose'
    severity: medium
    confidence: confirmed
    pass: second
    section: "# Success criteria"
    failure_mode: "work/viewer-pages-uakt c1 asks a page for every concept of every bundle, work/typed-bundle-keys-tx6x c3 keeps broken fixtures broken, and decision invalid-bundle-mlma shows only findings for a bundle never valid, so c1 fails on those fixtures."
    evidence: "work/viewer-pages-uakt c1, work/typed-bundle-keys-tx6x c3, decision invalid-bundle-mlma, the shop-retry fixture of validating-work-item."
    direction: Limit c1 to valid bundles and add a criterion for the findings page of an invalid bundle.
  - id: f23
    title: The work split separates a validator rule from its library port
    severity: medium
    confidence: confirmed
    pass: second
    section: Work
    failure_mode: "The library rule ports a validator rule in the same change with a parity case, but work/typed-bundle-keys-tx6x changes the validator and work/library-parity-tz4d ports it later, so parity and the library disagree in between."
    evidence: the library rules; work/typed-bundle-keys-tx6x c2 and the depends_on of work/library-parity-tz4d.
    direction: Deliver the validator rules and their library port as one item or one commit.
  - id: f24
    title: "Two current decisions contradict each other on `answers`"
    severity: medium
    confidence: confirmed
    pass: second
    section: Consistency
    failure_mode: "Decision answers-key-t2vh requires `answers` on every decision, while the current decision required-key-set-aqb3 requires it only when a decision answers a question, and work/typed-bundle-keys-tx6x c1 checks against the latter."
    evidence: decisions answers-key-t2vh and required-key-set-aqb3; work/typed-bundle-keys-tx6x c1.
    direction: Supersede required-key-set-aqb3 with a decision that states the rule of answers-key-t2vh.
  - id: f25
    title: "The premise of delivered proof does not hold with this repository's merge style"
    severity: medium
    confidence: likely
    pass: second
    section: "# Objective"
    failure_mode: "Decision delivered-proof-vkm6 expects a merge or rebase to keep a commit with the verified tree, but `origin/main` has no merge commits, so changes land as new commits whose tree equals the verified tree only when `main` did not move, and most delivered items show not provable."
    evidence: "decision delivered-proof-vkm6; work/tree-check-port-3txn c4; `git log --merges origin/main` returns nothing, checked by the lead."
    direction: "Decide what proves delivered work in a repository that lands changes as new commits, and test a rebase onto a moved `main`."
  - id: f26
    title: The session cookie is not tied to its port
    severity: medium
    confidence: likely
    pass: second
    section: "# Success criteria"
    failure_mode: "Cookies are not isolated by port, so every service on 127.0.0.1 receives the viewer's cookie and can replay it, `SameSite=Strict` treats other local ports as the same site, and two instances with one cookie name overwrite each other's session."
    evidence: decision guarded-local-server-5lls; work/workflow-serve-t6to c2.
    direction: "Bind the session to the instance, for example a cookie name that holds the port and a value checked against the instance, and test two instances."
  - id: f27
    title: Current decisions cite superseded decisions
    severity: low
    confidence: confirmed
    pass: second
    section: Consistency
    failure_mode: "Decision typed-facts-rule-loqf names fixme-notes-ft52 as the exception, vcs-neutral-workflow-4lqm cites tree-check-pcma, isolated-tree-check-jwsu, change-detection-pwxh and invalid-bundle-mlma depend on web-delivery-gj26, and required-keys-5xmk depends on typed-facts-23x3, so a reader follows stale rules."
    evidence: the six decisions named.
    direction: Point each reference at the current decision.
  - id: f28
    title: The FIXME rule drifted when it was copied
    severity: low
    confidence: confirmed
    pass: second
    section: Consistency
    failure_mode: 'Decision fixme-marker-6vcd counts a line only when it starts with `FIXME:`, but work/library-derivations-grhm c6 says "starts with FIXME", so the Go and skill rules can count different notes.'
    evidence: decision fixme-marker-6vcd; work/library-derivations-grhm c6.
    direction: Link the decision in c6 instead of restating the rule.
  - id: f29
    title: Two research keys with nearly the same name mean different things
    severity: low
    confidence: confirmed
    pass: second
    section: "# Scope"
    failure_mode: "The new `corrections` key sits beside the existing `corrects` key and the `# Corrections` section, and writers will mix them up."
    evidence: the research file reference; decision research-corrections-2675.
    direction: "Name the new key so it cannot be mistaken for `corrects`, such as `page_corrections`."
  - id: f30
    title: A family fixture and a family evaluation are named as proof but do not exist
    severity: medium
    confidence: confirmed
    pass: second
    section: Work
    failure_mode: "No fixture holds a `roadmap.md` and recording-handoff has no evaluation case that starts a change in a family, yet work/typed-roadmap-okbb c2 runs one and c4 compares it with a baseline that cannot include it, and parity and the family pages need a fixture family no item owns."
    evidence: work/typed-roadmap-okbb c2 and c4; work/library-parity-tz4d c1; the recording-handoff evaluation fixtures.
    direction: "Give one item the fixture family and the evaluation case, and say how a new case is judged without a baseline."
  - id: f31
    title: "Diagrams served as files run in the viewer's origin"
    severity: medium
    confidence: possible
    pass: second
    section: "# Success criteria"
    failure_mode: "An image tag stops a script, but a direct request for the SVG runs its scripts in the viewer's origin with the session cookie, and the policy is tested only on pages; a checkout without LFS also serves pointer text as broken images."
    evidence: work/viewer-pages-uakt c2; decision representation-rnat; the attributes.
    direction: "Set the restrictive policy and `Content-Disposition` on image responses too, and test a direct request for an SVG."
  - id: f32
    title: "The plan's latency criterion is not traced to a CI job in the work"
    severity: low
    confidence: confirmed
    pass: second
    section: "# Success criteria"
    failure_mode: "work/workflow-serve-t6to c3 tests the bound with no platform or job and work/change-detection-wga3 c1 measures only the adapter, so no work criterion carries the plan's criterion."
    evidence: work/workflow-serve-t6to c3; work/change-detection-wga3 c1.
    direction: Name the platforms and CI jobs in work/workflow-serve-t6to c3.
  - id: f33
    title: The key migration is not reversible as a step
    severity: low
    confidence: likely
    pass: second
    section: Sequence and recovery
    failure_mode: "Decision key-migration-j3ja edits frozen files in one commit, and a later revision of the schemas would need a second exception no decision allows."
    evidence: decision key-migration-j3ja.
    direction: "State the way back: revert the commit whole, or let the exception cover a follow-up migration within this change."
---

# First pass, blind

The reviewer received only the revised plan without its generated block, the default review criteria and three lenses, read the repository outside `plans/` and ran the reference validator read-only on the 75 evaluation fixture bundles. It did not name the lens behind each finding.

1. Fixture bundles invalid today
   - Severity: high
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: "Every bundle in this repository validates" fails before any work: 40 of the 75 evaluation fixture bundles fail the reference validator today, most because they leave out the generated `index.md` and `log.md` on purpose and one because an all-digit `worktree_hash` reads as a YAML integer; fixing them changes the evaluation inputs, exempting them breaks the wording.
   - Evidence: `packages/runtime/plugin/plugin-workflow/skills/validating-work-item/evals/files/a-rerun-replaces-the-verdict/plans/shop-retry` and `packages/runtime/plugin/plugin-workflow/skills/revising-plan/evals/files/nothing-waiting-stops/plans/retry-policy`, both run by the reviewer.
   - Direction: Define the kinds of bundle (real, valid fixture, deliberately invalid fixture), state which must validate, and change a fixture only together with a new baseline.
2. Parity criterion asks for equality, the design allows a subset
   - Severity: high
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: "The validator and the library report the same findings on every fixture" cannot pass, because the library leaves the check of the generated files to the writer and its YAML syntax messages differ by design.
   - Evidence: the library rules and the parity suite.[^library-agents][^parity-test]
   - Direction: State the parity relation with its named exceptions, or record a decision that moves the generated-file check into the library.
3. A tree check writes into the object store
   - Severity: high
   - Confidence: confirmed
   - Section: `# Objective`
   - Failure mode: The skills' hash method writes blob and tree objects and LFS objects, so a git check fails "leaves the repository's files unchanged"; a pure Go hash writes nothing but differs from git for LFS files, normalized line endings, executable bits and symlinks; the objective and the criterion disagree about writes.
   - Evidence: the routine and the attributes.[^tree-hash][^gitattributes]
   - Direction: Record the check method, add a criterion that the viewer's hash equals the skills' on LFS and normalized files, and make the objective and the criterion agree.
4. "Integration tests in CI" do not run in CI
   - Severity: high
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: Four criteria name integration tests in CI, but the only CI job runs `:ci-check` on ubuntu and no workflow runs `ci-integration` or `go-test-integration`; the scope adds only a macOS job.
   - Evidence: the CI job and the integration tasks.[^ci][^library-moon]
   - Direction: Put a Linux job that runs the named integration targets in scope beside the macOS job, with its targets and trigger.
5. `status` cannot keep its output and also stop calling self-checks proven
   - Severity: high
   - Confidence: confirmed
   - Section: `# Objective`
   - Failure mode: `status` prints the stage from `progress.Item.Stage()`, which ignores the verdict source and hash; fixing it changes `status`, leaving it makes `status` and the viewer disagree, and one chosen golden fixture can pass while the behavior changes.
   - Evidence: the stage function and the verdict schema.[^progress-go][^verdict-schema]
   - Direction: Decide whether proof is beside the stage or replaces it, and write the golden criterion over named fixtures with self-check, failing and stale verdicts.
6. Bundles outside this repository fail after the release, with no way back
   - Severity: high
   - Confidence: likely
   - Section: `# Scope`
   - Failure mode: Required keys make every bundle in progress elsewhere invalid after an update, `status` exits 1, and the plan has no migration, version bump or rollback, nor the case of a newer plugin with an older CLI.
   - Evidence: the scope line on required keys; the verdict schema constant and the plugin version.[^verdict-schema][^workflow-plugin]
   - Direction: Bump the versions with a reader for the earlier one, or ship a migration command, and add the release order and a recovery step.
7. Bundle content is rendered in a page that holds a session
   - Severity: high
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: Agent-written Markdown can carry raw HTML, `javascript:` links, inline SVG and links or symlinks outside the bundle; the criteria cover only the token and the Host header, and a server bound to `0.0.0.0` passes them.
   - Evidence: the plan's security criterion; the free-form worktree path.[^notes-schema]
   - Direction: Add criteria for sanitized rendering with a Content Security Policy, files served only from inside the bundle, a loopback listener and a token that never appears on a command line.
8. Evaluation baselines have no time, owner or budget
   - Severity: medium
   - Confidence: confirmed
   - Section: Dependencies (missing)
   - Failure mode: Evaluations are paid runs with caps, and the plan does not say when the baseline is recorded, which model runs it or who approves the cost; a late baseline or changed fixtures make the comparison meaningless.
   - Evidence: the baseline and cost options.[^agent-eval]
   - Direction: Make recording the baselines the first step, with an owner, a model and an approved budget, and keep the fixtures unchanged until then.
9. Moving the git method to using-git needs a dependency between plugins
   - Severity: medium
   - Confidence: confirmed
   - Section: `# Scope`
   - Failure mode: using-git is in `xonovex-core`, `xonovex-workflow` declares no dependency while other plugins do, so a user with only the workflow plugin has operations with no method, and evaluations may run without using-git.
   - Evidence: the two manifests.[^workflow-plugin][^integrations-plugin]
   - Direction: Put the plugin dependency or a fallback in scope, and say how the evaluations load the method skill.
10. "Another technology needs only a version-control skill" is not true for agent-cli and the schemas
    - Severity: medium
    - Confidence: likely
    - Section: `# Objective`
    - Failure mode: The viewer's tree check is an agent-cli adapter, so a new technology needs Go code and a CLI release; the verdict schema accepts only git-style hex hashes and the close-out sources embed `tree-<hash>`.
    - Evidence: the verdict schema and the close-out template.[^verdict-schema][^close-out-template]
    - Direction: Narrow the objective to the skills, or say how the viewer handles a method it does not know.
11. A typed family roadmap and family graphs break the current layout rule
    - Severity: medium
    - Confidence: confirmed
    - Section: `# Scope`
    - Failure mode: A bundle knows nothing of its family and never links another by a relation key, so edges between bundles need a new cross-bundle rule in both validators and parity, and the plan does not say what an invalid roadmap does to the family.
    - Evidence: the layout rule and the validator's family handling.[^layout][^plan-bundle]
    - Direction: Link a decision on cross-bundle references and on an invalid roadmap or member, with a parity case for each.
12. "Last valid state" has no limit and does not mean "consistent"
    - Severity: medium
    - Confidence: likely
    - Section: `# Objective`
    - Failure mode: An invalid bundle stays on screen with no sign of age, a bundle invalid at start has nothing to show, a multi-file revision can be valid but half done between two writes, and one invalid family member may freeze the others.
    - Evidence: the plan objective; the library rules.[^library-agents]
    - Direction: Add criteria for showing the findings and the age of the shown state, per-bundle staleness in a family and a page for a bundle invalid at start.
13. The latency criterion leaves out known failure cases of file watching
    - Severity: medium
    - Confidence: possible
    - Section: `# Differences between variants`
    - Failure mode: inotify does not follow new subdirectories and hits its watch limit, kqueue on macOS takes one descriptor per file against a default limit of 256, atomic renames need directory watches, and a full revalidation of twenty bundles may exceed two seconds on shared runners.
    - Evidence: the plan's change-detection row.
    - Direction: Add cases for a new directory, a rename write and many files, say how a missed event is detected and whether revalidation is incremental.
14. Windows and Intel macOS ship without proof
    - Severity: medium
    - Confidence: confirmed
    - Section: `# Differences between variants`
    - Failure mode: agent-cli ships win32-x64 and darwin-x64 binaries, Windows gets only polling unit tests and the macOS job covers one architecture, while the Nix shell supports neither Windows nor x86_64-darwin.
    - Evidence: the platform packages and the flake.[^flake]
    - Direction: State the decided support on Windows and darwin-x64 with an owner, and the latency target on Windows.
15. An accessibility check in the Nix shell needs a browser that nixpkgs builds only for Linux
    - Severity: medium
    - Confidence: likely
    - Section: `# Scope`
    - Failure mode: axe-core needs a headless browser, the flake also builds a shell for aarch64-darwin, and Chromium in nixpkgs is Linux only, so an unconditional browser breaks the macOS shell and the macOS CI job.
    - Evidence: the flake's systems.[^flake]
    - Direction: Name the browser provider for each system, and run the accessibility check only on Linux.
16. A "changed" verdict can be shown as proven before anyone requests a check
    - Severity: medium
    - Confidence: possible
    - Section: `# Success criteria`
    - Failure mode: Checks run only on request, so the unchecked state is undefined, and a removed worktree, a worktree on another machine or an arbitrary recorded path are not covered.
    - Evidence: the recorded worktree path.[^worktree-and-branch][^notes-schema]
    - Direction: Define not checked, worktree missing and outside this machine, and test that none shows as proven.
17. The repository check on commands has no defined scope
    - Severity: low
    - Confidence: confirmed
    - Section: `# Success criteria`
    - Failure mode: Git commands appear in references, templates, `sources.json`, evaluation prompts and fixtures, so a pattern check either fails on them or exempts them undefined, and misses other tools.
    - Evidence: `packages/runtime/plugin/plugin-workflow/skills/recording-handoff/evals/files/entry-step-stops-on-missing-precondition/git-state.txt` and `packages/runtime/plugin/plugin-workflow/skills/validating-work-item/sources.json` line 73.
    - Direction: Name the files the check reads and the files it exempts.
18. Text-derived data is outside the parity guarantee
    - Severity: low
    - Confidence: likely
    - Section: `# Objective`
    - Failure mode: Body outlines and FIXME markers come from body text, and Python and Go Markdown parsers differ, so the viewer counts what the validator does not enforce.
    - Evidence: the scope lines on the FIXME rule and body outlines.
    - Direction: Put these derivations under parity cases, or remove them from the "enforced alike" claim.
19. The plan has no Work, Dependencies, Sequence or Decisions sections
    - Severity: medium
    - Confidence: confirmed
    - Section: whole plan
    - Failure mode: Broad scope lines, one team, no order, no waiting items and one decision cited by title leave the token scheme, hash method, family reference form, schema versioning and browser unrecorded, and the old plugin keeps writing this change's bundle during the work.
    - Evidence: the plan's "Decided by" column and its first success criterion.
    - Direction: Add the work outline with order, owners and decisions by concept ID, and state which plugin version writes this bundle during development.
20. A human review is placed in a close-out written by an agent
    - Severity: low
    - Confidence: likely
    - Section: `# Success criteria`
    - Failure mode: validating-work-package writes the close-out in a fresh read-only context, so it cannot perform or attest a human review, and the plan names no reviewer or date.
    - Evidence: the plan's accessibility criterion.
    - Direction: Name the reviewer, the date and the record the close-out cites.

# Second pass

## First-pass findings after context

1. Changed to medium, confirmed: work/typed-bundle-keys-tx6x c3 lets a broken fixture keep its findings, but plan success criterion 1 still says every bundle validates, and 40 of 75 fixtures fail today; make the plan criterion say what c3 says.
2. Confirmed, high: work/library-parity-tz4d c1 repeats "same findings on every fixture", while the library leaves the generated-file check out by design and most failing fixtures fail only on it; round one did not raise this.[^round-one] The lead confirmed the rule.[^library-agents]
3. Refuted: decision isolated-tree-check-jwsu and work/tree-check-port-3txn c1 and c2 answer it; a low remainder is that the objective says "without anything being written" while the criteria allow changed modification times.
4. Confirmed, high: decision watch-platforms-njnv states that integration tests run in CI on Linux, but the only job runs `:ci-check`, and no work item creates a Linux integration job. The lead confirmed the CI target.[^ci]
5. Refuted: decision stage-unchanged-44vw and work/library-derivations-grhm c4 keep the stage of every fixture.
6. Changed to low, confirmed: decisions marketplace-preview-whla and key-migration-j3ja accept the break on purpose; the remainder is that the decision names catalog 6.0.0 while `origin/main` already holds the 7.0.0 version commit.
7. Changed to low, likely: decision guarded-local-server-5lls and work/workflow-serve-t6to and work/viewer-pages-uakt cover loopback, the cookie, the referrer, raw HTML and the policy; the SVG files served from the viewer's origin and the cookie's scope stay open (findings 31 and 26).
8. Changed to medium, likely: decision eval-baselines-377x and work/skill-eval-baselines-g2wf settle time, approval and caps; the remainder is that decision key-migration-j3ja edits the fixtures between the baseline and the comparison.
9. Confirmed, medium: decision vcs-operations-wuoh puts the git method in using-git, but no work item adds the core plugin as a dependency of the workflow plugin.
10. Confirmed, medium: decision isolated-tree-check-jwsu needs an agent-cli adapter for each technology, which contradicts the plan objective, and the hash pattern accepts only hex.
11. Refuted: decision typed-roadmap-765n, work/typed-roadmap-okbb c1 and c3 and work/library-parity-tz4d c1 answer it; finding 30 covers the missing fixture family.
12. Changed to low, possible: decision invalid-bundle-mlma and work/cli-snapshot-oj2g c1 answer the banner and the cold start; a valid state between two files of one revision stays open.
13. Changed to low, possible: decision change-detection-pwxh covers new directories, debouncing and polling; the kqueue descriptor limit on macOS for a family of twenty stays open.
14. Changed to low, confirmed: decision watch-platforms-njnv decides polling on Windows; darwin-x64 and the git tree check on Windows stay untested.
15. Changed to medium, confirmed: decision accessibility-proof-3ghk needs a browser in the Nix shell that decision watch-platforms-njnv also uses on macOS; at the locked nixpkgs, Chromium and the Playwright browsers do not list aarch64-darwin and Firefox does, and the decision names no browser.
16. Refuted: decision delivered-proof-vkm6 and work/viewer-pages-uakt c4 define the states; finding 25 covers a gap in its premise.
17. Changed to low, possible: decision vcs-operations-wuoh exempts the evaluation fixtures, but not the `sources.json` citations of git documentation.
18. Changed to low, confirmed: decisions typed-facts-rule-loqf and fixme-marker-6vcd allow only navigation outlines and one FIXME exception, while the plan objective still says the validators enforce everything the viewer counts.
19. Changed to medium, confirmed: the generated block links 25 decisions and 12 work files with teams and dependencies, but the plan has no dependencies section and no way back from a bad step.
20. Changed to low, likely: decision accessibility-proof-3ghk and work/viewer-pages-uakt c5 name team `platform`, but the review has no date and the read-only close-out can only cite a result someone supplies.

## New findings

21. Both schema checkers reject `if`/`then`
    - Severity: high
    - Confidence: confirmed
    - Section: `# Scope`
    - Failure mode: Decision required-keys-5xmk relies on `if`/`then`, but both checkers accept a fixed keyword list without them and report "unsupported schema keyword", so the schemas fail to load, `status` stops on every bundle between the skill change and the library port, and the premise of decision schema-contract-check-bmnf that an older CLI works with newer schemas is false for a new keyword.
    - Evidence: the library's keyword list and the validator's keyword check, confirmed by the lead;[^registry][^plan-bundle] decisions required-keys-5xmk and schema-contract-check-bmnf.
    - Direction: Add `if`/`then` to both checkers with parity cases, delivered with the schemas, and correct the premise of decision schema-contract-check-bmnf.
22. "A 200 page for every concept" cannot pass on fixtures that are broken on purpose
    - Severity: medium
    - Confidence: confirmed
    - Section: `# Success criteria`
    - Failure mode: work/viewer-pages-uakt c1 asks a page for every concept of every bundle, work/typed-bundle-keys-tx6x c3 keeps broken fixtures broken, and decision invalid-bundle-mlma shows only findings for a bundle never valid, so c1 fails on those fixtures.
    - Evidence: work/viewer-pages-uakt c1, work/typed-bundle-keys-tx6x c3, decision invalid-bundle-mlma, the shop-retry fixture of validating-work-item.
    - Direction: Limit c1 to valid bundles and add a criterion for the findings page of an invalid bundle.
23. The work split separates a validator rule from its library port
    - Severity: medium
    - Confidence: confirmed
    - Section: Work
    - Failure mode: The library rule ports a validator rule in the same change with a parity case, but work/typed-bundle-keys-tx6x changes the validator and work/library-parity-tz4d ports it later, so parity and the library disagree in between.
    - Evidence: the library rules;[^library-agents] work/typed-bundle-keys-tx6x c2 and the depends_on of work/library-parity-tz4d.
    - Direction: Deliver the validator rules and their library port as one item or one commit.
24. Two current decisions contradict each other on `answers`
    - Severity: medium
    - Confidence: confirmed
    - Section: Consistency
    - Failure mode: Decision answers-key-t2vh requires `answers` on every decision, while the current decision required-key-set-aqb3 requires it only when a decision answers a question, and work/typed-bundle-keys-tx6x c1 checks against the latter.
    - Evidence: decisions answers-key-t2vh and required-key-set-aqb3; work/typed-bundle-keys-tx6x c1.
    - Direction: Supersede required-key-set-aqb3 with a decision that states the rule of answers-key-t2vh.
25. The premise of delivered proof does not hold with this repository's merge style
    - Severity: medium
    - Confidence: likely
    - Section: `# Objective`
    - Failure mode: Decision delivered-proof-vkm6 expects a merge or rebase to keep a commit with the verified tree, but `origin/main` has no merge commits, so changes land as new commits whose tree equals the verified tree only when `main` did not move, and most delivered items show not provable.
    - Evidence: decision delivered-proof-vkm6; work/tree-check-port-3txn c4; `git log --merges origin/main` returns nothing, checked by the lead.
    - Direction: Decide what proves delivered work in a repository that lands changes as new commits, and test a rebase onto a moved `main`.
26. The session cookie is not tied to its port
    - Severity: medium
    - Confidence: likely
    - Section: `# Success criteria`
    - Failure mode: Cookies are not isolated by port, so every service on 127.0.0.1 receives the viewer's cookie and can replay it, `SameSite=Strict` treats other local ports as the same site, and two instances with one cookie name overwrite each other's session.
    - Evidence: decision guarded-local-server-5lls; work/workflow-serve-t6to c2.
    - Direction: Bind the session to the instance, for example a cookie name that holds the port and a value checked against the instance, and test two instances.
27. Current decisions cite superseded decisions
    - Severity: low
    - Confidence: confirmed
    - Section: Consistency
    - Failure mode: Decision typed-facts-rule-loqf names fixme-notes-ft52 as the exception, vcs-neutral-workflow-4lqm cites tree-check-pcma, isolated-tree-check-jwsu, change-detection-pwxh and invalid-bundle-mlma depend on web-delivery-gj26, and required-keys-5xmk depends on typed-facts-23x3, so a reader follows stale rules.
    - Evidence: the six decisions named.
    - Direction: Point each reference at the current decision.
28. The FIXME rule drifted when it was copied
    - Severity: low
    - Confidence: confirmed
    - Section: Consistency
    - Failure mode: Decision fixme-marker-6vcd counts a line only when it starts with `FIXME:`, but work/library-derivations-grhm c6 says "starts with FIXME", so the Go and skill rules can count different notes.
    - Evidence: decision fixme-marker-6vcd; work/library-derivations-grhm c6.
    - Direction: Link the decision in c6 instead of restating the rule.
29. Two research keys with nearly the same name mean different things
    - Severity: low
    - Confidence: confirmed
    - Section: `# Scope`
    - Failure mode: The new `corrections` key sits beside the existing `corrects` key and the `# Corrections` section, and writers will mix them up.
    - Evidence: the research file reference;[^research-file] decision research-corrections-2675.
    - Direction: Name the new key so it cannot be mistaken for `corrects`, such as `page_corrections`.
30. A family fixture and a family evaluation are named as proof but do not exist
    - Severity: medium
    - Confidence: confirmed
    - Section: Work
    - Failure mode: No fixture holds a `roadmap.md` and recording-handoff has no evaluation case that starts a change in a family, yet work/typed-roadmap-okbb c2 runs one and c4 compares it with a baseline that cannot include it, and parity and the family pages need a fixture family no item owns.
    - Evidence: work/typed-roadmap-okbb c2 and c4; work/library-parity-tz4d c1; the recording-handoff evaluation fixtures.
    - Direction: Give one item the fixture family and the evaluation case, and say how a new case is judged without a baseline.
31. Diagrams served as files run in the viewer's origin
    - Severity: medium
    - Confidence: possible
    - Section: `# Success criteria`
    - Failure mode: An image tag stops a script, but a direct request for the SVG runs its scripts in the viewer's origin with the session cookie, and the policy is tested only on pages; a checkout without LFS also serves pointer text as broken images.
    - Evidence: work/viewer-pages-uakt c2; decision representation-rnat; the attributes.[^gitattributes]
    - Direction: Set the restrictive policy and `Content-Disposition` on image responses too, and test a direct request for an SVG.
32. The plan's latency criterion is not traced to a CI job in the work
    - Severity: low
    - Confidence: confirmed
    - Section: `# Success criteria`
    - Failure mode: work/workflow-serve-t6to c3 tests the bound with no platform or job and work/change-detection-wga3 c1 measures only the adapter, so no work criterion carries the plan's criterion.
    - Evidence: work/workflow-serve-t6to c3; work/change-detection-wga3 c1.
    - Direction: Name the platforms and CI jobs in work/workflow-serve-t6to c3.
33. The key migration is not reversible as a step
    - Severity: low
    - Confidence: likely
    - Section: Sequence and recovery
    - Failure mode: Decision key-migration-j3ja edits frozen files in one commit, and a later revision of the schemas would need a second exception no decision allows.
    - Evidence: decision key-migration-j3ja.
    - Direction: State the way back: revert the commit whole, or let the exception cover a follow-up migration within this change.

# Could not check

- Whether the 7.0.0 catalog was published through the release workflow or only versioned on `main`; the history has no tags.
- The repository's GitHub merge settings.
- Whether a Firefox-based axe-core setup works headless in the Nix shell on aarch64-darwin.
- Whether `agent-eval` can load `xonovex-core` together with the workflow plugin.
- The cookie behavior of each browser across ports on 127.0.0.1; reasoned from the rules, not run.
- Whether the parity suite today compares equality or a subset; the lead read only the library rules.

[^round-one]: Viewer plan, round one, the full list of findings

[^library-agents]: shared-workflow-go instructions, lines 6 to 7

[^registry]: Schema registry of the library, lines 51 to 55

[^plan-bundle]: Reference validator, lines 1430, 1594 to 1595 and 2894

[^ci]: CI workflow, lines 30 and 57

[^library-moon]: shared-workflow-go tasks, lines 62 and 81

[^parity-test]: Parity suite, lines 3 to 11

[^tree-hash]: Tree hash of a worktree, line 16

[^gitattributes]: Git attributes, lines 1 to 11

[^progress-go]: Progress of a work item, lines 81 to 83

[^verdict-schema]: Verdict schema, lines 6 to 12

[^workflow-plugin]: Workflow plugin manifest, lines 1 to 9

[^integrations-plugin]: Integrations plugin manifest, line 9

[^agent-eval]: agent-eval README, lines 22 and 39

[^layout]: Bundle layout and owners of each type, line 34

[^worktree-and-branch]: Worktree and branch of a work item, line 17

[^notes-schema]: Implementation notes schema, line 22

[^flake]: Root flake, lines 16 and 56 to 58

[^research-file]: Research file reference, lines 29 and 69

[^close-out-template]: Close-out template, line 111
