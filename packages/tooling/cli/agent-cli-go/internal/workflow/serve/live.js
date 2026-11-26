// Reloads the page when the server publishes a Snapshot that the page does
// not show. The page names its version on the html element.
"use strict";
const shown = document.documentElement.dataset.version || "";
const events = new EventSource("/_/events?since=" + encodeURIComponent(shown));
events.addEventListener("change", () => {
  events.close();
  location.reload();
});
