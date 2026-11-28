# The delivery files

## Contents

- Where they live
- The commit message
- The order of the commits
- Limits
- Rerunning

## Where they live

Under `deliveries/<work-id>/` in the change's plan directory, where `<work-id>` is the work file's name without `.md`. The files describe the content of a delivery and apply nothing: the commit goes to the version-control skill of the work repository, such as **using-git**, when one is installed, and a push, a pull request and inline comments go to **using-github** or **using-gitlab**, each only when the user asks. [handoff.md](handoff.md) names what each of them takes, and [pull-request-and-comments.md](pull-request-and-comments.md) has the rules for the description and the comments.

| File | Type | Schema | Written when |
| --- | --- | --- | --- |
| `commit-messages/<slug>-<suffix>.md` | `Workflow Commit Message` | `workflow/commit-message/1` | Every delivery mode, one file for each commit |
| `pull-request.md` | `Workflow Pull Request Description` | `workflow/pull-request/1` | The delivery mode is pull-request |
| `comments/<suffix>.md` | `Workflow Inline Comment` | `workflow/inline-comment/1` | Optional, in pull-request mode |

Each schema extends the shared header of **recording-handoff** and is in `assets/schemas/` of this skill, beside the templates in `assets/templates/`. `generated.by` is `preparing-delivery/<version>`, and the files carry no `verified` entry because the skill wrote them. `<version>` is the `version` field of the `plugin.json` of the plugin that ships this skill (read it, do not guess). Every `generated.at` comes from the system clock: run `date -u +%Y-%m-%dT%H:%M:%SZ` and use its output; never invent, round or copy a time from another file. A string value that contains a colon followed by a space, a quote or a leading special character is written in single quotes in the frontmatter; a pull request `title` such as `feat: add retry limit` needs them. Every directory except `diagrams/` has a generated index, so `deliveries/`, `deliveries/<work-id>/`, `commit-messages/` and `comments/` each get one: regenerate them with the **recording-handoff** script after writing.

## The commit message

Keys beyond the header: `work` (concept ID of the work item), `branch` (the worktree's branch, from the implementation notes, absent when the notes have none), and `follows` and `paths`, which set the order of the commits. The slug of the file name comes from the subject line.

The body of the file is the message. Subject line first, in the convention the project sets, else the conventional commit form of **using-git**, at most 72 characters. A blank line, then plain sentences that state the durable reasoning: why the change exists, the choices that shaped it, each with its decision ID and a one-line claim, and the plan link. Test output, task lists, progress and the acceptance criteria stay out; they change or belong to the pull request.

A code comment is suggested only where the code cannot show the reason, as a last line `Suggested code comment (<path>:<line>): ...`. It is a proposal for the implementer. The skill edits no code.

The plan link is a URL only when the repository's `resource` is a browsable URL for files, that is an `https://` URL of a hosted repository. Otherwise write the repository name and the path `plans/<change>/plan.md`, for example `project: plans/greeting-locale/plan.md`. Never write a file URL or a bare repository URL.

## The order of the commits

A delivery is one commit unless the invoker or the implementation notes ask for more, such as a rename that applies before the main change. Each commit gets one file, and the files form one chain:

- The first message has no `follows`. Each later message names the concept ID of the message directly before it in `follows`, such as `deliveries/<work-id>/commit-messages/<slug>-<suffix>`.
- Each message except the last names `paths`: the repository paths that its commit takes as they stand in the worktree. A rename names its old and its new path. A path is in one commit only.
- The last message names no `paths` and commits the rest of the worktree, so the last commit holds the content that the verdict checked.

The order lives only in `follows`: never in a number in a file name or a key, and never in the file times. A commit holds whole files, so a change to one file stays in one commit. The validator checks the chain and the paths, and the index of `commit-messages/` lists the messages in commit order.

## Limits

- Commit subject: at most 72 characters.
- Pull request description body: under about 3,500 characters. Hosts reject long descriptions, and the margin leaves room for what the host adds. Count with `wc -m`, and shorten by cutting detail from the sections, never by dropping the criteria.
- Inline comment: three sentences.

## Rerunning

The delivery files describe the current tree, so a rerun replaces them in place, and version control keeps the history. A rerun with another split keeps one chain: a new message `follows` the message before it, the message after it then `follows` the new one, and the run reports a message that the new split no longer needs, because deleting a delivery file is the invoker's decision. A comment is matched by its `marker`: update the file that has it, set `line` and `path` again, and never write a second file with one marker. A comment whose marker no longer applies gets `status: deprecated` and stays, so the report can tell the user to retire it on the host. Preserve unknown frontmatter keys and update `generated.at` on every edit.
