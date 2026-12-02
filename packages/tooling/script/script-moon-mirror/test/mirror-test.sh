#!/usr/bin/env bash
# Runs the mirror scripts against fixture repositories that each case builds in a
# temporary directory: a source repository standing for drodan-platform and a
# workspace repository holding a mirror package. The cases FAULT_* are the four
# seeded faults; each one must fail exactly its own case.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
kit="$(dirname "$here")"
fixture_source="$here/fixtures/source"
workspace_root="$(cd "$kit/../../../.." && pwd)"

export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME=fixture GIT_COMMITTER_EMAIL=fixture@example.invalid
for variable in $(git rev-parse --local-env-vars 2>/dev/null); do
  unset "$variable"
done

root="$(mktemp -d)"
trap 'rm -rf "$root"' EXIT

status=0
out=""
err=""

run() {
  set +e
  "$@" >"$root/out" 2>"$root/err"
  status=$?
  set -e
  out="$(<"$root/out")"
  err="$(<"$root/err")"
}

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  exit 1
}

assert_status() {
  [ "$status" -eq "$1" ] || fail "$2: expected exit $1, got $status; stderr: $err"
}

assert_stderr_is() {
  [ "$err" = "$1" ] || fail "$2: stderr differs
expected: $1
actual:   $err"
}

assert_stdout_is() {
  [ "$out" = "$1" ] || fail "$2: stdout differs
expected: $1
actual:   $out"
}

sha_of() {
  sha256sum "$1" | cut -d' ' -f1
}

# Every file with its bytes and mtime, so a rerun that rewrites anything shows.
snapshot() {
  (cd "$1" && find . -type f -printf '%p %T@ %s\n' | sort)
}

# sets: T, src, ws, pkg, c1, c2
make_world() {
  T="$root/$1"
  src="$T/drodan/drodan-platform"
  ws="$T/xonovex/xonovex-platform"
  pkg="$ws/packages/asset/asset-fixture"
  mkdir -p "$src" "$pkg"
  cp -R "$fixture_source/." "$src/"
  mkdir -p "$src/brand"
  printf 'bin\000ary\r\nbytes\377\n' >"$src/brand/data.bin"
  git -C "$src" init -q -b main
  git -C "$src" add -A
  git -C "$src" commit -q -m first
  c1="$(git -C "$src" rev-parse HEAD)"
  printf 'second line\n' >>"$src/brand/style.txt"
  git -C "$src" commit -q -a -m second
  c2="$(git -C "$src" rev-parse HEAD)"
  git -C "$ws" init -q -b main
  printf 'tasks: {}\n' >"$pkg/moon.yml"
  printf '{"name": "fixture", "private": true}\n' >"$pkg/package.json"
  write_bootstrap_manifest
}

write_bootstrap_manifest() {
  cat >"$pkg/mirror.json" <<'EOF'
{
  "source": {"repository": "drodan/drodan-platform"},
  "files": {
    "style.txt": {"source": "brand/style.txt"},
    "nested/data.bin": {"source": "brand/data.bin"},
    "nested/same.txt": {"source": "brand/same.txt"}
  }
}
EOF
}

# Adds a commit that stores font/face.woff2 as a pointer with its object in the
# local store of the source, as git-lfs leaves them, without a filter. git-lfs
# uploads the object of every committed pointer, so a pointer file in the
# fixture directory would block a push of this repository; the world writes it.
# sets: c3, lfs_content, lfs_oid, lfs_object
make_lfs_world() {
  make_world "$1"
  lfs_content="$T/face.woff2"
  printf 'wOF2\000\001\377binary font bytes\r\n' >"$lfs_content"
  lfs_oid="$(sha_of "$lfs_content")"
  lfs_object="$src/.git/lfs/objects/${lfs_oid:0:2}/${lfs_oid:2:2}/$lfs_oid"
  mkdir -p "$(dirname "$lfs_object")" "$src/font"
  cp "$lfs_content" "$lfs_object"
  printf 'version https://git-lfs.github.com/spec/v1\noid sha256:%s\nsize %s\n' \
    "$lfs_oid" "$(stat -c %s "$lfs_content")" >"$src/font/face.woff2"
  git -C "$src" add font/face.woff2
  git -C "$src" commit -q -m font
  c3="$(git -C "$src" rev-parse HEAD)"
  cat >"$pkg/mirror.json" <<'EOF'
{
  "source": {"repository": "drodan/drodan-platform"},
  "files": {
    "a.txt": {"source": "brand/same.txt"},
    "fonts/face.woff2": {"source": "font/face.woff2"}
  }
}
EOF
}

check() { run bash "$kit/mirror-check.sh" --package "$pkg"; }
sync() { run bash "$kit/mirror-sync.sh" --package "$pkg" --source "$src" "$@"; }
source_check() { run bash "$kit/mirror-source-check.sh" --package "$pkg" --source "$src"; }

synced_world() {
  make_world "$1"
  sync
  assert_status 0 "bootstrap sync"
}

set_manifest_commit() {
  sed -i "s/\"commit\": \"[0-9a-f]*\"/\"commit\": \"$1\"/" "$pkg/mirror.json"
}

report_fault() {
  printf 'FAULT %s: exit %s: %s\n' "$1" "$status" "$err"
}

test_sync_writes_files_hashes_and_commit() {
  synced_world sync-writes
  [ "$(sha_of "$pkg/style.txt")" = "$(git -C "$src" show "$c2:brand/style.txt" | sha256sum | cut -d' ' -f1)" ] ||
    fail "style.txt is not the source file at the head commit"
  cmp -s "$pkg/nested/data.bin" "$src/brand/data.bin" || fail "binary file with NUL, CR and 0xFF bytes changed in transit"
  grep -q "\"commit\": \"$c2\"" "$pkg/mirror.json" || fail "manifest does not record the head commit"
  grep -q "\"sha256\": \"$(sha_of "$pkg/nested/same.txt")\"" "$pkg/mirror.json" || fail "manifest does not record the file hash"
  "$workspace_root/node_modules/.bin/prettier" --no-config --check "$pkg/mirror.json" >/dev/null ||
    fail "manifest is not in Prettier format"
}

test_check_passes_on_synced_mirror() {
  synced_world check-passes
  check
  assert_status 0 "mirror-check"
  assert_stdout_is "mirror-check: 3 files match mirror.json at $c2" "mirror-check"
}

test_source_check_passes_on_synced_mirror() {
  synced_world source-check-passes
  source_check
  assert_status 0 "mirror-source-check"
  assert_stdout_is "mirror-source-check: 3 source files match mirror.json at $c2" "mirror-source-check"
}

test_second_sync_changes_nothing() {
  synced_world second-sync
  local before after
  before="$(snapshot "$pkg")"
  sleep 1
  sync
  assert_status 0 "second sync"
  after="$(snapshot "$pkg")"
  [ "$before" = "$after" ] || fail "second sync changed a file or an mtime"
  assert_stdout_is "mirror-sync: 3 files at $c2: 0 written, 3 unchanged" "second sync"
}

test_sync_takes_an_older_commit_by_short_id() {
  make_world sync-older
  sync --commit "${c1:0:10}"
  assert_status 0 "sync at the first commit"
  grep -q "\"commit\": \"$c1\"" "$pkg/mirror.json" || fail "manifest does not hold the full commit id"
  [ "$(wc -l <"$pkg/style.txt")" -eq 3 ] || fail "style.txt is not the first commit's file"
  sync
  assert_status 0 "sync at head"
  [ "$(wc -l <"$pkg/style.txt")" -eq 4 ] || fail "style.txt did not move to the head commit"
  source_check
  assert_status 0 "source check after the move"
}

test_sync_reads_the_default_source_and_head() {
  make_world sync-default
  (cd "$pkg" && run bash "$kit/mirror-sync.sh")
  assert_status 0 "sync with the default source"
  grep -q "\"commit\": \"$c2\"" "$pkg/mirror.json" || fail "default commit is not the head of the source"
}

test_sync_from_a_worktree_of_the_source() {
  make_world sync-worktree
  git -C "$src" worktree add -q --detach "$T/child-worktree" "$c1"
  printf 'unstaged\n' >>"$T/child-worktree/brand/style.txt"
  run bash "$kit/mirror-sync.sh" --package "$pkg" --source "$T/child-worktree"
  assert_status 0 "sync from a worktree"
  grep -q "\"commit\": \"$c1\"" "$pkg/mirror.json" || fail "worktree head is not the default commit"
  cmp -s "$pkg/style.txt" <(git -C "$src" show "$c1:brand/style.txt") || fail "sync read the worktree file instead of the commit"
}

test_sync_all_or_nothing_on_a_missing_path() {
  make_world sync-missing-path
  cat >"$pkg/mirror.json" <<'EOF'
{
  "source": {"repository": "drodan/drodan-platform"},
  "files": {
    "a.txt": {"source": "brand/same.txt"},
    "b.txt": {"source": "brand/absent.txt"}
  }
}
EOF
  sync
  assert_status 1 "sync with a path that is not in the commit"
  assert_stderr_is "mirror-sync: path not found at commit $c2: brand/absent.txt" "sync with a missing path"
  [ ! -e "$pkg/a.txt" ] || fail "sync wrote a file although another file failed"
}

test_sync_copies_the_content_of_a_git_lfs_file() {
  make_lfs_world sync-lfs
  sync
  assert_status 0 "sync of an LFS file"
  assert_stdout_is "mirror-sync: 2 files at $c3: 2 written, 0 unchanged" "sync of an LFS file"
  cmp -s "$pkg/fonts/face.woff2" "$lfs_content" || fail "the copy is not the content of the LFS object"
  grep -q "\"sha256\": \"$lfs_oid\"" "$pkg/mirror.json" || fail "manifest does not record the content hash"
  check
  assert_status 0 "mirror-check of the LFS copy"
  sync
  assert_status 0 "second sync of an LFS file"
  assert_stdout_is "mirror-sync: 2 files at $c3: 0 written, 2 unchanged" "second sync of an LFS file"
}

test_sync_reads_the_lfs_store_that_lfs_storage_names() {
  make_lfs_world sync-lfs-storage
  mkdir -p "$T/store/objects/${lfs_oid:0:2}/${lfs_oid:2:2}"
  mv "$lfs_object" "$T/store/objects/${lfs_oid:0:2}/${lfs_oid:2:2}/$lfs_oid"
  sync
  assert_status 1 "sync with the object outside the default store"
  git -C "$src" config lfs.storage "$T/store"
  sync
  assert_status 0 "sync with an absolute lfs.storage"
  cmp -s "$pkg/fonts/face.woff2" "$lfs_content" || fail "the copy is not the content of the LFS object"
  mv "$T/store" "$src/.git/other-store"
  git -C "$src" config lfs.storage other-store
  sync
  assert_status 0 "sync with a relative lfs.storage"
}

test_source_check_passes_for_a_git_lfs_file_without_the_object() {
  make_lfs_world source-check-lfs
  sync
  assert_status 0 "bootstrap sync"
  rm -r "$src/.git/lfs"
  source_check
  assert_status 0 "source check of an LFS file"
  assert_stdout_is "mirror-source-check: 2 source files match mirror.json at $c3" "source check of an LFS file"
}

test_source_check_fails_when_the_hash_differs_from_the_lfs_oid() {
  make_lfs_world source-check-lfs-differs
  sync
  assert_status 0 "bootstrap sync"
  local other
  other="$(printf 'other' | sha256sum | cut -d' ' -f1)"
  sed -i "s/$lfs_oid/$other/" "$pkg/mirror.json"
  source_check
  assert_status 1 "source check with a changed hash"
  assert_stderr_is "mirror-source-check: source file differs from mirror.json at commit $c3: font/face.woff2 has sha256 $lfs_oid, manifest records $other" "source check with a changed hash"
}

test_sync_names_git_lfs_pull_when_the_object_is_missing() {
  make_lfs_world sync-lfs-missing
  rm "$lfs_object"
  sync
  assert_status 1 "sync without the LFS object"
  assert_stderr_is "mirror-sync: Git LFS object not found: $lfs_object; run git lfs pull in $src for font/face.woff2" "sync without the LFS object"
  [ ! -e "$pkg/a.txt" ] || fail "sync wrote a file although another file failed"
  ! grep -q '"commit"' "$pkg/mirror.json" || fail "sync changed the manifest although a file failed"
}

test_sync_fails_when_the_lfs_object_does_not_match_the_pointer() {
  make_lfs_world sync-lfs-mismatch
  printf 'wOF2\000\001\377Binary font bytes\r\n' >"$lfs_object"
  sync
  assert_status 1 "sync with an object of the same size and another hash"
  assert_stderr_is "mirror-sync: Git LFS object has a different sha256 than its oid $lfs_oid: $lfs_object" "sync with another hash"
  printf 'short' >"$lfs_object"
  sync
  assert_status 1 "sync with an object of another size"
  assert_stderr_is "mirror-sync: Git LFS object has size 5, pointer records $(stat -c %s "$lfs_content"): $lfs_object" "sync with another size"
  [ ! -e "$pkg/a.txt" ] || fail "sync wrote a file although another file failed"
}

test_check_rejects_a_manifest_off_format() {
  synced_world manifest-format
  sed -i 's/"sha256": "\([0-9a-f]*\)"/"sha256": "\U\1"/' "$pkg/mirror.json"
  check
  assert_status 1 "uppercase hash"
  case "$err" in *'mirror.json: files["nested/data.bin"].sha256 is not 64 lowercase hex characters'*) ;; *) fail "no message for an uppercase hash: $err" ;; esac
  synced_world manifest-unsorted
  node -e '
    const fs = require("node:fs");
    const m = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
    const files = Object.fromEntries(Object.entries(m.files).reverse());
    fs.writeFileSync(process.argv[1], JSON.stringify({...m, files}, null, 2) + "\n");
  ' "$pkg/mirror.json"
  check
  assert_status 1 "unsorted keys"
  case "$err" in *'mirror.json: is not in canonical form'*) ;; *) fail "no message for unsorted keys: $err" ;; esac
}

test_usage_errors_exit_2() {
  make_world usage
  run bash "$kit/mirror-check.sh" --nope
  assert_status 2 "unknown option"
  case "$err" in usage:*) ;; *) fail "no usage line: $err" ;; esac
  run bash "$kit/mirror-sync.sh" --commit
  assert_status 2 "option without value"
}

test_FAULT_1_changed_mirror_file() {
  synced_world fault-1
  printf 'edited by hand\n' >>"$pkg/style.txt"
  check
  report_fault "1 changed-mirror-file"
  assert_status 1 "changed mirror file"
  assert_stderr_is "mirror-check: file differs from mirror.json: style.txt has sha256 $(sha_of "$pkg/style.txt"), manifest records $(sha_of <(git -C "$src" show "$c2:brand/style.txt"))" "changed mirror file"
  source_check
  assert_status 0 "the source still matches the manifest"
}

test_FAULT_2_file_not_in_manifest() {
  synced_world fault-2
  printf 'stray\n' >"$pkg/extra.txt"
  check
  report_fault "2 file-not-in-manifest"
  assert_status 1 "file outside the manifest"
  assert_stderr_is "mirror-check: file is not in mirror.json: extra.txt" "file outside the manifest"
}

test_check_passes_beside_the_go_module_and_ignored_outputs() {
  synced_world go-module
  printf 'module example.com/brand\n' >"$pkg/go.mod"
  printf 'package brand\n' >"$pkg/brand.go"
  printf 'package brand\n' >"$pkg/brand_test.go"
  printf 'linters: {}\n' >"$pkg/.golangci.yml"
  git -C "$ws" init -q
  printf 'coverage.out\n' >"$ws/.gitignore"
  printf 'mode: set\n' >"$pkg/coverage.out"
  check
  assert_status 0 "the package's own Go module and an ignored output"
}

test_FAULT_2b_go_file_below_the_package_root() {
  synced_world fault-2b
  printf 'package nested\n' >"$pkg/nested/extra.go"
  check
  assert_status 1 "Go file below the package root"
  assert_stderr_is "mirror-check: file is not in mirror.json: nested/extra.go" "Go file below the package root"
}

test_FAULT_3_source_differs_at_the_recorded_commit() {
  synced_world fault-3
  set_manifest_commit "$c1"
  check
  assert_status 0 "mirror-check reads no source"
  source_check
  report_fault "3 source-differs-at-recorded-commit"
  assert_status 1 "source file that differs at the recorded commit"
  assert_stderr_is "mirror-source-check: source file differs from mirror.json at commit $c1: brand/style.txt has sha256 $(git -C "$src" show "$c1:brand/style.txt" | sha256sum | cut -d' ' -f1), manifest records $(sha_of "$pkg/style.txt")" "source differs"
}

test_FAULT_4a_missing_checkout() {
  synced_world fault-4a
  check
  assert_status 0 "mirror-check needs no checkout"
  run bash "$kit/mirror-source-check.sh" --package "$pkg" --source "$T/no-such-checkout"
  report_fault "4a missing-checkout (mirror-source-check)"
  assert_status 1 "missing checkout"
  assert_stderr_is "mirror-source-check: source directory not found: $T/no-such-checkout" "missing checkout"
  run bash "$kit/mirror-sync.sh" --package "$pkg" --source "$T/no-such-checkout"
  report_fault "4a missing-checkout (mirror-sync)"
  assert_status 1 "sync without checkout"
  assert_stderr_is "mirror-sync: source directory not found: $T/no-such-checkout" "sync without checkout"
  mkdir "$T/not-a-repository"
  run bash "$kit/mirror-source-check.sh" --package "$pkg" --source "$T/not-a-repository"
  report_fault "4a directory-without-repository"
  assert_stderr_is "mirror-source-check: source directory is not a git repository: $T/not-a-repository" "directory without repository"
}

test_FAULT_4b_missing_commit() {
  synced_world fault-4b
  local absent="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
  set_manifest_commit "$absent"
  check
  assert_status 0 "mirror-check reads no commit"
  source_check
  report_fault "4b missing-commit (mirror-source-check)"
  assert_status 1 "missing commit"
  assert_stderr_is "mirror-source-check: commit not found in source repository $src: $absent" "missing commit"
  sync --commit bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
  report_fault "4b missing-commit (mirror-sync)"
  assert_status 1 "sync at a missing commit"
  assert_stderr_is "mirror-sync: commit not found in source repository $src: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" "sync at a missing commit"
}

main() {
  local name failed=0 total=0
  local -a names
  mapfile -t names < <(declare -F | cut -d' ' -f3 | grep '^test_' | sort)
  for name in "${names[@]}"; do
    total=$((total + 1))
    set +e
    (set -e && "$name")
    local code=$?
    set -e
    if [ "$code" -eq 0 ]; then
      printf 'ok   %s\n' "$name"
    else
      printf 'FAIL %s\n' "$name"
      failed=$((failed + 1))
    fi
  done
  printf '%d cases, %d failed\n' "$total" "$failed"
  [ "$failed" -eq 0 ]
}

main
