# moon-mirror-manifest

Reads and writes the `mirror.json` of a mirror package for the shell scripts of `script-moon-mirror`.

- `check <manifest>`: checks a committed manifest, its canonical form included, and prints the source commit, then `mirror<TAB>source<TAB>sha256` for each file.
- `list <manifest>`: prints `mirror<TAB>source` for each file, and needs no commit or hashes.
- `write <manifest> <commit>`: reads `mirror<TAB>source<TAB>sha256` rows on stdin and writes the canonical manifest, and leaves a manifest with the same text untouched.

It exits 0 on success, 1 with one `mirror.json: <problem>` line per problem on stderr, and 2 on a usage error.
