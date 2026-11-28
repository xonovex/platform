// The rules of live updates. The server tells the version of each Snapshot
// that it publishes. A page that does not show the latest version shows it
// at once, or, while the reader pauses the updates, offers it until the
// reader asks for it. A person can pause the updates, as WCAG 2.2.2 asks of
// content that updates by itself. The pause button names the action that it
// performs, so its name and its icon never say a state. The status line
// says what the last update did at a time on the clock, so it stays the
// same until the next one.

/**
 * What an update did to the page.
 * @typedef {object} Update
 * @property {string} at The time of the update on the clock of the reader.
 * @property {number} rows The number of places of the content that changed.
 * @property {ReadonlyArray<string>} notes What the page announces.
 */

/**
 * @typedef {object} LiveState
 * @property {boolean} paused The reader paused the updates.
 * @property {string | null} heard The latest version that the server told
 * of, null when it told of none.
 * @property {boolean} asked The reader asked for the update that the page
 * loads.
 * @property {Update | null} last The last update that the status line
 * tells of.
 */

/**
 * What happens to the page: the server publishes a version, the reader
 * presses the pause button, or the reader asks for the pending change.
 * @typedef {{type: "change", version: string} | {type: "pause"} | {type: "show"}} LiveEvent
 */

/**
 * @typedef {object} LiveStep
 * @property {LiveState} state The state after the event.
 * @property {boolean} show Whether the page loads the latest version now.
 */

/**
 * @typedef {object} LiveView
 * @property {"pause" | "resume"} action What the pause button does when
 * the reader presses it.
 * @property {string} label The name of the pause button.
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
  return {paused: stored === "true", heard: null, asked: false, last: null};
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
 * The state after an event on a page that shows a version, and whether the
 * page loads the latest version now.
 * @param {LiveState} state
 * @param {LiveEvent} event
 * @param {string} shown The version that the page shows.
 * @returns {LiveStep}
 */
export function advance(state, event, shown) {
  const next = {
    ...state,
    paused: event.type === "pause" ? !state.paused : state.paused,
    heard: event.type === "change" ? event.version : state.heard,
  };
  const asks = event.type === "show";
  const show = pending(next, shown) && (asks || !next.paused);
  return {state: {...next, asked: next.asked || (show && asks)}, show};
}

/**
 * The state after an update of the page. An update that changed nothing is
 * worth a sentence only to the reader who asked for it.
 * @param {LiveState} state
 * @param {Update} update
 * @returns {LiveState}
 */
export function updated(state, update) {
  const tells = state.asked || update.rows > 0 || update.notes.length > 0;
  return {...state, asked: false, last: tells ? update : state.last};
}

/**
 * What the controls say in the state on a page that shows a version.
 * @param {LiveState} state
 * @param {string} shown The version that the page shows.
 * @returns {LiveView}
 */
export function view(state, shown) {
  const offer = state.paused && pending(state, shown);
  return {
    action: state.paused ? "resume" : "pause",
    label: state.paused ? "Resume live updates" : "Pause live updates",
    offer,
    status: offer ? "The bundle changed." : sentences(state).join(" "),
  };
}

/**
 * Whether the server told of a version that the page does not show.
 * @param {LiveState} state
 * @param {string} shown
 * @returns {boolean}
 */
function pending(state, shown) {
  return state.heard !== null && state.heard !== shown;
}

/**
 * @param {LiveState} state
 * @returns {string[]}
 */
function sentences({last, paused}) {
  return [
    ...(last === null ? [] : said(last)),
    ...(paused ? ["Live updates are paused."] : []),
  ];
}

/**
 * @param {Update} update
 * @returns {string[]}
 */
function said({at, rows, notes}) {
  const nothing = rows === 0 && notes.length === 0;
  return [
    `Updated ${at}.`,
    ...(rows === 1 ? ["1 row changed."] : []),
    ...(rows > 1 ? [`${String(rows)} rows changed.`] : []),
    ...(nothing ? ["Nothing on this page changed."] : []),
    ...notes,
  ];
}
