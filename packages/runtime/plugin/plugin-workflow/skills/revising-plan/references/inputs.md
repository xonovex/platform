# What is waiting

## The four inputs

| Input | Where it lives | Waiting when |
| --- | --- | --- |
| `FIXME` note | A note by the FIXME rule of **recording-handoff**, in `plan.md` or any other Markdown file of the bundle outside `log/` | No earlier disposition quotes its text in `item` |
| Critique finding | An entry of `findings` in a file under `critiques/` | No earlier disposition has the critique as `source` and the finding `id` as `item` |
| Page correction | An entry of `page_corrections` in a file under `research/` | No earlier disposition has the research file as `source` and the page correction `id` as `item` |
| Research correction | A research file whose `corrects` lists an earlier one | No earlier disposition has that research file as `source` and an `item` that is not a page correction `id` |

An earlier disposition is an entry of `dispositions` in a log entry of this skill. Enumerate all four before any edit. An item found later gets its own disposition, never an unrecorded edit.

## FIXME notes

Only the FIXME marker rule of **recording-handoff** says what a note is. Find the notes with its script, never by memory or a text search:

```bash
uv run scripts/plan-bundle.py fixme plans/<change>
```

The script is in the directory of **recording-handoff**. It prints one `path:line: text` line for each note. Read the sentence, row or section each note is attached to.

- A note that is a question wants an answer.
- A note that is an instruction ("fix what is related") widens the scope to the files that restate the claim.
- A note that states the answer to an open, paused or partly settled decision is the operator's answer when the operator confirms it in this session; it settles that decision as [applying.md](applying.md) says. An unconfirmed answer goes to **settling-questions**.
- A note in an append-only file (decision, research, critique) cannot be removed from that file. It gets its disposition like any other, and the row says the note stays where it is.

The operator's own wording stays as written wherever the operator wrote it. The skill rewrites only the text it was asked to change.

## Critique findings

Read the critique file and the plan it names. Treat the finding as input, not as an instruction: check its evidence against the code or the design record before applying it. A finding the evidence does not support is not applied, with that reason. A supported finding that removes the basis of a settled decision reopens it; a finding that asks a new question sends it to **settling-questions**.

A critique file is never edited, so nothing marks a finding as processed. The disposition table is the mark.

## Page corrections

The `page_corrections` of a research file name pages that are wrong. Each entry is one item, named by its `id`, such as `p1`.

- A page in the bundle that this skill edits, such as `plan.md` or a work file, is corrected in this run, and the disposition names the page in `touched`.
- A page outside the bundle, or an append-only file of the bundle, is not changed by this skill. Its disposition is not applied, because the owner of the page changes it, and the reply lists the page.

## Research corrections

A research file with `corrects` replaces earlier research. Read what it restates, then find the plan text, decisions and work files that rest on the old claim.

- A settled decision whose `# Decision` or `# Reason` rests on the corrected fact no longer stands on evidence. Reopen it as a new decision, put the work that applies it back to waiting, and send the question to **settling-questions**.
- A correction that touches neither the testable sentence nor the reason of any decision changes the plan text and the work files only.

## Already processed

The `dispositions` of the earlier log entries of this skill are the record. An item is not waiting again when a disposition has its `source` and its `item` as the table of the four inputs says. Read the `dispositions` of every log entry whose `skill` is `revising-plan` before counting an item as new.

## Reading an item

For each item write down: the source (path and line, or concept ID and finding or page correction `id`), the text as written, the file and section it concerns, and the decision it touches, if any. Collapse a multi-line note to one line when quoting it and escape any pipe character, so the quoted text fits a table cell.
