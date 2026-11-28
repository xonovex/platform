import {describe, expect, it} from "vitest";
import {
  answers,
  follows,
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
