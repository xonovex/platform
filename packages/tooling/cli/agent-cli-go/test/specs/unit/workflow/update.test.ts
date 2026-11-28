import {describe, expect, it} from "vitest";
import {
  answers,
  follows,
  outOfView,
  sameBuild,
} from "../../../../internal/workflow/html/assets/js/core/update.js";

const page = {
  ok: true,
  type: "text/html; charset=utf-8",
  asked: "/flow/",
  given: "/flow/",
};

describe("the answer of the server to a request for a page", () => {
  it("is the page when it succeeds with HTML at the path", () => {
    expect(answers(page)).toBe(true);
    expect(answers({...page, type: "TEXT/HTML"})).toBe(true);
  });

  it("is not the page when the status is an error", () => {
    expect(answers({...page, ok: false})).toBe(false);
  });

  it("is not the page when it is no HTML", () => {
    expect(answers({...page, type: "text/plain"})).toBe(false);
    expect(answers({...page, type: ""})).toBe(false);
  });

  it("is not the page when a redirect led to another path", () => {
    expect(answers({...page, given: "/"})).toBe(false);
  });
});

describe("the build of an answer", () => {
  const assets = ["/_/assets/style.1.css", "/_/assets/main.2.js"];

  it("is the build of the page when both load the same assets", () => {
    expect(sameBuild(assets, [...assets])).toBe(true);
  });

  it("is another build when a digest differs", () => {
    expect(sameBuild(assets, [assets[0] ?? "", "/_/assets/main.3.js"])).toBe(
      false,
    );
  });

  it("is another build when the answer loads more or fewer assets", () => {
    expect(sameBuild(assets, [...assets, "/_/assets/more.js"])).toBe(false);
    expect(sameBuild(assets, assets.slice(0, 1))).toBe(false);
  });

  it("is unknown for a page without assets, such as a refusal", () => {
    expect(sameBuild([], [])).toBe(false);
  });
});

describe("a click on a link", () => {
  const click = {prevented: false, button: 0, modified: false};

  it("asks for the link in the browser tab with the main button alone", () => {
    expect(follows(click)).toBe(true);
  });

  it("asks for something else with another button or a modifier key", () => {
    expect(follows({...click, button: 1})).toBe(false);
    expect(follows({...click, modified: true})).toBe(false);
  });

  it("asks for nothing more when another listener took it", () => {
    expect(follows({...click, prevented: true})).toBe(false);
  });
});

describe("a box that the reader lacks a part of", () => {
  // A window of 1280 by 720 with a header of 57 pixels.
  const room = {top: 57, bottom: 720, left: 0, right: 1280};
  const box = {top: 200, bottom: 265, left: 400, right: 560};

  it("is no box that the room shows whole", () => {
    expect(outOfView(box, room)).toBe(false);
    expect(outOfView({...box, top: 57, bottom: 122}, room)).toBe(false);
  });

  it("is a box with no part in the room", () => {
    expect(outOfView({...box, top: -125, bottom: -60}, room)).toBe(true);
    expect(outOfView({...box, top: -8, bottom: 57}, room)).toBe(true);
    expect(outOfView({...box, top: 720, bottom: 785}, room)).toBe(true);
    expect(outOfView({...box, left: -200, right: 0}, room)).toBe(true);
    expect(outOfView({...box, left: 1280, right: 1440}, room)).toBe(true);
  });

  it("is a box that an edge of the room or the header cuts", () => {
    expect(outOfView({...box, top: -42, bottom: 23}, room)).toBe(true);
    expect(outOfView({...box, top: 30, bottom: 95}, room)).toBe(true);
    expect(outOfView({...box, top: 700, bottom: 765}, room)).toBe(true);
    expect(outOfView({...box, left: -40, right: 120}, room)).toBe(true);
    expect(outOfView({...box, left: 1200, right: 1360}, room)).toBe(true);
  });

  it("is no box larger than the room while a part of it shows", () => {
    expect(outOfView({...box, top: 20, bottom: 900}, room)).toBe(false);
    expect(outOfView({...box, left: -100, right: 1400}, room)).toBe(false);
    expect(outOfView({...box, top: 800, bottom: 1700}, room)).toBe(true);
  });
});
