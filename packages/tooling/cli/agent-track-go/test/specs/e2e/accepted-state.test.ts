import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {fixtures, harness, visit, type Session} from "./support/viewer.js";

// loyalty-points holds Points API, whose verdict fails c2 and whose failure
// the decision "The slow points API ships as it is" accepts, and Points
// email, which depends on it.
const bundle = join(fixtures, "loyalty-points");
const decision = "The slow points API ships as it is";

/** The row of the work item: the table row with its title link. */
function row(page: Page, title: string): Locator {
  return page
    .getByRole("row")
    .filter({has: page.getByRole("link", {name: title, exact: true})});
}

/** The step of the track of a row, by its label. */
function step(within: Locator, label: string): Locator {
  return within.getByRole("listitem").filter({hasText: label});
}

/** The entry of the criteria list with the criterion ID. */
function criterion(page: Page, id: string): Locator {
  return page
    .getByRole("listitem")
    .filter({has: page.getByText(id, {exact: true})});
}

/** The meta line of the head of a document page, which starts with its state. */
function state(page: Page): Promise<string> {
  return page.locator(".page-head__meta").innerText();
}

describe("an accepted work item of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;

  beforeAll(async () => {
    await viewers.start("agent-track-accepted-");
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("shows its state as accepted, not failing, on the work page", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/work/", "/work/");
    const api = row(page, "Points API");
    expect(await api.count()).toBe(1);
    expect(await api.innerText()).toMatch(/^to deliver/);
    expect(await api.innerText()).not.toMatch(/fail/);
    expect(await step(api, "Validate").innerText()).toMatch(
      /Validate:\s*accepted/,
    );
    expect(await api.innerText()).toContain(`${decision} accepts c2.`);
    // The summary counts it under its state, never as failing.
    const summary = page.getByRole("list", {name: "Work items by state"});
    expect(await summary.innerText()).toMatch(/to deliver\s*1/);
    expect(await summary.innerText()).not.toContain("failing");
  });

  it("counts it as done in its package and for its dependent", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/work/", "/work/");
    const rollout = page.getByRole("region", {
      name: "Points rollout",
      exact: true,
    });
    expect(await rollout.innerText()).toMatch(/^Points rollout\s*waiting/);
    expect(await rollout.getByText("failing", {exact: true}).count()).toBe(0);
    const email = row(page, "Points email");
    expect(await email.innerText()).toMatch(/^to implement/);
    expect(await step(email, "Implement").innerText()).toMatch(
      /not started\s+\(the next step\)/,
    );
    // A row names a dependency only when the dependency is not done.
    expect(await email.innerText()).not.toMatch(/Depends on|Waits on/);
    // The dependency graph of the package names the same state in words,
    // and draws the dependency as done.
    expect(
      await rollout
        .getByRole("link", {name: "Points API: to deliver, accepted"})
        .count(),
    ).toBe(1);
    const graph = rollout.getByRole("figure");
    expect(await graph.innerText()).toContain("The dependency is done");
    expect(await graph.innerText()).not.toContain("not done");
    // The validation phase of the overview counts it with the passed items.
    await visit(page, viewer.base + "/", "/");
    const main = page.getByRole("main");
    const validation = main.getByRole("listitem").filter({
      has: page.getByRole("link", {name: "Validation", exact: true}),
    });
    expect(await validation.innerText()).toMatch(/1 of 3\s+work items/);
    await main.getByText("What the numbers count", {exact: true}).click();
    expect(await main.innerText()).toContain(
      "1 of 3 work items passed, proven or accepted",
    );
  });

  it("shows the dependent as ready to implement with its dependency done", async () => {
    const {page, viewer} = session;
    await visit(
      page,
      viewer.base + "/work/points-email-t6jw",
      "/work/points-email-t6jw",
    );
    expect(await state(page)).toMatch(/^State:\s+to implement/);
    const status = page.getByRole("region", {name: "Status"});
    expect(await status.innerText()).toContain(
      "Implement the item (implementing-work-item).",
    );
    const dependencies = page.getByRole("region", {name: "Dependencies"});
    expect(await dependencies.innerText()).toMatch(
      /Depends on\s+Points API: done \(accepted\)/,
    );
  });

  it("shows the accepted criterion with the verdict result and the decision on its page", async () => {
    const {page, viewer} = session;
    await visit(
      page,
      viewer.base + "/work/points-api-r2xk",
      "/work/points-api-r2xk",
    );
    expect(await state(page)).toMatch(/^State:\s+to deliver/);
    const status = page.getByRole("region", {name: "Status"});
    expect(await step(status, "Validate").innerText()).toMatch(
      /Validate\s*:\s*accepted\s+Verdict, independent/,
    );
    // The entry of the accepted criterion is open, so its acceptance shows.
    const c2 = criterion(page, "c2");
    expect(await c2.innerText()).toMatch(/^accepted\s+c2/);
    expect(await c2.innerText()).toContain(
      `The verdict gives fail. ${decision} accepts this result, so the item does not count as failing.`,
    );
    expect(await c2.getByRole("link", {name: decision}).count()).toBe(1);
    expect(await criterion(page, "c1").innerText()).toMatch(/^pass\s+c1/);
  });

  it("shows the verdict as accepted with its result and the decision", async () => {
    const {page, viewer} = session;
    await visit(
      page,
      viewer.base + "/verdicts/points-api-r2xk",
      "/verdicts/points-api-r2xk",
    );
    expect(await state(page)).toMatch(/^State:\s+accepted/);
    const status = page.getByRole("region", {name: "Status"});
    expect(await status.innerText()).toContain(
      `1 of 2 criteria pass. c2 fails, and ${decision} accepts it.`,
    );
    const c2 = criterion(page, "c2");
    expect(await c2.innerText()).toMatch(/^accepted\s+c2/);
    expect(await c2.innerText()).toContain(
      `The verdict gives fail. ${decision} accepts this result, so the item does not count as failing.`,
    );
    expect(await c2.getByRole("link", {name: decision}).count()).toBe(1);
  });
});
