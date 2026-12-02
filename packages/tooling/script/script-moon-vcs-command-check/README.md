# script-moon-vcs-command-check

`check-vcs-commands.sh SKILLS_DIR` fails when the text of a skill names a version-control command: a `git`, `hg`, `jj` or `svn` subcommand, a `GIT_` variable, or a `Bash(git` permission. It reads `SKILL.md`, the references and the templates and schemas of the assets of each skill, and leaves evaluation fixtures unread, because they may record commands as data. The `vcs-command-check` task of `plugin-workflow` runs it, so a workflow skill names an operation of the version-control reference of `recording-handoff` instead.
