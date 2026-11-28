# Delivery modes

The project's `delivery.mode` setting decides which files the skill writes. It has no default: a missing or unknown value is a blocker, because the mode decides what a delivery consists of. Report the missing setting and stop; never guess it from a remote or from a hosting tool the invoker mentioned.

| Mode | What delivery means | Files written |
| --- | --- | --- |
| `trunk` | The commit goes straight to the default branch. | `commit-messages/*.md` only |
| `branch` | The branch is pushed and stays for a person to integrate. | `commit-messages/*.md` only |
| `pull-request` | The branch is pushed and a pull request is opened for review. | `commit-messages/*.md`, `pull-request.md`, optional `comments/*.md` |

A pull request description and inline comments are anchored to a pull request, so the two modes without one write neither, even when the implementation notes hold decision notes. In those modes the decisions go into the commit message body.

When no version control serves the work, no pull request can exist, so every mode writes only the commit messages, without `branch` and with the decisions in their bodies. Say so in the report. The files are written and nothing is applied.

The mode changes only what is written. The commit goes to the version-control skill of the work repository, such as **using-git**, when one is installed, and a push or a pull request goes to **using-github** or **using-gitlab**, only when the user asks. A push to the default branch must be named by the user even in trunk mode.

A delivery that changes mode between runs is rewritten for the new mode. A file the new mode does not call for is left alone and reported, because deleting a delivery file is the invoker's decision.
