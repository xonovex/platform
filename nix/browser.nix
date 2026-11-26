{ pkgs }:
let
  # Playwright's headless Chromium alone: the slow gates of the workflow viewer
  # need no other browser, and the full set is five times the size.
  browsers = pkgs.playwright-driver.browsers.override {
    withChromium = false;
    withChromiumHeadlessShell = true;
    withFirefox = false;
    withWebkit = false;
    withFfmpeg = false;
  };
in
# The locked nixpkgs builds the Playwright browsers for Linux only.
if pkgs.stdenv.hostPlatform.isLinux then {
  shellHook = ''
    export PLAYWRIGHT_BROWSERS_PATH="${browsers}"
  '';
} else { }
