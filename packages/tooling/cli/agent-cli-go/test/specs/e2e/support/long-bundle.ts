import {readFile, writeFile} from "node:fs/promises";
import {join} from "node:path";

/** The decisions that lengthen adds, by state. */
export const decisions = {
  settled: [
    "Voucher for a late parcel",
    "Voucher for a damaged parcel",
    "Card refunds go back to the card",
    "Café orders refund in cash",
    "Refund the delivery fee of a late parcel",
    "Keep the gift wrap fee",
    "Refund a split order in one payment",
    "Round a refund to whole cents",
    "Refund in the currency of the order",
    "Hold a refund above the fraud limit",
    "Send one email for each refund",
    "Show the refund on the order page",
    "Log each refund with its return scan",
    "Retry a failed refund three times",
  ],
  deprecated: [
    "Old voucher rule of the support desk",
    "Old card rule of the support desk",
    "Old cash rule of the support desk",
    "Old ledger rule of the support desk",
  ],
  open: ["Voucher limit for one shopper"],
};

/** The runs that lengthen adds: the skill of each, by the day of November. */
export const runs: Record<number, string[]> = {
  13: [
    "settling-questions",
    "writing-plan",
    "settling-questions",
    "implementing-work-item",
    "settling-questions",
    "implementing-work-item",
  ],
  12: [
    "settling-questions",
    "implementing-work-item",
    "implementing-work-item",
    "implementing-work-item",
  ],
  7: ["researching-change", "researching-change"],
};

/**
 * The place in the code that lengthen names in the notes of Refund API for
 * the decision Refund within one day: a path that has no space to break at.
 */
export const codePlace =
  "packages/shop-app/internal/refunds/ledger/adapters/postgres/refund_ledger_entry_repository.go:128";

/** The number of work items, findings and questions that lengthen adds. */
export const added = {items: 10, findings: 12, questions: 12};

const two = (n: number): string => String(n).padStart(2, "0");

/** The suffix of a file name: the place in the letters of base 32. */
const suffix = (at: number): string =>
  Array.from(
    {length: 4},
    (_, digit) => "abcdefghijklmnopqrstuvwxyz234567"[(at >> (5 * digit)) & 31],
  ).join("");

/** The slug of a title with the suffix of its place. */
const slug = (title: string, at: number): string =>
  title
    .normalize("NFD")
    .replaceAll(/\p{M}/gu, "")
    .toLowerCase()
    .replaceAll(/[^a-z0-9]+/g, "-") +
  "-" +
  suffix(at);

/** The settled decision that replaces each deprecated one, by their places. */
const replaces = new Map(
  decisions.deprecated.map((title, old) => [
    old,
    `decisions/${slug(title, decisions.settled.length + old)}`,
  ]),
);

const decision = (title: string, at: number, state: string): string => {
  const settled = state === "open" ? "open" : "settled";
  const old = at - decisions.settled.length;
  const replaced = replaces.get(at);
  const status =
    state === "deprecated"
      ? `status: deprecated\nsuperseded_by: decisions/${slug(decisions.settled[old] ?? "", old)}\n`
      : "";
  const supersedes =
    state === "settled" && replaced ? `supersedes: [${replaced}]\n` : "";
  // The settled decisions are of two days, so their list has two groups.
  const day = two(9 + (at % 2));
  return `---
type: Workflow Decision
schema: workflow/decision/1
title: ${title}
description: ${title}.
generated: {by: settling-questions/7.0.0, at: 2026-11-${day}T11:${two(at)}:00Z}
${status}state: ${settled}
owner: payments
${supersedes}answers: []
---

# Decision

${title}.
`;
};

const run = (skill: string, day: number, at: number): string => `---
type: Workflow Log Entry
schema: workflow/log-entry/1
title: Run ${String(at + 1)} of ${skill}
description: Run ${String(at + 1)} of ${skill}.
generated: {by: ${skill}/7.0.0, at: 2026-11-${two(day)}T13:${two(at)}:00Z}
skill: ${skill}
action: Update
touched:
  - plan
---

Run ${String(at + 1)} of ${skill}.
`;

/**
 * Lengthens a copy of the order-refunds bundle, so each of its lists has
 * more records than a reader finds by reading: decisions, runs, work items,
 * findings and questions of research. The notes of Refund API also name a
 * place in the code for a decision.
 */
export async function lengthen(bundle: string): Promise<void> {
  let at = 0;
  for (const [state, titles] of Object.entries(decisions)) {
    for (const title of titles) {
      const name = `${slug(title, at)}.md`;
      await writeFile(
        join(bundle, "decisions", name),
        decision(title, at, state),
      );
      at++;
    }
  }
  for (const [day, skills] of Object.entries(runs)) {
    for (const [place, skill] of skills.entries()) {
      const name = `2026-11-${two(Number(day))}-${skill}-${suffix(at)}.md`;
      await writeFile(
        join(bundle, "log", name),
        run(skill, Number(day), place),
      );
      at++;
    }
  }
  const work = join(bundle, "work");
  const like = await readFile(join(work, "refund-email-c5rt.md"), "utf8");
  for (let item = 0; item < added.items; item++) {
    const title = `Refund notice ${two(item + 1)}`;
    await writeFile(
      join(work, `${slug(title, at)}.md`),
      like.replaceAll("Refund email", title),
    );
    at++;
  }
  const critique = join(bundle, "critiques", "refund-plan-phue.md");
  const severities = ["high", "medium", "low"];
  const findings = Array.from({length: added.findings}, (_, finding) => {
    const id = `f${String(finding + 3)}`;
    return `  - id: ${id}
    title: Gap ${two(finding + 1)} of the refund plan
    severity: ${severities[finding % 3] ?? "low"}
    confidence: possible
    pass: first
    section: Scope
    failure_mode: The gap ${id} stays open.
    evidence: The plan does not name it.
    direction: Name it.
`;
  });
  const reviewed = await readFile(critique, "utf8");
  await writeFile(
    critique,
    reviewed.replace(
      "\n---\n\n# Findings",
      `\n${findings.join("")}---\n\n# Findings`,
    ),
  );
  const notes = join(bundle, "implementation", "refund-api-k3ne", "notes.md");
  await writeFile(
    notes,
    (await readFile(notes, "utf8")).replace(
      "decision_notes: []\n",
      `decision_notes:\n  - decision: decisions/refund-window-7k2f\n    location: ${codePlace}\n    note: The window of one day starts with the return scan.\n`,
    ),
  );
  const research = join(bundle, "research", "refund-sources-4hki.md");
  const questions = Array.from(
    {length: added.questions},
    (_, question) =>
      `  - id: source-${two(question + 1)}\n    text: Which system starts the refund of source ${two(question + 1)}?\n`,
  );
  const researched = await readFile(research, "utf8");
  await writeFile(
    research,
    researched.replace(
      "page_corrections:\n",
      `${questions.join("")}page_corrections:\n`,
    ),
  );
}
