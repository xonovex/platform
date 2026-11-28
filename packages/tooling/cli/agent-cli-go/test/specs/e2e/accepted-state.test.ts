import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {fixtures, harness, visit, type Session} from "./support/viewer.js";

// loyalty-points holds Points API, whose verdict fails c2 and whose failure
// the decision "The slow points API ships as it is" accepts, and Points
// email, which depends on it.
const bundle = join(fixtures, "loyalty-points");
const decision = "The slow points API ships as it is";

/** The row of the work item: the list item with its title link and its concept ID. */
function row(page: Page, title: string, id: string): Locator {
  return page
    .getByRole("listitem")
    .filter({has: page.getByRole("link", {name: title, exact: true})})
    .filter({has: page.getByText(id, {exact: true})});
}

/** The step of the track of a row, by its label. */
function step(within: Locator, label: string): Locator {
  return within.getByRole("listitem").filter({hasText: label});
}

/** The row of a table with the criterion ID in its first cell. */
function criterion(page: Page, id: string): Locator {
  return page
    .getByRole("row")
    .filter({has: page.getByRole("cell", {name: id, exact: true})});
}

describe("an accepted work item of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;

  beforeAll(async () => {
    await viewers.start("agent-cli-accepted-");
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("shows its state as accepted, not failing, on the work page", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/work/", "/work/");
    const api = row(page, "Points API", "work/points-api-r2xk");
    expect(await api.count()).toBe(1);
    expect(await api.innerText()).toMatch(/^to deliver/);
    expect(await api.innerText()).not.toMatch(/fail/);
    expect(await step(api, "Validate").innerText()).toMatch(
      /Validate\s+accepted\s+Verdict, independent/,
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
    const email = row(page, "Points email", "work/points-email-t6jw");
    expect(await email.innerText()).toMatch(/^to implement/);
    expect(await step(email, "Implement").innerText()).toMatch(
      /not started\s+\(the next step\)/,
    );
    expect(await email.innerText()).toContain(
      "Depends on: Points API: done (accepted)",
    );
    // The dependency graph of the package names the same state in words.
    expect(
      await rollout
        .getByRole("link", {name: "Points API: to deliver, accepted"})
        .count(),
    ).toBe(1);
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
    const status = page.getByRole("region", {name: "Status"});
    expect(await status.innerText()).toMatch(/^Status\s+to implement/);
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
    const status = page.getByRole("region", {name: "Status"});
    expect(await status.innerText()).toMatch(/^Status\s+to deliver/);
    expect(await step(status, "Validate").innerText()).toMatch(
      /Validate\s+accepted/,
    );
    expect(await page.getByRole("main").innerText()).toContain(
      `${decision} accepts the fail result of c2. The verdict still gives fail for c2. The item does not count as failing.`,
    );
    const c2 = criterion(page, "c2");
    expect(await c2.innerText()).toMatch(
      new RegExp(`accepted\\s+verdict: fail\\s+by ${decision}`),
    );
    expect(await c2.getByRole("link", {name: decision}).count()).toBe(1);
    expect(await criterion(page, "c1").innerText()).toMatch(/\bpass\b/);
  });

  it("shows the verdict as accepted with its result and the decision", async () => {
    const {page, viewer} = session;
    await visit(
      page,
      viewer.base + "/verdicts/points-api-r2xk",
      "/verdicts/points-api-r2xk",
    );
    const status = page.getByRole("region", {name: "Status"});
    expect(await status.innerText()).toMatch(/^Status\s+accepted/);
    expect(await status.innerText()).toContain(
      `1 of 2 criteria pass. c2 fails, and ${decision} accepts it.`,
    );
    const c2 = criterion(page, "c2");
    expect(await c2.innerText()).toMatch(
      new RegExp(`accepted\\s+verdict: fail\\s+by ${decision}`),
    );
    expect(await c2.getByRole("link", {name: decision}).count()).toBe(1);
  });
});
