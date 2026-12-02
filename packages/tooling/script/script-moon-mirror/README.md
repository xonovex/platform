# script-moon-mirror

The shell scripts of the `asset-mirror` task template, for a package that holds copies of files from drodan-platform and lists them in its `mirror.json`:

- `mirror-check.sh`: checks the copies against `mirror.json` alone, without a source checkout.
- `mirror-sync.sh`: copies the listed files from a drodan-platform checkout at a commit and rewrites `mirror.json`.
- `mirror-source-check.sh`: checks the copies against the drodan-platform checkout.

`mirror-lib.sh` holds their shared functions, and `moon-mirror-manifest` of `script-moon-mirror-manifest` reads and writes `mirror.json` for them.

## Usage

```bash
npx moon run asset-brand:mirror-sync
npx moon run script-moon-mirror:mirror-test
```
