# Ready now

* [Key migration of the bundles in this repository](key-migration-672g.md) - Every bundle in this repository gains the new keys under the unchanged schemas, in revertible key-only commits.
* [Evaluation baselines of the changed skills](skill-eval-baselines-g2wf.md) - The trigger and output evaluations of every skill this change touches are recorded on the migrated fixtures before any skill changes.
* [Typed bundle keys in the skills and both checkers](typed-bundle-keys-tx6x.md) - The skills write the required keys, and the reference validator and shared-workflow-go enforce each new rule together, with parity cases.
* [Typed family roadmap](typed-roadmap-okbb.md) - recording-handoff owns a Workflow Roadmap type, both checkers enforce its family rules, and a fixture family and an evaluation case prove them.
* [Typed model and key contract](library-parity-tz4d.md) - shared-workflow-go decodes every new key and the roadmap into its typed model and holds the list of keys it reads.
* [Library derivations of the skills' rules](library-derivations-grhm.md) - shared-workflow-go derives proof, next steps, traces, provenance, activity and body outlines as pure functions.
* [Version-control operations in the workflow skills](vcs-neutral-skills-k3ir.md) - recording-handoff defines the version-control operations, using-git serves them for git, an invoker or nobody may serve them instead, and a repository check keeps commands out of the workflow skills.
* [Pooled comparison of the skill evaluations](pooled-eval-comparison-qjqz.md) - agent-eval compares a run with its baseline by the pooled with-skill pass rate at one-sided 95 percent confidence, and every skill this change touches is compared on six runs within the operator cap.
* [Snapshot of a bundle in agent-cli](cli-snapshot-oj2g.md) - The agent-cli workflow core checks the schema contract, builds one Snapshot with phases and attention and keeps the last valid one.
* [Change detection port](change-detection-wga3.md) - agent-cli learns of bundle changes through a port with a watching adapter on Linux and macOS and a polling adapter.
* [Tree check port with a git adapter](tree-check-port-3txn.md) - agent-cli checks a verdict against its worktree or its delivered change through a version-control port whose git adapter writes nothing.
* [The workflow serve command](workflow-serve-t6to.md) - agent-cli workflow serve runs a loopback server with an instance session that pushes changes to open pages and keeps every file response inert.
* [Viewer pages](viewer-pages-uakt.md) - The server renders the overview, a page per type, a page per document, a family page and a findings page from the Snapshot.
* [Dependency graphs](dependency-graphs-e5dp.md) - The work page and the family page draw their dependencies as inline SVG laid out in Go, each with an equivalent text list.
* [A run in progress from the changes the server saw](run-in-progress-mark-zesa.md) - The Snapshot marks a run in progress only after a bundle file changed between two reads of the server, so a fresh checkout shows no mark.
* [Typed acceptance of a failed criterion](typed-acceptances-cjkl.md) - A settled decision accepts failed or blocked criteria in a typed key that both checkers validate and that status and the viewer show as accepted.
* [Quoted hashes in the evaluation fixtures](fixture-hashes-43sa.md) - The fixture verdicts hold their worktree hash as text, and the output baselines of the skills whose fixtures change are recorded again.
