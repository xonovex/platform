#!/usr/bin/env bash
# Fails when the text of a skill names a version-control command. Evaluation
# fixtures, sources.json and eval-*.json stay unread, because they may record
# commands as data. A command is a tool name followed by one of its
# subcommands, so the method value git and the skill name using-git pass.
set -euo pipefail
shopt -s globstar nullglob

root="${1:?usage: check-vcs-commands.sh <skills-dir>}"

files=()
for file in "$root"/*/SKILL.md "$root"/*/references/** "$root"/*/assets/templates/** "$root"/*/assets/schemas/**; do
  [ -f "$file" ] && files+=("$file")
done
if [ "${#files[@]}" -eq 0 ]; then
  echo "No skill text found under $root" >&2
  exit 1
fi

before='(^|[^[:alnum:]_./-])'
after='([^[:alnum:]_-]|$)'
options='([[:space:]]+(-C|-c)[[:space:]]+[^[:space:]]+|[[:space:]]+--?[[:alnum:]-]+(=[^[:space:]]+)?)*[[:space:]]+'
git_commands='add|am|apply|archive|bisect|blame|branch|bundle|cat-file|checkout|cherry-pick|clean|clone|commit|config|describe|diff|diff-tree|fetch|for-each-ref|format-patch|gc|grep|hash-object|init|lfs|log|ls-files|ls-remote|ls-tree|merge|merge-base|mv|notes|patch-id|prune|pull|push|range-diff|read-tree|rebase|reflog|remote|reset|restore|rev-list|rev-parse|revert|rm|shortlog|show|show-ref|sparse-checkout|stash|status|submodule|switch|symbolic-ref|tag|update-index|update-ref|worktree|write-tree'
hg_commands='add|addremove|annotate|bookmarks?|branch|branches|ci|clone|commit|diff|export|graft|histedit|id|identify|import|init|log|merge|phase|pull|push|rebase|remove|revert|root|shelve|st|status|strip|summary|tag|up|update'
jj_commands='abandon|bookmark|commit|describe|diff|edit|file|git|log|new|op|rebase|resolve|restore|show|split|squash|st|status|workspace'
svn_commands='add|blame|checkout|ci|cleanup|co|commit|copy|cp|delete|diff|export|import|info|log|merge|mkdir|move|mv|propset|resolve|revert|st|status|switch|up|update'

pattern="${before}(git${options}(${git_commands})|hg${options}(${hg_commands})|jj${options}(${jj_commands})|svn${options}(${svn_commands}))${after}"
pattern="${pattern}|${before}GIT_[A-Z][A-Z_]*|Bash\((git|hg|jj|svn)[: ]"

if grep -nHE "$pattern" "${files[@]}"; then
  echo 'These lines name a version-control command. Name an operation of the version-control reference of recording-handoff instead, and keep the command in the version-control skill that serves it.' >&2
  exit 1
fi
echo "No version-control command in ${#files[@]} files under $root"
