import {describe, expect, it} from "vitest";
import {
  advance,
  loaded,
  pauseKey,
  restored,
  storedPause,
  view,
  type LiveState,
} from "../../../../internal/workflow/html/assets/js/core/live.js";

const following: LiveState = {paused: false, pending: false};
const paused: LiveState = {paused: true, pending: false};
const waiting: LiveState = {paused: true, pending: true};

describe("the state of a page that loads", () => {
  it("follows the updates when the browser tab stored no pause", () => {
    expect(loaded(null)).toEqual(following);
    expect(loaded("false")).toEqual(following);
  });

  it("pauses when the browser tab stored a pause", () => {
    expect(loaded(storedPause(paused))).toEqual(paused);
  });

  it("keeps the pause under a key of the viewer", () => {
    expect(pauseKey).toBe("agent-cli-workflow-paused");
  });
});

describe("a page that comes back from the back/forward cache", () => {
  it("takes the pause that another page of the tab stored", () => {
    expect(restored(following, "true")).toEqual(paused);
    expect(restored(paused, null)).toEqual(following);
  });

  it("keeps the change that waits for the reader", () => {
    expect(restored(waiting, "true")).toEqual(waiting);
  });
});

describe("a change of the server", () => {
  it("shows at once on a page that follows the updates", () => {
    expect(advance(following, "change")).toEqual({
      state: following,
      show: true,
    });
  });

  it("waits for the reader on a paused page", () => {
    expect(advance(paused, "change")).toEqual({state: waiting, show: false});
    expect(advance(waiting, "change")).toEqual({state: waiting, show: false});
  });
});

describe("the pause switch", () => {
  it("pauses and resumes a page with no pending change without a reload", () => {
    expect(advance(following, "pause")).toEqual({state: paused, show: false});
    expect(advance(paused, "pause")).toEqual({state: following, show: false});
  });

  it("shows the pending change when the reader resumes", () => {
    expect(advance(waiting, "pause")).toEqual({state: following, show: true});
  });
});

describe("the request for the pending change", () => {
  it("shows the change and keeps the pause", () => {
    expect(advance(waiting, "show")).toEqual({state: paused, show: true});
  });

  it("shows nothing when no change is pending", () => {
    expect(advance(paused, "show")).toEqual({state: paused, show: false});
  });
});

describe("the controls", () => {
  it("say nothing while the page follows the updates", () => {
    expect(view(following)).toEqual({pressed: false, offer: false, status: ""});
  });

  it("say that the updates are paused", () => {
    expect(view(paused)).toEqual({
      pressed: true,
      offer: false,
      status: "Live updates are paused.",
    });
  });

  it("offer the change that waits", () => {
    expect(view(waiting)).toEqual({
      pressed: true,
      offer: true,
      status: "The bundle changed.",
    });
  });
});
