# script-moon-mirror

These shell scripts sync and check the copies of files from drodan-platform that a package lists in its `mirror.json`. They are the scripts of the `asset-mirror` task template:

- `mirror-check.sh`: checks the copies against `mirror.json` alone, without a source checkout.
- `mirror-sync.sh`: copies the listed files from a drodan-platform checkout at a commit and rewrites `mirror.json`.
- `mirror-source-check.sh`: checks the copies against the drodan-platform checkout.

`mirror-lib.sh` holds their shared functions, and `moon-mirror-manifest` of `script-moon-mirror-manifest` reads and writes `mirror.json` for them.

## Usage

Run the `mirror-sync` task of `asset-brand` to sync its copies, or the `mirror-test` task of `script-moon-mirror` to test the scripts.

```bash
npx moon run asset-brand:mirror-sync
npx moon run script-moon-mirror:mirror-test
```
