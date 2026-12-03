# script-moon-github-release

These scripts create the GitHub release of one command-line tool. The tasks of the tag `github-release` run them.

- `build-release-archives.sh CLI_DIR OUTPUT_DIR` archives the binary of each platform package of the tool: a `.tar.gz` for Linux and macOS, a `.zip` for Windows.
- `github-release.sh CLI_DIR ASSETS_DIR [--dry-run]` creates the release `<tool>-v<version>` with the archives and the `## <version>` section of the `CHANGELOG.md` of the tool as its notes. It fails when the section or an archive is missing, and it skips a release that exists. `--dry-run` checks the section and the archives only.
