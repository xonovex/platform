---
type: Workflow Critique
schema: workflow/critique/1
title: Viewer plan, round one
description: Independent red-team, pre-mortem and falsify review of the viewer plan; the most serious findings are that a tree check writes git objects and that the change's own bundle fails the keys it introduces.
generated: {by: critiquing-plan/7.0.0, at: 2026-11-25T22:58:34Z}
plan: plan
lenses:
  - red-team
  - pre-mortem
  - falsify
blind: true
sources:
  - id: tree-hash
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/references/tree-hash.md
    title: Tree hash of a worktree
  - id: verdict-matching
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/preparing-delivery/references/verdict-matching.md
    title: Verdict matching in preparing-delivery
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
  - id: cli-workflow
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-cli-go/internal/workflow/workflow.go
    title: agent-cli workflow core
  - id: progress-go
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/progress/progress.go
    title: Progress of a work item
  - id: worktree-cleanup
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-core/skills/using-git/references/worktree-cleanup.md
    title: Worktree cleanup in using-git
  - id: work-item-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/assets/schemas/work-item.schema.json
    title: Work item schema
  - id: worktree-and-branch
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/implementing-work-item/references/worktree-and-branch.md
    title: Worktree and branch of a work item
  - id: cli-family
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/AGENTS.md
    title: CLI packages instructions
  - id: cmd-workflow
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-cli-go/internal/cmd/workflow.go
    title: agent-cli workflow command
  - id: entry-step
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/entry-step.md
    title: The entry step
  - id: diagram-checking
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/illustrating-plan/references/checking.md
    title: Checking diagrams
  - id: verdict-template
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/assets/templates/verdict.md
    title: Verdict template
  - id: verdict-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/assets/schemas/verdict.schema.json
    title: Verdict schema
  - id: packages-agents
    resource: xonovex-platform@d9fe8af9:packages/AGENTS.md
    title: Packages instructions
  - id: ci
    resource: xonovex-platform@d9fe8af9:.github/workflows/ci.yml
    title: CI workflow
  - id: plan-bundle
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/scripts/plan-bundle.py
    title: Reference validator
  - id: parity-test
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/internal/parity/parity_integration_test.go
    title: Parity suite
  - id: tag-skill
    resource: xonovex-platform@d9fe8af9:.moon/tasks/tag-skill.yml
    title: Skill tasks
  - id: marketplace
    resource: xonovex-platform@d9fe8af9:.claude-plugin/marketplace.json
    title: Plugin marketplace
  - id: log-entry-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/assets/schemas/log-entry.schema.json
    title: Log entry schema
findings:
  - id: f1
    title: A tree check changes the git directory
    severity: high
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Success criteria"
    failure_mode: 'The criterion "the repository''s git directory unchanged apart from modification times" fails at the first tree check: the skills'' git hash method runs `git add -A` into a temporary index and `git write-tree`, which write blob and tree objects into the shared object store, and this repository uses Git LFS, whose clean filter writes to `.git/lfs/objects`. An implementer reusing the skills'' method fails the integration test; one who weakens the criterion makes it meaningless.'
    evidence: "the skills' hash routine and its use at delivery."
    direction: "Choose a hash method that writes no objects, or state the allowed change (new unreachable objects in the common directory), and name the git directory of a linked worktree explicitly."
  - id: f2
    title: New required keys break existing bundles
    severity: high
    confidence: confirmed
    pass: first
    review: changed
    section: "# Scope"
    failure_mode: 'Required keys make every existing bundle fail, the library then returns no model, and `agent-cli workflow status` prints "not valid" for bundles that pass today, contradicting "`agent-cli workflow status` ... stays as it is". In-place migration is forbidden for append-only files, and the contract says a breaking change raises the schema integer; the plan does not say whether version 1 documents stay valid.'
    evidence: the write rules and the schema-version rule; the model-only-when-valid path of the CLI.
    direction: "Add a decision on schema versions and how the viewer shows a version 1 document, and a criterion that an existing version 1 bundle still opens in both `status` and `serve`."
  - id: f3
    title: "Changing the library's stage changes `status`"
    severity: high
    confidence: confirmed
    pass: first
    review: changed
    section: "# Scope"
    failure_mode: "`status` computes its stage with `progress.Stage()`; if the plan changes that stage to use the verdict source and hash, the `status` output and JSON change silently, which the out-of-scope claim hides and nobody owns."
    evidence: "the stage function and its use in `status`."
    direction: "Keep `progress.Stage` unchanged and put proof in a new derivation, or put the `status` change in scope with its own criterion."
  - id: f4
    title: The live page has no defined behavior for a transient invalid bundle
    severity: high
    confidence: confirmed
    pass: first
    review: refuted
    section: "# Objective"
    failure_mode: 'A skill writes several files in turn; between writes the bundle often has a failing finding or a torn read, the library gives no model, and the live page loses every count and link and flickers to "not valid"; "every concept has a page" is undefined without a model.'
    evidence: 'plan, Current state, "returns a typed model only when no finding fails";'
    direction: Decide the behavior on an invalid bundle and add an integration case that writes a bundle file by file.
  - id: f5
    title: "Delivered items can never be proven, and other repositories cannot be found"
    severity: high
    confidence: likely
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: "After delivery the cleanup of `using-git` removes the worktree, so a delivered item never shows as proven; when the bundle repository differs from the work repository, the viewer cannot find the worktree, because `repository` is a free string and the path is only in the notes."
    evidence: "worktree cleanup, the work item schema and the recorded worktree path."
    direction: "Define proof for a delivered item, such as a match against the delivered commit's tree, define how a work repository resolves to a local path, and add fixtures for a removed worktree and another repository."
  - id: f6
    title: "The plan lacks work, dependency, sequence and variant sections and links no decision"
    severity: high
    confidence: confirmed
    pass: first
    review: changed
    section: whole plan
    failure_mode: "The plan fixes mechanisms (token, Host check, GET only, event stream, Snapshot, ports, methods) that no linked decision records, and gives no order across the workflow plugin, `shared-workflow-go` and the agent-cli release lines, so there is no way back from a bad step."
    evidence: plan front matter and Scope bullets 3 and 6;
    direction: "Record each mechanism as a decision and link it, and add the missing sections with an order and a rollback for each step."
  - id: f7
    title: The CLI and the plugin release on separate lines
    severity: high
    confidence: likely
    pass: first
    review: changed
    section: Dependencies (missing)
    failure_mode: "agent-cli reads the schemas from the installed `xonovex-workflow` plugin; a new CLI with an old plugin finds nothing to prove, and an old CLI with a new plugin rejects or ignores the new keys after a partial upgrade."
    evidence: the default schema source and the plugin flag.
    direction: "State the compatibility rule between CLI and plugin versions, add a check and message for older schemas, and set a release order."
  - id: f8
    title: The version-control criterion covers more commands than the methods own
    severity: medium
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Success criteria"
    failure_mode: "The methods cover creation, lookup, hash and delivery, but the entry step runs `git status --short`, illustrating-plan runs `git status`, the verdict template embeds `git diff --stat`, and fixtures name git commands, so the criterion fails or the methods grow beyond scope; no check measures it."
    evidence: "the entry step, diagram checking and the verdict template."
    direction: "List every version-control operation the methods own, including status and diff, say whether evaluations and fixtures count, and name the enforcing check."
  - id: f9
    title: The worktree method duplicates or changes using-git
    severity: medium
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Scope"
    failure_mode: "Worktree creation, naming and cleanup belong to `using-git` in the core plugin; methods in the workflow skills duplicate it or must change it, and two copies can drift so lookup cannot find the worktree."
    evidence: the deferral to using-git.
    direction: "Decide which skill owns the git method, and put `using-git` in scope or record why it stays."
  - id: f10
    title: The hash is computed in two places without a parity criterion
    severity: medium
    confidence: likely
    pass: first
    review: refuted
    section: "# Success criteria"
    failure_mode: "The skills' shell routine and the viewer's Go adapter can differ on LFS filters, global excludes, `core.autocrlf`, SHA-256 repositories and submodules, so a correct verdict shows as changed; matching fixtures need a real repository with a known tree."
    evidence: the verdict hash pattern and the routine.
    direction: "Add a criterion that the adapter and the skill command give the same hash on one generated repository with LFS, an ignored file, a deletion and an untracked file."
  - id: f11
    title: "Security criteria omit sanitizing, the token's leak and the side effect of a check"
    severity: medium
    confidence: likely
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: "Agents write the bodies, which are untrusted; raw HTML is not addressed, a token in the URL leaks through `Referer` on every external link, and a tree check runs git on a GET request."
    evidence: plan Objective and the second success criterion;
    direction: "Add criteria for HTML sanitizing, a Content Security Policy, `Referrer-Policy: no-referrer` or a cookie after the first visit, and decide how a tree check is triggered."
  - id: f12
    title: The unchecked state of proof is undefined
    severity: medium
    confidence: likely
    pass: first
    review: refuted
    section: "# Objective"
    failure_mode: 'With checks only on request, the default state of "proven" is undefined, and worktree edits are not bundle changes, so a page keeps showing "proven" after the worktree changed.'
    evidence: plan Objective sentence 3 and success criteria 3 and 4.
    direction: "Define the unchecked state and add the time of the check, or watch the worktree after a check."
  - id: f13
    title: File watching and the two-second bound are proven on one platform only
    severity: medium
    confidence: confirmed
    pass: first
    review: changed
    section: Variants (missing)
    failure_mode: "agent-cli ships for darwin, win32 and linux while CI runs on ubuntu; watching differs by platform and in sandbox mounts, and the bound is tested only at fixture size."
    evidence: the CI runner and the CLI packages.
    direction: "Add a variants table that decides each platform's behavior and its verifier, and a scale case for a large family."
  - id: f14
    title: The typed roadmap changes the bundle contract without saying so
    severity: medium
    confidence: confirmed
    pass: first
    review: changed
    section: "# Scope"
    failure_mode: "The contract keeps the roadmap outside and forbids relation keys between bundles; a required typed roadmap stops a family with a prose roadmap from validating, cross-bundle rules need new code in both validators, and parity runs bundle by bundle with no fixture family."
    evidence: "the layout rule, the validator's family handling and the parity suite."
    direction: "Record the contract change as a decision that supersedes the layout rule, define what happens to a prose roadmap, and extend parity to family findings with a fixture family."
  - id: f15
    title: "The objective's typed-key rule conflicts with body outlines and activity"
    severity: medium
    confidence: likely
    pass: first
    review: confirmed
    section: "# Objective"
    failure_mode: '"Every count and link ... comes from a required frontmatter key" conflicts with body outlines and activity in scope, which do not come from frontmatter keys.'
    evidence: plan Objective sentence 2 and Scope bullet 5.
    direction: "Narrow the rule to counts and dependency links, or name the views that may come from the body or the file system."
  - id: f16
    title: Fixture bundles may be deliberately invalid
    severity: low
    confidence: possible
    pass: first
    review: changed
    section: "# Success criteria"
    failure_mode: 'The evaluation fixtures include "before" states that may be invalid, so "every concept has a page with 200" is undefined for them, and adding keys changes what evaluated models see.'
    evidence: "the 56 fixture plans under the workflow skills' evaluations."
    direction: "Name the fixture set and the expected result for invalid fixtures, and re-baseline the evaluations."
  - id: f17
    title: Evaluation and accessibility checks have no threshold or tool
    severity: low
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Success criteria"
    failure_mode: "Skill evaluations are model runs that cost money and set no pass threshold, the workspace has no accessibility tool, and automated checks do not see whether a graph has a text equivalent."
    evidence: the skill evaluation task.
    direction: "Name the evaluation suite, its threshold and who approves the paid run; name the accessibility tool, its owner and its place in the Nix shell; require a text alternative for each graph."
  - id: f18
    title: No criterion proves a second method can be added
    severity: low
    confidence: possible
    pass: first
    review: refuted
    section: "# Scope"
    failure_mode: "Without a test double method, git-specific facts such as the hash format or worktree list parsing can leak into the core."
    evidence: plan Out of scope bullet 3.
    direction: Add a unit criterion that drives the core with a fake method with a different hash format.
  - id: f19
    title: "The change's own bundle becomes invalid under its new keys"
    severity: high
    confidence: confirmed
    pass: second
    section: "# Scope"
    failure_mode: "After the change ships, `plans/workflow-view` fails its own version 1 schemas: `plan.md` has no `success_criteria`, decisions that answer research questions have no `answers` and may not be edited, and revising-plan log entries need `dispositions`; `serve` shows only findings, and validating-work-package cannot write a close-out whose `success_criterion` names plan ids that do not exist, so the change cannot be closed out by the skills it delivers."
    evidence: "`plans/workflow-view/plan.md` front matter (checked by the lead: no `success_criteria`); decision required-key-set-aqb3; the write rules."
    direction: "Decide how this bundle and any bundle written before the change move to the new keys, through a one-time exception to decision immutability or a fresh bundle, and put that step in the sequence before the close-out."
  - id: f20
    title: Two current decisions contradict each other on older bundles
    severity: medium
    confidence: confirmed
    pass: second
    section: Consistency
    failure_mode: "Decision typed-facts-23x3 says older bundles show facts as not recorded, while decision required-keys-5xmk makes the keys required so an older bundle is invalid and decision invalid-bundle-mlma shows only findings; an implementer following typed-facts-23x3 builds a state that never occurs."
    evidence: decisions typed-facts-23x3 and required-keys-5xmk.
    direction: Supersede typed-facts-23x3 with a decision whose reason matches required-keys-5xmk.
  - id: f21
    title: "The `answers` rule has no trigger a schema can see"
    severity: medium
    confidence: likely
    pass: second
    section: "# Scope"
    failure_mode: '`answers` is required "when the decision answers a research question", but nothing in a decision''s frontmatter says so, so no `if`/`then` can express it, the two validators can differ or enforce nothing, and parity passes on an empty rule; `dispositions` has a usable trigger in `skill`.'
    evidence: decisions required-key-set-aqb3 and required-keys-5xmk; the log entry schema.
    direction: "Restate the rule as a cross-file check, such as every research question id named by the `answers` of a current decision or listed as open, with its parity case."
  - id: f22
    title: The version 1 schemas already shipped through the marketplace
    severity: medium
    confidence: confirmed
    pass: second
    section: Dependencies (missing)
    failure_mode: 'The marketplace serves the workflow plugin from this repository, and the plugin catalog 6.0.0 release shipped the version 1 schemas, so anyone who installed the plugin from the marketplace may hold bundles that version 1 changed in place breaks silently, against the rule that a breaking change raises the integer; the "unreleased" premise of decisions required-keys-5xmk and vcs-neutral-workflow-4lqm covers the 7.0.0 line, not the 6.0.0 schemas.'
    evidence: "the marketplace entry; commit 1e93e817 (plugin catalog 6.0.0, pull request #53) is the last change to the verdict schema on `origin/main`, checked by the lead with `git log`; the schema-version rule."
    direction: "Have the operator confirm whether the marketplace channel counts as released; if it does, raise the schema version or record an explicit exception to the layout rule."
  - id: f23
    title: Decisions have no work item that owns them
    severity: medium
    confidence: confirmed
    pass: second
    section: Work
    failure_mode: "The family page ordered by the roadmap (decision typed-roadmap-765n) appears only in work/dependency-graphs-e5dp, which covers edges; listing undispositioned research corrections (decision research-corrections-2675) is in no viewer item; work/library-derivations-grhm derives proof by method without listing decisions vcs-neutral-workflow-4lqm or tree-check-pcma; no item owns the request that starts a tree check."
    evidence: "work/viewer-pages-uakt, work/cli-snapshot-oj2g and work/library-derivations-grhm."
    direction: "Add the missing decisions with a criterion each, and give the tree-check request to one item."
  - id: f24
    title: Two decisions depend on a deprecated decision
    severity: low
    confidence: confirmed
    pass: second
    section: Consistency
    failure_mode: "Decisions fixme-notes-ft52 and research-corrections-2675 depend on schema-additions-ytau, which required-key-set-aqb3 superseded, so a reader lands on optional keys that no longer hold."
    evidence: decisions fixme-notes-ft52 and research-corrections-2675.
    direction: "Point them at required-key-set-aqb3, through new decisions if settled ones cannot be edited."
  - id: f25
    title: No work item owns the two-second update
    severity: low
    confidence: confirmed
    pass: second
    section: "# Success criteria"
    failure_mode: "The plan bounds the update end to end, but work/change-detection-wga3 c1 bounds only the watcher and work/workflow-serve-t6to c3 has no limit and no family case, so every work criterion can pass while the plan criterion fails."
    evidence: plan success criterion 3; work/workflow-serve-t6to c3.
    direction: "Give the end-to-end bound, with a family-size case, to work/workflow-serve-t6to."
  - id: f26
    title: Plan sentences restate decisions and work criteria
    severity: low
    confidence: confirmed
    pass: second
    section: Consistency
    failure_mode: "Objective sentence 3 restates decisions vcs-neutral-workflow-4lqm and tree-check-pcma, and plan criteria 2, 4, 6 and 7 copy work criteria, so the plan drifts when either changes."
    evidence: "plan Objective and success criteria 2, 4, 6 and 7."
    direction: State each observable outcome once in the plan and link the decision instead of its mechanism.
---

# First pass, blind

The reviewer received only the plan without its generated block, the default review criteria and the three lenses, and read the repository outside `plans/`. It did not name the lens behind each finding.

1. A tree check changes the git directory
   - Severity: high
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: The criterion "the repository's git directory unchanged apart from modification times" fails at the first tree check: the skills' git hash method runs `git add -A` into a temporary index and `git write-tree`, which write blob and tree objects into the shared object store, and this repository uses Git LFS, whose clean filter writes to `.git/lfs/objects`. An implementer reusing the skills' method fails the integration test; one who weakens the criterion makes it meaningless.
   - Evidence: the skills' hash routine and its use at delivery.[^tree-hash][^verdict-matching]
   - Direction: Choose a hash method that writes no objects, or state the allowed change (new unreachable objects in the common directory), and name the git directory of a linked worktree explicitly.
2. New required keys break existing bundles
   - Severity: high
   - Confidence: confirmed
   - Section: `# Scope`
   - Failure mode: Required keys make every existing bundle fail, the library then returns no model, and `agent-cli workflow status` prints "not valid" for bundles that pass today, contradicting "`agent-cli workflow status` ... stays as it is". In-place migration is forbidden for append-only files, and the contract says a breaking change raises the schema integer; the plan does not say whether version 1 documents stay valid.
   - Evidence: the write rules and the schema-version rule;[^layout] the model-only-when-valid path of the CLI.[^cli-workflow]
   - Direction: Add a decision on schema versions and how the viewer shows a version 1 document, and a criterion that an existing version 1 bundle still opens in both `status` and `serve`.
3. Changing the library's stage changes `status`
   - Severity: high
   - Confidence: confirmed
   - Section: `# Scope`
   - Failure mode: `status` computes its stage with `progress.Stage()`; if the plan changes that stage to use the verdict source and hash, the `status` output and JSON change silently, which the out-of-scope claim hides and nobody owns.
   - Evidence: the stage function and its use in `status`.[^progress-go][^cli-workflow]
   - Direction: Keep `progress.Stage` unchanged and put proof in a new derivation, or put the `status` change in scope with its own criterion.
4. The live page has no defined behavior for a transient invalid bundle
   - Severity: high
   - Confidence: confirmed
   - Section: `# Objective`
   - Failure mode: A skill writes several files in turn; between writes the bundle often has a failing finding or a torn read, the library gives no model, and the live page loses every count and link and flickers to "not valid"; "every concept has a page" is undefined without a model.
   - Evidence: plan, Current state, "returns a typed model only when no finding fails";[^cli-workflow]
   - Direction: Decide the behavior on an invalid bundle and add an integration case that writes a bundle file by file.
5. Delivered items can never be proven, and other repositories cannot be found
   - Severity: high
   - Confidence: likely
   - Section: `# Success criteria`
   - Failure mode: After delivery the cleanup of `using-git` removes the worktree, so a delivered item never shows as proven; when the bundle repository differs from the work repository, the viewer cannot find the worktree, because `repository` is a free string and the path is only in the notes.
   - Evidence: worktree cleanup, the work item schema and the recorded worktree path.[^worktree-cleanup][^work-item-schema][^worktree-and-branch]
   - Direction: Define proof for a delivered item, such as a match against the delivered commit's tree, define how a work repository resolves to a local path, and add fixtures for a removed worktree and another repository.
6. The plan lacks work, dependency, sequence and variant sections and links no decision
   - Severity: high
   - Confidence: confirmed
   - Section: whole plan
   - Failure mode: The plan fixes mechanisms (token, Host check, GET only, event stream, Snapshot, ports, methods) that no linked decision records, and gives no order across the workflow plugin, `shared-workflow-go` and the agent-cli release lines, so there is no way back from a bad step.
   - Evidence: plan front matter and Scope bullets 3 and 6;[^cli-family]
   - Direction: Record each mechanism as a decision and link it, and add the missing sections with an order and a rollback for each step.
7. The CLI and the plugin release on separate lines
   - Severity: high
   - Confidence: likely
   - Section: Dependencies (missing)
   - Failure mode: agent-cli reads the schemas from the installed `xonovex-workflow` plugin; a new CLI with an old plugin finds nothing to prove, and an old CLI with a new plugin rejects or ignores the new keys after a partial upgrade.
   - Evidence: the default schema source and the plugin flag.[^cli-workflow][^cmd-workflow]
   - Direction: State the compatibility rule between CLI and plugin versions, add a check and message for older schemas, and set a release order.
8. The version-control criterion covers more commands than the methods own
   - Severity: medium
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: The methods cover creation, lookup, hash and delivery, but the entry step runs `git status --short`, illustrating-plan runs `git status`, the verdict template embeds `git diff --stat`, and fixtures name git commands, so the criterion fails or the methods grow beyond scope; no check measures it.
   - Evidence: the entry step, diagram checking and the verdict template.[^entry-step][^diagram-checking][^verdict-template]
   - Direction: List every version-control operation the methods own, including status and diff, say whether evaluations and fixtures count, and name the enforcing check.
9. The worktree method duplicates or changes using-git
   - Severity: medium
   - Confidence: confirmed
   - Section: `# Scope`
   - Failure mode: Worktree creation, naming and cleanup belong to `using-git` in the core plugin; methods in the workflow skills duplicate it or must change it, and two copies can drift so lookup cannot find the worktree.
   - Evidence: the deferral to using-git.[^worktree-and-branch]
   - Direction: Decide which skill owns the git method, and put `using-git` in scope or record why it stays.
10. The hash is computed in two places without a parity criterion
    - Severity: medium
    - Confidence: likely
    - Section: `# Success criteria`
    - Failure mode: The skills' shell routine and the viewer's Go adapter can differ on LFS filters, global excludes, `core.autocrlf`, SHA-256 repositories and submodules, so a correct verdict shows as changed; matching fixtures need a real repository with a known tree.
    - Evidence: the verdict hash pattern and the routine.[^verdict-schema][^tree-hash]
    - Direction: Add a criterion that the adapter and the skill command give the same hash on one generated repository with LFS, an ignored file, a deletion and an untracked file.
11. Security criteria omit sanitizing, the token's leak and the side effect of a check
    - Severity: medium
    - Confidence: likely
    - Section: `# Success criteria`
    - Failure mode: Agents write the bodies, which are untrusted; raw HTML is not addressed, a token in the URL leaks through `Referer` on every external link, and a tree check runs git on a GET request.
    - Evidence: plan Objective and the second success criterion;[^packages-agents]
    - Direction: Add criteria for HTML sanitizing, a Content Security Policy, `Referrer-Policy: no-referrer` or a cookie after the first visit, and decide how a tree check is triggered.
12. The unchecked state of proof is undefined
    - Severity: medium
    - Confidence: likely
    - Section: `# Objective`
    - Failure mode: With checks only on request, the default state of "proven" is undefined, and worktree edits are not bundle changes, so a page keeps showing "proven" after the worktree changed.
    - Evidence: plan Objective sentence 3 and success criteria 3 and 4.
    - Direction: Define the unchecked state and add the time of the check, or watch the worktree after a check.
13. File watching and the two-second bound are proven on one platform only
    - Severity: medium
    - Confidence: confirmed
    - Section: Variants (missing)
    - Failure mode: agent-cli ships for darwin, win32 and linux while CI runs on ubuntu; watching differs by platform and in sandbox mounts, and the bound is tested only at fixture size.
    - Evidence: the CI runner and the CLI packages.[^ci][^cli-family]
    - Direction: Add a variants table that decides each platform's behavior and its verifier, and a scale case for a large family.
14. The typed roadmap changes the bundle contract without saying so
    - Severity: medium
    - Confidence: confirmed
    - Section: `# Scope`
    - Failure mode: The contract keeps the roadmap outside and forbids relation keys between bundles; a required typed roadmap stops a family with a prose roadmap from validating, cross-bundle rules need new code in both validators, and parity runs bundle by bundle with no fixture family.
    - Evidence: the layout rule, the validator's family handling and the parity suite.[^layout][^plan-bundle][^parity-test]
    - Direction: Record the contract change as a decision that supersedes the layout rule, define what happens to a prose roadmap, and extend parity to family findings with a fixture family.
15. The objective's typed-key rule conflicts with body outlines and activity
    - Severity: medium
    - Confidence: likely
    - Section: `# Objective`
    - Failure mode: "Every count and link ... comes from a required frontmatter key" conflicts with body outlines and activity in scope, which do not come from frontmatter keys.
    - Evidence: plan Objective sentence 2 and Scope bullet 5.
    - Direction: Narrow the rule to counts and dependency links, or name the views that may come from the body or the file system.
16. Fixture bundles may be deliberately invalid
    - Severity: low
    - Confidence: possible
    - Section: `# Success criteria`
    - Failure mode: The evaluation fixtures include "before" states that may be invalid, so "every concept has a page with 200" is undefined for them, and adding keys changes what evaluated models see.
    - Evidence: the 56 fixture plans under the workflow skills' evaluations.
    - Direction: Name the fixture set and the expected result for invalid fixtures, and re-baseline the evaluations.
17. Evaluation and accessibility checks have no threshold or tool
    - Severity: low
    - Confidence: confirmed
    - Section: `# Success criteria`
    - Failure mode: Skill evaluations are model runs that cost money and set no pass threshold, the workspace has no accessibility tool, and automated checks do not see whether a graph has a text equivalent.
    - Evidence: the skill evaluation task.[^tag-skill]
    - Direction: Name the evaluation suite, its threshold and who approves the paid run; name the accessibility tool, its owner and its place in the Nix shell; require a text alternative for each graph.
18. No criterion proves a second method can be added
    - Severity: low
    - Confidence: possible
    - Section: `# Scope`
    - Failure mode: Without a test double method, git-specific facts such as the hash format or worktree list parsing can leak into the core.
    - Evidence: plan Out of scope bullet 3.
    - Direction: Add a unit criterion that drives the core with a fake method with a different hash format.

# Second pass

## First-pass findings after context

1. Confirmed, confidence changed to likely: decision tree-check-pcma redirects the index and the LFS store and switches fsmonitor off but not the object directory, and a worktree changed after its verdict has unhashed content, so `git add -A` writes new loose blobs, which breaks the plan's git-directory criterion and work/tree-check-port-3txn c2; direction: also redirect object writes and prove it with a "differs" case. The lead reproduced the object writes in a scratch repository (3 objects before, 5 after).
2. Changed to medium, confirmed: decision required-keys-5xmk settles version 1 changed in place, which answers the versioning question but contradicts the contract rule that a breaking change raises the integer;[^layout] no work item changes or exempts that rule. The rest is in findings 19 and 22.
3. Changed to medium, possible: decision derivation-placement-wigl keeps proof as separate fields in `pkg/progress`, which suggests `Stage()` stays, but nothing states it; direction: a criterion that `progress.Stage` and the `status` output are unchanged on a valid bundle.
4. Refuted: decision invalid-bundle-mlma keeps the last valid Snapshot under a banner, and work/cli-snapshot-oj2g c1 tests it; the plan's own success criteria do not mention it.
5. Changed to medium, likely: decision tree-check-pcma checks a removed worktree against the delivered branch and shows "worktree elsewhere", but using-git's cleanup also deletes the branch and a squash merge leaves no branch tree equal to the verdict, so delivered items show "not checked"; direction: compare against the delivered commit's tree recorded at delivery.[^worktree-cleanup]
6. Changed to medium, confirmed: the generated block links the 15 current decisions and 11 work files, each with a team; Dependencies, Sequence and recovery, and Variants sections and a way back from a bad step are still missing.
7. Changed to medium, likely: under the unreleased ruling the CLI and plugin can ship together, but no decision states the rule for later releases; see finding 22.
8. Confirmed, medium: decision vcs-neutral-workflow-4lqm lists create, find, hash, compare and deliver; the `git status` of the entry step and of illustrating-plan fall outside them, so work/vcs-neutral-skills-k3ir c1 fails as written.
9. Confirmed, medium: decision vcs-neutral-workflow-4lqm and work/vcs-neutral-skills-k3ir never name `using-git`.
10. Refuted: decision tree-check-pcma makes the git adapter run the validator's own routine, and work/tree-check-port-3txn c1 tests equal hashes; SHA-256 repositories and line endings remain untested, a low risk.
11. Changed to medium, likely: decision representation-rnat turns raw HTML off, serves diagrams as images and sets a Content Security Policy; still open, the token required on every GET by decision web-delivery-gj26 leaks through `Referer` with no `Referrer-Policy` or cookie, and a tree check is a GET with a side effect.
12. Refuted: decision tree-check-pcma defines matches, differs, worktree elsewhere and not checked, each with the time of the check.
13. Changed to low, confirmed: decision change-detection-pwxh adds new-directory watches, debouncing and polling; still open, CI runs only on ubuntu, the polling interval is unset, and there is no variants section.
14. Changed to low, confirmed: decision typed-roadmap-765n settles the typed roadmap with parity and cycle checks; no work item changes the "never a relation key" rule, and work/library-parity-tz4d does not say parity learns family findings.
15. Confirmed, medium: decision fixme-notes-ft52 makes the marker search an exception, but decision typed-facts-23x3 shows bodies "without parsing their content" while the plan scopes body outlines and decision derivation-placement-wigl creates a `body` package.
16. Changed to low, possible: work/typed-bundle-keys-tx6x c3 requires every fixture to validate, which can collide with fixtures that model a broken input, such as critiquing-plan's `missing-plan-stops-the-run`.
17. Confirmed, severity changed to medium: decision representation-rnat requires WCAG 2.2 AA, but the plan and work/viewer-pages-uakt check only what an automated tool finds, no tool exists in the workspace, and the paid evaluations have no threshold.
18. Refuted: work/tree-check-port-3txn c3 tests the core with fake adapters and a hash made by another method.

## New findings

19. The change's own bundle becomes invalid under its new keys
    - Severity: high
    - Confidence: confirmed
    - Section: `# Scope`
    - Failure mode: After the change ships, `plans/workflow-view` fails its own version 1 schemas: `plan.md` has no `success_criteria`, decisions that answer research questions have no `answers` and may not be edited, and revising-plan log entries need `dispositions`; `serve` shows only findings, and validating-work-package cannot write a close-out whose `success_criterion` names plan ids that do not exist, so the change cannot be closed out by the skills it delivers.
    - Evidence: `plans/workflow-view/plan.md` front matter (checked by the lead: no `success_criteria`); decision required-key-set-aqb3; the write rules.[^layout]
    - Direction: Decide how this bundle and any bundle written before the change move to the new keys, through a one-time exception to decision immutability or a fresh bundle, and put that step in the sequence before the close-out.
20. Two current decisions contradict each other on older bundles
    - Severity: medium
    - Confidence: confirmed
    - Section: Consistency
    - Failure mode: Decision typed-facts-23x3 says older bundles show facts as not recorded, while decision required-keys-5xmk makes the keys required so an older bundle is invalid and decision invalid-bundle-mlma shows only findings; an implementer following typed-facts-23x3 builds a state that never occurs.
    - Evidence: decisions typed-facts-23x3 and required-keys-5xmk.
    - Direction: Supersede typed-facts-23x3 with a decision whose reason matches required-keys-5xmk.
21. The `answers` rule has no trigger a schema can see
    - Severity: medium
    - Confidence: likely
    - Section: `# Scope`
    - Failure mode: `answers` is required "when the decision answers a research question", but nothing in a decision's frontmatter says so, so no `if`/`then` can express it, the two validators can differ or enforce nothing, and parity passes on an empty rule; `dispositions` has a usable trigger in `skill`.
    - Evidence: decisions required-key-set-aqb3 and required-keys-5xmk; the log entry schema.[^log-entry-schema]
    - Direction: Restate the rule as a cross-file check, such as every research question id named by the `answers` of a current decision or listed as open, with its parity case.
22. The version 1 schemas already shipped through the marketplace
    - Severity: medium
    - Confidence: confirmed
    - Section: Dependencies (missing)
    - Failure mode: The marketplace serves the workflow plugin from this repository, and the plugin catalog 6.0.0 release shipped the version 1 schemas, so anyone who installed the plugin from the marketplace may hold bundles that version 1 changed in place breaks silently, against the rule that a breaking change raises the integer; the "unreleased" premise of decisions required-keys-5xmk and vcs-neutral-workflow-4lqm covers the 7.0.0 line, not the 6.0.0 schemas.
    - Evidence: the marketplace entry;[^marketplace] commit 1e93e817 (plugin catalog 6.0.0, pull request #53) is the last change to the verdict schema on `origin/main`, checked by the lead with `git log`; the schema-version rule.[^layout]
    - Direction: Have the operator confirm whether the marketplace channel counts as released; if it does, raise the schema version or record an explicit exception to the layout rule.
23. Decisions have no work item that owns them
    - Severity: medium
    - Confidence: confirmed
    - Section: Work
    - Failure mode: The family page ordered by the roadmap (decision typed-roadmap-765n) appears only in work/dependency-graphs-e5dp, which covers edges; listing undispositioned research corrections (decision research-corrections-2675) is in no viewer item; work/library-derivations-grhm derives proof by method without listing decisions vcs-neutral-workflow-4lqm or tree-check-pcma; no item owns the request that starts a tree check.
    - Evidence: work/viewer-pages-uakt, work/cli-snapshot-oj2g and work/library-derivations-grhm.
    - Direction: Add the missing decisions with a criterion each, and give the tree-check request to one item.
24. Two decisions depend on a deprecated decision
    - Severity: low
    - Confidence: confirmed
    - Section: Consistency
    - Failure mode: Decisions fixme-notes-ft52 and research-corrections-2675 depend on schema-additions-ytau, which required-key-set-aqb3 superseded, so a reader lands on optional keys that no longer hold.
    - Evidence: decisions fixme-notes-ft52 and research-corrections-2675.
    - Direction: Point them at required-key-set-aqb3, through new decisions if settled ones cannot be edited.
25. No work item owns the two-second update
    - Severity: low
    - Confidence: confirmed
    - Section: `# Success criteria`
    - Failure mode: The plan bounds the update end to end, but work/change-detection-wga3 c1 bounds only the watcher and work/workflow-serve-t6to c3 has no limit and no family case, so every work criterion can pass while the plan criterion fails.
    - Evidence: plan success criterion 3; work/workflow-serve-t6to c3.
    - Direction: Give the end-to-end bound, with a family-size case, to work/workflow-serve-t6to.
26. Plan sentences restate decisions and work criteria
    - Severity: low
    - Confidence: confirmed
    - Section: Consistency
    - Failure mode: Objective sentence 3 restates decisions vcs-neutral-workflow-4lqm and tree-check-pcma, and plan criteria 2, 4, 6 and 7 copy work criteria, so the plan drifts when either changes.
    - Evidence: plan Objective and success criteria 2, 4, 6 and 7.
    - Direction: State each observable outcome once in the plan and link the decision instead of its mechanism.

# Could not check

- Whether any evaluation fixture is deliberately invalid: the validator was not run on the fixtures.
- Whether users installed the workflow plugin from the marketplace, and whether the release workflow ran for the 7.0.0 version commit.
- Whether `git gc --auto` or an index refresh during a lookup writes to the git directory in a viewer session.
- Whether `agent-cli workflow serve` is meant to run inside the agent sandboxes, where loopback and file watching differ.
- The deprecated decisions other than family-roadmap-6w4p and schema-additions-ytau were read only for their status.

[^tree-hash]: Tree hash of a worktree, lines 16 to 21

[^verdict-matching]: Verdict matching in preparing-delivery, line 16

[^layout]: Bundle layout and owners of each type, lines 34 to 63

[^cli-workflow]: agent-cli workflow core, lines 178 to 227

[^progress-go]: Progress of a work item, line 77

[^worktree-cleanup]: Worktree cleanup in using-git, lines 25 to 26

[^work-item-schema]: Work item schema, line 10

[^worktree-and-branch]: Worktree and branch of a work item, lines 15 to 40

[^cli-family]: CLI packages instructions, line 5

[^cmd-workflow]: agent-cli workflow command, line 45

[^entry-step]: The entry step, line 11

[^diagram-checking]: Checking diagrams, line 21

[^verdict-template]: Verdict template, line 34

[^verdict-schema]: Verdict schema, line 10

[^packages-agents]: Packages instructions, line 12

[^ci]: CI workflow, line 30

[^plan-bundle]: Reference validator, line 2894

[^parity-test]: Parity suite, line 1

[^tag-skill]: Skill tasks, line 105

[^marketplace]: Plugin marketplace, line 53

[^log-entry-schema]: Log entry schema, line 3
