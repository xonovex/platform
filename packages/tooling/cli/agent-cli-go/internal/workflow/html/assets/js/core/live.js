// The rules of live updates. The server publishes a Snapshot that the page
// does not show: the page shows it at once, or, while the reader pauses the
// updates, keeps it pending until the reader asks for it. A person can pause
// the updates, as WCAG 2.2.2 asks of content that updates by itself.

/**
 * @typedef {object} LiveState
 * @property {boolean} paused The reader paused the updates.
 * @property {boolean} pending A change waits for the reader.
 */

/**
 * What happens to the page: the server publishes a change, the reader
 * presses the pause switch, or the reader asks for the pending change.
 * @typedef {"change" | "pause" | "show"} LiveEvent
 */

/**
 * @typedef {object} LiveStep
 * @property {LiveState} state The state after the event.
 * @property {boolean} show Whether the page shows the change now.
 */

/**
 * @typedef {object} LiveView
 * @property {boolean} pressed Whether the pause switch is on.
 * @property {boolean} offer Whether the page offers the pending change.
 * @property {string} status The sentence of the status line.
 */

/** The key of the pause in the storage of the browser tab. */
export const pauseKey = "agent-cli-workflow-paused";

/**
 * The state of a page that just loaded, from the stored pause.
 * @param {string | null} stored
 * @returns {LiveState}
 */
export function loaded(stored) {
  return {paused: stored === "true", pending: false};
}

/**
 * The state of a page that comes back from the back/forward cache: the
 * reader may have changed the pause on another page of the browser tab.
 * @param {LiveState} state
 * @param {string | null} stored
 * @returns {LiveState}
 */
export function restored(state, stored) {
  return {...state, paused: stored === "true"};
}

/**
 * The pause of the state as the storage keeps it.
 * @param {LiveState} state
 * @returns {string}
 */
export function storedPause(state) {
  return String(state.paused);
}

/**
 * The state after an event, and whether the page shows the change now. A
 * page that shows the change has none pending.
 * @param {LiveState} state
 * @param {LiveEvent} event
 * @returns {LiveStep}
 */
export function advance(state, event) {
  const paused = event === "pause" ? !state.paused : state.paused;
  const pending = state.pending || event === "change";
  const show = pending && (event === "show" || !paused);
  return {state: {paused, pending: pending && !show}, show};
}

/**
 * What the controls say in the state.
 * @param {LiveState} state
 * @returns {LiveView}
 */
export function view(state) {
  return {pressed: state.paused, offer: state.pending, status: status(state)};
}

/**
 * @param {LiveState} state
 * @returns {string}
 */
function status(state) {
  if (state.pending) {
    return "The bundle changed.";
  }
  return state.paused ? "Live updates are paused." : "";
}
