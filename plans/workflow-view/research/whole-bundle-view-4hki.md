---
type: Workflow Research
schema: workflow/research/1
title: Whole-bundle view facts
description: Researched what a read-only view of a whole Workflow bundle must show and how to build it; the largest gap is that critique findings, dispositions and plan success criteria exist only as body text.
generated: {by: researching-change/7.0.0, at: 2026-11-25T20:52:55Z}
subject: A read-only, live terminal view of everything a Workflow bundle or family holds, built on shared-workflow-go and agent-cli.
kind: feature
roles:
  - workflow-skills
  - workflow-library
  - agent-cli-host
  - status-presentation
  - artifact-presentation
  - design-review
questions:
  - id: view-home
    text: Where does the view live and which outputs does it have?
  - id: typed-facts
    text: Does the view read only typed frontmatter for what it counts, sorts, filters or links, and show body sections verbatim?
  - id: schema-evolution
    text: Are the new frontmatter keys optional additions to the current schema versions, or new schema versions?
  - id: schema-additions
    text: Which frontmatter keys do the skills add so that the view needs no prose parsing?
  - id: tree-check
    text: How does the view check that a verdict still describes the worktree?
  - id: change-detection
    text: How does the view notice that the bundle changed?
  - id: tui-framework
    text: Which Go library draws the interactive view?
  - id: derivation-placement
    text: Which derivations belong in shared-workflow-go and which in the agent-cli core?
  - id: invalid-bundle
    text: What does the view show while the bundle has a failing finding?
  - id: representation
    text: Which screens and status encoding does the view use?
  - id: family-roadmap
    text: How does the view show a family and its roadmap.md?
skills_to_consult:
  - applying-hexagonal-architecture
  - applying-orthogonality
  - authoring-tests
sources:
  - id: layout
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/layout.md
    title: Bundle layout and owners of each type
  - id: handoff-skill
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/SKILL.md
    title: recording-handoff skill
  - id: frontmatter
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/frontmatter.md
    title: Frontmatter rules
  - id: ids-rules
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/references/ids-and-write-rules.md
    title: Names and write rules
  - id: closeout-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-package/assets/schemas/close-out.schema.json
    title: Close-out schema
  - id: closeout-template
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-package/assets/templates/close-out.md
    title: Close-out template
  - id: critique-template
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/critiquing-plan/assets/templates/critique.md
    title: Critique template
  - id: passes
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/critiquing-plan/references/passes.md
    title: Critique passes
  - id: findings-ref
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/critiquing-plan/references/findings.md
    title: Critique findings
  - id: dispositions
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/revising-plan/assets/templates/dispositions.md
    title: Dispositions template
  - id: inputs
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/revising-plan/references/inputs.md
    title: Inputs of revising-plan
  - id: plan-template
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/recording-handoff/assets/templates/plan.md
    title: Plan template
  - id: verdict-file
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/references/verdict-file.md
    title: Verdict file
  - id: tree-hash
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/validating-work-item/references/tree-hash.md
    title: Tree hash of a worktree
  - id: preconditions
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/implementing-work-item/references/preconditions.md
    title: Preconditions of implementing-work-item
  - id: consolidation
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/settling-questions/assets/templates/consolidation.md
    title: Consolidation template
  - id: research-file
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/researching-change/references/research-file.md
    title: Research file reference
  - id: research-template
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/researching-change/assets/templates/research.md
    title: Research template
  - id: inline-comment-schema
    resource: xonovex-platform@d9fe8af9:packages/runtime/plugin/plugin-workflow/skills/preparing-delivery/assets/schemas/inline-comment.schema.json
    title: Inline comment schema
  - id: library-agents
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/AGENTS.md
    title: shared-workflow-go instructions
  - id: model-go
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/workflow/model.go
    title: Workflow model
  - id: progress-go
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/progress/progress.go
    title: Progress of a work item
  - id: loader-go
    resource: xonovex-platform@d9fe8af9:packages/library/shared-workflow-go/pkg/loader/loader.go
    title: Bundle loader
  - id: cli-workflow
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-cli-go/internal/workflow/workflow.go
    title: agent-cli workflow core
  - id: cli-arch
    resource: xonovex-platform@d9fe8af9:packages/tooling/cli/agent-cli-go/internal/arch/architecture_test.go
    title: agent-cli architecture tests
  - id: oshost
    resource: xonovex-platform@d9fe8af9:packages/library/shared-launch-go/pkg/oshost/oshost.go
    title: Operating-system host
  - id: few-review
    resource: http://www.uxmatters.com/mt/archives/2007/04/book-review-information-dashboard-design.php
    title: Review of Information Dashboard Design
  - id: nng-dashboards
    resource: https://www.nngroup.com/articles/dashboards-preattentive/
    title: Dashboards, making charts and graphs easier to understand
  - id: nng-disclosure
    resource: https://www.nngroup.com/articles/progressive-disclosure/
    title: Progressive disclosure
  - id: govuk-tasks
    resource: https://design-system.service.gov.uk/patterns/complete-multiple-tasks/
    title: GOV.UK complete multiple tasks pattern
  - id: govuk-tag
    resource: https://design-system.service.gov.uk/components/tag/
    title: GOV.UK tag component
  - id: carbon-status
    resource: https://carbondesignsystem.com/patterns/status-indicator-pattern/
    title: Carbon status indicator pattern
  - id: wcag-color
    resource: https://www.w3.org/WAI/WCAG22/Understanding/use-of-color.html
    title: WCAG 2.2 Understanding use of color
  - id: no-color
    resource: https://no-color.org
    title: NO_COLOR
  - id: clig
    resource: https://clig.dev/
    title: Command Line Interface Guidelines
  - id: gh-cli-a11y
    resource: https://github.blog/engineering/user-experience/building-a-more-accessible-github-cli/
    title: Building a more accessible GitHub CLI
  - id: coding-horror
    resource: https://blog.codinghorror.com/on-our-project-were-always-90-done/
    title: On our project, we're always 90% done
  - id: shape-up
    resource: https://basecamp.com/shapeup/3.4-chapter-13
    title: Shape Up, show progress
  - id: hairballs
    resource: https://cambridge-intelligence.com/how-to-fix-hairballs/
    title: How to fix hairballs
  - id: activity-feeds
    resource: https://www.saasui.design/blog/saas-activity-feed-audit-log-ux-patterns
    title: Activity feed and audit log patterns
  - id: nygard
    resource: https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions
    title: Documenting architecture decisions
  - id: aws-adr
    resource: https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html
    title: AWS ADR process
  - id: uk-uncertainty
    resource: https://www.gov.uk/government/publications/explaining-uncertainty-in-uk-intelligence-assessment/explaining-uncertainty-in-uk-intelligence-assessment
    title: Explaining uncertainty in UK intelligence assessment
  - id: phia
    resource: https://www.gov.uk/government/publications/phia-common-analytical-standards/phia-common-analytical-standards
    title: PHIA common analytical standards
  - id: sarif
    resource: https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/sarif-v2.1.0-errata01-os-complete.html
    title: SARIF 2.1.0
  - id: cox-matrices
    resource: https://econpapers.repec.org/RePEc:wly:riskan:v:28:y:2008:i:2:p:497-512
    title: What's wrong with risk matrices
  - id: nasa-trace
    resource: https://swehb.nasa.gov/display/SWEHBVB/SWE-052+-+Bidirectional+Traceability+Between+Higher+Level+Requirements+and+Software+Requirements
    title: NASA SWE-052 bidirectional traceability
  - id: c2pa-ux
    resource: https://spec.c2pa.org/specifications/specifications/2.2/ux/UX_Recommendations.html
    title: C2PA UX recommendations
  - id: bubbletea
    resource: https://github.com/charmbracelet/bubbletea
    title: Bubble Tea
  - id: teatest
    resource: https://pkg.go.dev/github.com/charmbracelet/x/exp/teatest
    title: teatest
  - id: tview
    resource: https://pkg.go.dev/github.com/rivo/tview
    title: tview
  - id: fsnotify
    resource: https://github.com/fsnotify/fsnotify
    title: fsnotify
page_corrections:
  - id: p1
    page: researching-change
    text: "the template frontmatter says `generated.by: researching-change/<version>`, but its fill-in rules and `references/research-file.md` say `researching/<version>` and `skill: researching`."
---

# Bottom line

A view of a whole bundle is feasible on the existing library, but three facts a person needs most exist only as body text: plan success criteria, critique findings and the dispositions of findings and FIXME notes. A reliable view therefore starts with optional typed keys in the skills' schemas, not with parsing prose. The second risk is false trust: a verdict counts as proof only when it is independent, passes every criterion and still matches the worktree, and the library's stage today ignores the source and the tree hash. Checking the tree hash with the validator's own routine runs git and writes to the LFS store of this repository unless the store is redirected.

# Observed

## Repositories read

- xonovex-platform at d9fe8af9: `git rev-parse --short HEAD`, the schemas listed with a Python script over `skills/*/assets/schemas/*.json`, and the template headings with `grep -E '^#{1,2} '` over `skills/*/assets/templates/*.md`.

## workflow-skills

- A bundle holds twelve typed document types: plan, decision, work item, log entry, research, critique, implementation notes, verdict, commit message, pull request description, inline comment and close-out record.[^layout]
- The `diagrams/` directory holds non-markdown sources and images, and a family directory holds a `roadmap.md` that is outside the contract.[^layout]
- Plan, decision, work item and log entry are shared types, and a new key on a shared type is added in recording-handoff because it must be valid for every writer.[^layout][^handoff-skill]
- Unknown frontmatter keys are valid and must survive every edit.[^frontmatter]
- Plan success criteria are body bullets under `# Success criteria`, without ids.[^plan-template]
- A close-out criterion is free text with a status of met, gated or open.[^closeout-schema]
- The close-out body holds Independence, Blockers and gates, the decision register and Follow-up seeds as sections, not keys.[^closeout-template]
- Critique findings are a numbered body list with Severity, Confidence, Section, Failure mode, Evidence and Direction lines; the second pass reports confirmed, changed or refuted for each first-pass finding.[^critique-template][^passes]
- A refuted finding stays in the record, and the owners may disagree with the refutation.[^passes]
- A critique carries no `verified` entry and no `human:` actor.[^findings-ref]
- Dispositions of FIXME notes, critique findings and research corrections exist only as a table in the body of revising-plan's log entry, with Applied, Partly applied, Not applied or Sent to settling-questions.[^dispositions]
- The FIXME search excludes `log/`, and a note in an append-only file stays after its disposition.[^inputs]
- The settling-questions consolidation is written only into the reply, never into a file.[^consolidation]
- A verdict is replaced by the next validation of the same item, so an item has one verdict at a time.[^verdict-file]
- A dependency counts as done only when its verdict has every result `pass` and a source other than `self-check`.[^preconditions]
- The tree hash is `git add -A` into a temporary index followed by `git write-tree`, and a clean worktree gives the same value as `HEAD^{tree}`.[^tree-hash]
- An inline comment names no decision.[^inline-comment-schema]
- A slug is up to 48 characters, and research question ids are kebab-case.[^ids-rules][^research-file]

## workflow-library

- The library returns a model only when no finding fails.[^library-agents]
- The model accepts exactly one schema version per known type; another version is a finding, and a document of an unknown type stays out of the model.[^model-go]
- `Stage` returns delivery-prepared, validated, failing, implemented or defined, and ignores the verdict source and the tree hash.[^progress-go]
- The loader reads only `.md` files.[^loader-go]

## agent-cli-host

- `workflow status` marks a bundle valid only when it yields a model.[^cli-workflow]
- `internal/cmd` may import only cobra, the launch, plugin and workflow cores and a few named identifiers.[^cli-arch]
- The host keeps its terminal handles private and exposes `IsTerminal`; `Capture` and `Output` take no environment, and `Run` with an environment is attached to the terminal.[^oshost]

## status-presentation

- A dashboard fits one screen, and highlighting too much makes nothing stand out.[^few-review]
- Color does not encode quantity, and color plus shape is stronger than either alone.[^nng-dashboards]
- Progressive disclosure works best with two levels.[^nng-disclosure]
- The GOV.UK task list allows any order, uses as few statuses as possible, and keeps red for errors.[^govuk-tasks][^govuk-tag]
- More than five or six status indicators overwhelm users.[^carbon-status]
- Color must not be the only means of conveying information.[^wcag-color]
- `NO_COLOR`, when set and not empty, disables ANSI color.[^no-color]
- Color is disabled when the output is not a TTY or `TERM=dumb`, and there is no animation off a TTY.[^clig]
- The GitHub CLI uses the 16 ANSI colors and dropped its braille spinner for screen readers.[^gh-cli-a11y]
- Percent complete without a written list of remaining work has no basis.[^coding-horror]
- A dot that does not move on a hill chart is a raised hand.[^shape-up]
- Large graphs become hairballs that need filtering.[^hairballs]
- Each activity line says who did what to which object, and routine events recede.[^activity-feeds]

## artifact-presentation

- A decision record is append-only and a superseded record keeps its file with a pointer to its successor.[^nygard][^aws-adr]
- The decision log is skimmed by headline, and each record is read in full for depth.[^aws-adr]
- Likelihood and confidence are independent judgements.[^uk-uncertainty]
- Judgements based on information are kept apart from those based on assumptions, and critical gaps are named.[^phia]
- SARIF keeps a finding's level, its rank, its baseline state and its suppression status with a justification as separate fields.[^sarif]
- Risk matrices can rate a smaller risk higher and rate the same risk differently between users.[^cox-matrices]
- Traceability lists each requirement once with an id and shows links both ways.[^nasa-trace]
- A valid provenance needs no extra badge, and labelling only some content as generated invites an implied-truth effect.[^c2pa-ux]
- Bubble Tea separates Model, Update and View, and Update and View are plain functions.[^bubbletea]
- teatest compares a program's output with golden files and is experimental.[^teatest]
- tview keeps state inside its widgets, and updates from other goroutines go through `QueueUpdate`.[^tview]
- fsnotify does not watch subdirectories, has no polling backend, and fails with watch limits.[^fsnotify]

## design-review

- An independent reviewer ran the tree-hash routine with a temporary index in scratch repositories with LFS files: the hash equalled the validator's and no git object was written, but the LFS clean filter wrote under `.git/lfs/` and the modification times of existing objects changed.[^tree-hash]
- The same review found that a first design showed a self-check result beside a verdict result for each criterion, which no file holds.[^verdict-file]

## Re-checked

- `Stage` ignores the verdict source and hash: checked on the library side at `pkg/progress/progress.go`, lines 77 to 98.
- One schema version per type: checked at `pkg/workflow/model.go`, lines 1 to 5.
- `blocks` on a decision names decisions: checked in `decision.schema.json` with a Python script.
- `commandImports` of agent-cli: checked at `internal/arch/architecture_test.go`, lines 392 to 405.
- The tree-hash LFS writes: not re-checked by the lead; the reviewer's run is the only evidence.

# Inference

- Inference: a view that counts or links critique findings, dispositions or success criteria from body text breaks when a writer departs from the template, from the facts that these exist only as body text and that the templates are not enforced by a schema.
- Inference: the view must derive "proven" from the verdict source, every result and the tree hash, from the precondition rule for a done dependency and the fact that `Stage` ignores the source and the hash.
- Inference: new keys must be optional additions without a schema version change, because the library rejects any other version and bundles of the current version exist.
- Inference: the tree check must run only on demand, with the LFS store redirected, because the validator's routine writes to `.git/lfs/` and runs repository filters.
- Inference: watching the bundle is enough for live updates, and a worktree is checked on demand, because fsnotify does not watch subdirectories and the worktree is not part of the bundle.
- Inference: a live view needs the last valid state while a skill writes files, because the library returns no model while any finding fails.
- Inference: phase and "needs you" are view rules, and proof, next step, trace, provenance and activity are facts other consumers can reuse, from the library's role as a read-only interface and the reviewer's finding that phase and attention combine the other derivations.
- Inference: Bubble Tea fits the CLI's pure-core rule better than tview or gocui, because its Update and View are plain functions.
- Inference: the TUI runner and the file watcher must be leaves wired in `cmd/agent-cli`, because `internal/cmd` may import only the listed cores and the host keeps its terminal handles private.

# Unknowns

- Whether `-c lfs.storage=<temporary directory>` with `core.fsmonitor=false` stops every write under `.git/` during the tree check.
- The cost of `git add -A` into an empty index on a large worktree.
- How Bubble Tea behaves with screen readers.
- Whether two-pass critique outcomes and dispositions appear together in any existing viewer; no source described one.

# Open decisions

| Id                     | Question                                                                                                                | Options                                                                                                                                                                                                                                                                                                       | Recommendation                                                                                                                                          |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `view-home`            | Where does the view live and which outputs does it have?                                                                | `agent-cli workflow view` with text, JSON, line and TUI outputs; a separate binary; a web page                                                                                                                                                                                                                | Inference: agent-cli, one Snapshot rendered by four output adapters, because the CLI already reads bundles and plugin schemas.                          |
| `typed-facts`          | Does the view read only typed frontmatter for what it counts, sorts, filters or links, and show body sections verbatim? | Typed keys only, prose verbatim; parse the template body                                                                                                                                                                                                                                                      | Inference: typed keys only, because the templates are not enforced.                                                                                     |
| `schema-evolution`     | Are the new keys optional additions to the current schema versions, or new schema versions?                             | Optional additions; new versions                                                                                                                                                                                                                                                                              | Inference: optional additions, because the library rejects other versions and existing bundles must stay readable.                                      |
| `schema-additions`     | Which frontmatter keys do the skills add?                                                                               | Plan `success_criteria`; decision `answers`; log entry `dispositions` with `touched`; critique `findings` with severity, confidence, pass, review, section, failure mode, evidence and direction; close-out `source`, `success_criterion`, `blockers`, `seeds`; notes `self_check`; inline comment `decision` | Inference: all of them, with recording-handoff owning the shared types and one validator rule and parity case for each new reference.                   |
| `tree-check`           | How does the view check that a verdict still describes the worktree?                                                    | On-demand git routine with a temporary index and LFS store; a pure Go hash; no check                                                                                                                                                                                                                          | Inference: on-demand git routine, because it equals the validator's hash; compare with the delivered branch tree when the worktree is gone.             |
| `change-detection`     | How does the view notice that the bundle changed?                                                                       | fsnotify on each bundle directory with a polling fallback; polling only                                                                                                                                                                                                                                       | Inference: fsnotify with a polling fallback, because fsnotify fails on network file systems and watch limits.                                           |
| `tui-framework`        | Which Go library draws the interactive view?                                                                            | Bubble Tea; tview; gocui                                                                                                                                                                                                                                                                                      | Inference: Bubble Tea, because Update and View are pure and testable without a terminal.                                                                |
| `derivation-placement` | Which derivations belong in shared-workflow-go and which in the agent-cli core?                                         | Facts in the library and view rules in the CLI; everything in the library; everything in the CLI                                                                                                                                                                                                              | Inference: proof state in `progress`, and `next`, `trace`, `provenance`, `activity` and `body` in the library; `phase` and `attention` in the CLI core. |
| `invalid-bundle`       | What does the view show while the bundle has a failing finding?                                                         | Keep the last valid state, marked out of date, with the findings; show only the findings                                                                                                                                                                                                                      | Inference: keep the last valid state, because a skill run passes through invalid states.                                                                |
| `representation`       | Which screens and status encoding does the view use?                                                                    | Task-list overview, a needs-you list, a screen per type and per item, words with color, counts not percents; a kanban board; a dependency graph                                                                                                                                                               | Inference: the task-list overview with screens per type, from the dashboard, task-list, color and progress sources.                                     |
| `family-roadmap`       | How does the view show a family and its roadmap.md?                                                                     | One line per bundle with the roadmap shown verbatim; a roadmap schema                                                                                                                                                                                                                                         | Inference: one line per bundle and the roadmap verbatim, because recording-handoff keeps the roadmap outside its contract.                              |

# Corrections

- researching-change: the template frontmatter says `generated.by: researching-change/<version>`, but its fill-in rules and `references/research-file.md` say `researching/<version>` and `skill: researching`.[^research-template][^research-file]

# Not checked

- No library or CLI test, no validator run and no TUI prototype was run for this research.
- The tree-hash behavior with LFS rests on the reviewer's scratch repositories, not on a run by the lead.
- The web sources marked unconfirmed by the explorers (Few's full list of pitfalls, Shneiderman's paper text, ICD 203, Linear and Jira details) are not cited.

[^layout]: Bundle layout and owners of each type, lines 5 to 75

[^handoff-skill]: recording-handoff skill, line 46

[^frontmatter]: Frontmatter rules, lines 98 to 100

[^ids-rules]: Names and write rules, line 7

[^closeout-schema]: Close-out schema, the `criteria` property

[^closeout-template]: Close-out template, lines 31 to 93

[^critique-template]: Critique template, lines 20 to 45

[^passes]: Critique passes, lines 31 to 35

[^findings-ref]: Critique findings, line 58

[^dispositions]: Dispositions template, lines 8 to 21

[^inputs]: Inputs of revising-plan, lines 18 to 26

[^plan-template]: Plan template, lines 38 to 40

[^verdict-file]: Verdict file, line 42

[^tree-hash]: Tree hash of a worktree, lines 16 to 21

[^preconditions]: Preconditions of implementing-work-item, line 31

[^consolidation]: Consolidation template, line 3

[^research-file]: Research file reference, lines 28 to 63

[^research-template]: Research template, line 83

[^inline-comment-schema]: Inline comment schema, lines 3 to 12

[^library-agents]: shared-workflow-go instructions, line 7

[^model-go]: Workflow model, lines 1 to 5

[^progress-go]: Progress of a work item, lines 11 to 98

[^loader-go]: Bundle loader, line 71

[^cli-workflow]: agent-cli workflow core, lines 71 to 77

[^cli-arch]: agent-cli architecture tests, lines 392 to 405

[^oshost]: Operating-system host, lines 38 to 40, 229, 261 and 303

[^few-review]: Review of Information Dashboard Design

[^nng-dashboards]: Dashboards, making charts and graphs easier to understand

[^nng-disclosure]: Progressive disclosure

[^govuk-tasks]: GOV.UK complete multiple tasks pattern

[^govuk-tag]: GOV.UK tag component

[^carbon-status]: Carbon status indicator pattern

[^wcag-color]: WCAG 2.2 Understanding use of color

[^no-color]: NO_COLOR

[^clig]: Command Line Interface Guidelines

[^gh-cli-a11y]: Building a more accessible GitHub CLI

[^coding-horror]: On our project, we're always 90% done

[^shape-up]: Shape Up, show progress

[^hairballs]: How to fix hairballs

[^activity-feeds]: Activity feed and audit log patterns

[^nygard]: Documenting architecture decisions

[^aws-adr]: AWS ADR process

[^uk-uncertainty]: Explaining uncertainty in UK intelligence assessment

[^phia]: PHIA common analytical standards

[^sarif]: SARIF 2.1.0

[^cox-matrices]: What's wrong with risk matrices

[^nasa-trace]: NASA SWE-052 bidirectional traceability

[^c2pa-ux]: C2PA UX recommendations

[^bubbletea]: Bubble Tea

[^teatest]: teatest

[^tview]: tview

[^fsnotify]: fsnotify
