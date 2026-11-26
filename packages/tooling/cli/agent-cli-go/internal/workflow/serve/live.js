// Reloads the page when the server publishes a Snapshot that the page does
// not show. The page names its version on the html element. A person can
// pause the reloads, as WCAG 2.2.2 asks of content that updates by itself:
// the page holds the controls under data-live, hidden until this script runs,
// and a pause lasts for the browser tab.
"use strict";
const shown = document.documentElement.dataset.version || "";
const controls = document.querySelector("[data-live]");
const pause = document.querySelector("[data-live-pause]");
const notice = document.querySelector("[data-live-status]");
const latest = document.querySelector("[data-live-reload]");
const key = "agent-cli-workflow-paused";
let paused = sessionStorage.getItem(key) === "true";
let changed = false;

function show() {
  pause.setAttribute("aria-pressed", String(paused));
  latest.hidden = !changed;
  if (changed) {
    notice.textContent = "The bundle changed.";
  } else if (paused) {
    notice.textContent = "Live updates are paused.";
  } else {
    notice.textContent = "";
  }
}

const events = new EventSource("/_/events?since=" + encodeURIComponent(shown));
events.addEventListener("change", () => {
  if (controls && paused) {
    changed = true;
    show();
    return;
  }
  events.close();
  location.reload();
});

if (controls) {
  controls.hidden = false;
  show();
  pause.addEventListener("click", () => {
    paused = !paused;
    sessionStorage.setItem(key, String(paused));
    if (!paused && changed) {
      location.reload();
      return;
    }
    show();
  });
  latest.addEventListener("click", () => location.reload());
}
