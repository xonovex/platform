# moon-npm-check

Use this validator to confirm that an npm package has the required `package.json` fields and every declared file before publication.

## Usage

Run the package check before an npm publication task.

```bash
npx moon-npm-check
```

The CLI release tasks also install the launcher, shared core, and host binary from tarballs into an empty directory and check the installed command's version. Run this check with `npx moon run <cli-project>:npm-cli-check`.
