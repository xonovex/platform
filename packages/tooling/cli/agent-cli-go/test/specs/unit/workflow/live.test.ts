import {describe, expect, it} from "vitest";
import {
  advance,
  loaded,
  pauseKey,
  restored,
  storedPause,
  updated,
  view,
  type LiveState,
  type Update,
} from "../../../../internal/workflow/html/assets/js/core/live.js";

const following: LiveState = {
  paused: false,
  heard: null,
  asked: false,
  last: null,
};
const paused: LiveState = {...following, paused: true};
const waiting: LiveState = {...paused, heard: "8"};
const update: Update = {at: "14:02", rows: 2, notes: []};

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

describe("a version that the server publishes", () => {
  it("shows at once on a page that follows", () => {
    expect(advance(following, {type: "change", version: "8"}, "7")).toEqual({
      state: {...following, heard: "8"},
      show: true,
    });
  });

  it("waits for the reader on a page that pauses", () => {
    expect(advance(paused, {type: "change", version: "8"}, "7")).toEqual({
      state: waiting,
      show: false,
    });
  });

  it("is no change when the page shows it", () => {
    expect(advance(following, {type: "change", version: "7"}, "7")).toEqual({
      state: {...following, heard: "7"},
      show: false,
    });
  });
});

describe("the pause button", () => {
  it("pauses a page that follows", () => {
    expect(advance(following, {type: "pause"}, "7")).toEqual({
      state: paused,
      show: false,
    });
  });

  it("shows the change that waited when the reader resumes", () => {
    expect(advance(waiting, {type: "pause"}, "7")).toEqual({
      state: {...waiting, paused: false},
      show: true,
    });
  });

  it("shows nothing when the reader resumes and nothing waited", () => {
    expect(advance(paused, {type: "pause"}, "7")).toEqual({
      state: following,
      show: false,
    });
    expect(advance({...waiting, heard: "7"}, {type: "pause"}, "7").show).toBe(
      false,
    );
  });
});

describe("a reader who asks for the change", () => {
  it("gets it while the pause stays", () => {
    expect(advance(waiting, {type: "show"}, "7")).toEqual({
      state: {...waiting, asked: true},
      show: true,
    });
  });

  it("gets nothing when no change waits", () => {
    expect(advance(paused, {type: "show"}, "7")).toEqual({
      state: paused,
      show: false,
    });
  });

  it("still gets an answer when a newer version comes during the load", () => {
    const asked = {...waiting, asked: true};
    expect(advance(asked, {type: "change", version: "9"}, "7").state).toEqual({
      ...asked,
      heard: "9",
    });
  });
});

describe("an update of the page", () => {
  it("is what the status line tells of when it changed a row", () => {
    expect(updated(following, update)).toEqual({...following, last: update});
  });

  it("is what the status line tells of when the page announces something", () => {
    const told = {at: "14:02", rows: 0, notes: ["The bundle is out of date."]};
    expect(updated(following, told).last).toEqual(told);
  });

  it("is worth no sentence when it changed nothing", () => {
    const before = {...following, last: update};
    expect(updated(before, {at: "14:05", rows: 0, notes: []})).toEqual(before);
  });

  it("answers the reader who asked for it, even with nothing", () => {
    const nothing = {at: "14:05", rows: 0, notes: []};
    expect(updated({...waiting, asked: true}, nothing)).toEqual({
      ...waiting,
      last: nothing,
    });
  });
});

describe("the controls", () => {
  it("say nothing on a page that follows and has no update", () => {
    expect(view(following, "7")).toEqual({
      action: "pause",
      label: "Pause live updates",
      offer: false,
      status: "",
    });
  });

  it("say that the updates are paused", () => {
    expect(view(paused, "7")).toEqual({
      action: "resume",
      label: "Resume live updates",
      offer: false,
      status: "Live updates are paused.",
    });
  });

  it("offer the change that waits", () => {
    expect(view({...waiting, last: update}, "7")).toEqual({
      action: "resume",
      label: "Resume live updates",
      offer: true,
      status: "The bundle changed.",
    });
  });

  it("offer nothing once the page shows the version", () => {
    expect(view(waiting, "8").offer).toBe(false);
  });

  it("say when the last update was and how many rows it changed", () => {
    expect(view({...following, last: update}, "8").status).toBe(
      "Updated 14:02. 2 rows changed.",
    );
    expect(view({...following, last: {...update, rows: 1}}, "8").status).toBe(
      "Updated 14:02. 1 row changed.",
    );
  });

  it("say what the page announces after the rows", () => {
    const last = {at: "14:02", rows: 1, notes: ["The bundle is out of date."]};
    expect(view({...following, last}, "8").status).toBe(
      "Updated 14:02. 1 row changed. The bundle is out of date.",
    );
    expect(view({...following, last: {...last, rows: 0}}, "8").status).toBe(
      "Updated 14:02. The bundle is out of date.",
    );
  });

  it("say that an update changed nothing on the page", () => {
    const last = {at: "14:02", rows: 0, notes: []};
    expect(view({...paused, last}, "8").status).toBe(
      "Updated 14:02. Nothing on this page changed. Live updates are paused.",
    );
  });
});
