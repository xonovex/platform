# shellcheck shell=bash
# Functions for the mirror scripts. Sourcing defines functions only.

mirror_die() {
  local script_name=$1 message=$2 code=${3:-1}
  printf '%s: %s\n' "$script_name" "$message" >&2
  exit "$code"
}

mirror_helper() {
  local lib_dir
  lib_dir=$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd)
  node "$lib_dir/../script-moon-mirror-manifest/bin.js" "$@"
}

mirror_default_source() {
  local package_dir=$1 top
  top=$(git -C "$package_dir" rev-parse --show-toplevel)
  realpath -m "$top/../../drodan/drodan-platform"
}

mirror_require_source() {
  local script_name=$1 source_dir=$2
  if [[ ! -d "$source_dir" ]]; then
    mirror_die "$script_name" "source directory not found: $source_dir"
  fi
  if ! git -C "$source_dir" rev-parse --git-dir >/dev/null 2>&1; then
    mirror_die "$script_name" "source directory is not a git repository: $source_dir"
  fi
}

# cat-file reads the exact blob. git show would also run any textconv driver.
mirror_blob_hash() {
  local source_dir=$1 commit=$2 source_path=$3 type
  type=$(git -C "$source_dir" cat-file -t "$commit:$source_path" 2>/dev/null) || return 1
  [[ "$type" == blob ]] || return 1
  git -C "$source_dir" cat-file blob "$commit:$source_path" | sha256sum | cut -d ' ' -f 1
}

# A pipe into head can end early and fail git with SIGPIPE, so the first
# bytes are read with the builtin instead. NUL stops the read, which keeps
# binary blobs from matching the ASCII header.
mirror_is_lfs_pointer() {
  local source_dir=$1 commit=$2 source_path=$3 header=''
  IFS= read -r -d '' -n 42 header < <(git -C "$source_dir" cat-file blob "$commit:$source_path" 2>/dev/null) || true
  [[ "$header" == "version https://git-lfs.github.com/spec/v1" ]]
}

mirror_file_hash() {
  sha256sum -- "$1" | cut -d ' ' -f 1
}

# Prints the oid and the size of a pointer as one tab-separated line. The oid is
# the sha256 of the content the pointer stands for. A pointer is a few lines, so
# a blob that starts with the header and has no valid oid or size is malformed.
mirror_lfs_pointer_fields() {
  local source_dir=$1 commit=$2 source_path=$3 content line oid='' size=''
  IFS= read -r -d '' -n 1024 content < <(git -C "$source_dir" cat-file blob "$commit:$source_path" 2>/dev/null) || true
  while IFS= read -r line; do
    case "$line" in
    "oid sha256:"*) oid=${line#oid sha256:} ;;
    "size "*) size=${line#size } ;;
    esac
  done <<<"$content"
  [[ "$oid" =~ ^[0-9a-f]{64}$ && "$size" =~ ^[0-9]+$ ]] || return 1
  printf '%s\t%s\n' "$oid" "$size"
}

# git-lfs keeps its objects under lfs.storage, which is relative to the git
# directory shared by all worktrees unless it is absolute. Only this local store
# is read, so no remote is ever contacted.
mirror_lfs_object_path() {
  local source_dir=$1 oid=$2 common storage
  common=$(git -C "$source_dir" rev-parse --path-format=absolute --git-common-dir)
  storage=$(git -C "$source_dir" config --get lfs.storage || true)
  : "${storage:=lfs}"
  [[ "$storage" == /* ]] || storage="$common/$storage"
  printf '%s/objects/%s/%s/%s\n' "$storage" "${oid:0:2}" "${oid:2:2}" "$oid"
}

# Copies the content of the file at the commit to the staged path: the blob, or
# for a pointer the object from the local store, checked against the oid and the
# size of the pointer. It dies in the calling shell, so call it without $( ).
mirror_stage_source_file() {
  local script_name=$1 source_dir=$2 commit=$3 source_path=$4 staged=$5
  local fields oid size object actual_size
  mkdir -p "$(dirname "$staged")"
  if ! mirror_is_lfs_pointer "$source_dir" "$commit" "$source_path"; then
    git -C "$source_dir" cat-file blob "$commit:$source_path" >"$staged"
    return
  fi
  fields=$(mirror_lfs_pointer_fields "$source_dir" "$commit" "$source_path") ||
    mirror_die "$script_name" "malformed Git LFS pointer at commit $commit: $source_path"
  IFS=$'\t' read -r oid size <<<"$fields"
  object=$(mirror_lfs_object_path "$source_dir" "$oid")
  [[ -f "$object" ]] ||
    mirror_die "$script_name" "Git LFS object not found: $object; run git lfs pull in $source_dir for $source_path"
  cp -- "$object" "$staged"
  actual_size=$(stat -c %s -- "$staged")
  if [[ "$actual_size" != "$size" ]]; then
    mirror_die "$script_name" "Git LFS object has size $actual_size, pointer records $size: $object"
  fi
  if [[ "$(mirror_file_hash "$staged")" != "$oid" ]]; then
    mirror_die "$script_name" "Git LFS object has a different sha256 than its oid $oid: $object"
  fi
}
