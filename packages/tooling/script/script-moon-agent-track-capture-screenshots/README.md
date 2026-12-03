# moon-agent-track-capture-screenshots

Use this command to capture the Agent Track screenshots of the documentation again after a change to the pages or the output of `agent-track`. It photographs the saved-searches example bundle of the workflow plugin: the output of `agent-track status` in a terminal window, and the overview, work and flow pages of `agent-track serve`. It writes the four images to `packages/asset/asset-images`.

## Usage

Run the task from the development shell, which supplies Chromium on Linux. It builds `agent-track` and this command first.

```bash
npx moon run agent-track-go:screenshot-build
```

A capture of the same code gives the same bytes, so the images change only when the code changes:

- The browser clock stops at a fixed instant in UTC, so each age on a page reads the same.
- The images leave out the page footer, which shows when the server read the bundle by the clock of the host.
- The terminal window takes its colours from the design-system tokens and its font from the mirrored JetBrains Mono files, not from the fonts of the machine.
- The window size and the pixel ratio are fixed, so the documents that embed the images keep their layout.
- `agent-track` runs on a copy of the bundle with a home directory of its own, and reads the schemas of the checkout.

## Tests

The unit tests drive the core and the adapters with test doubles. The integration tests run the process adapter on a fake `agent-track` and the camera in the Chromium of the development shell.

```bash
npx moon run script-moon-agent-track-capture-screenshots:ci-check
npx moon run script-moon-agent-track-capture-screenshots:test-integration
```
