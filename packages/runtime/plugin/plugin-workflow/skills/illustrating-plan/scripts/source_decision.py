"""The decision source: the options of one decision as a choice, from the text of its file."""

from __future__ import annotations

import re
from collections.abc import Mapping

from diagram_model import Choice, Diagram, ModelErrors, Option

OPTIONS_HEADING = "# Options considered"
_CHOSEN = re.compile(r"\s*\(chosen\)\s*$", re.IGNORECASE)
_CELL_BREAK = re.compile(r"(?<!\\)\|")
_RULE = re.compile(r"^:?-+:?$")
_SCORE = re.compile(r"^(\d{1,3})\s*%?$")
_TEXT_COLUMNS = ("gains", "costs")


def _cells(line: str) -> list[str]:
    inner = line.strip()
    inner = inner.removeprefix("|")
    inner = inner[:-1] if inner.endswith("|") and not inner.endswith("\\|") else inner
    return [cell.strip().replace("\\|", "|") for cell in _CELL_BREAK.split(inner)]


def options_table(body: str) -> tuple[list[str], list[list[str]]] | None:
    """The header and the rows of the table under the options heading of a decision, or None."""
    lines = body.replace("\r\n", "\n").split("\n")
    start = next((at for at, line in enumerate(lines) if line.strip() == OPTIONS_HEADING), None)
    if start is None:
        return None
    table: list[str] = []
    for line in lines[start + 1 :]:
        if line.lstrip().startswith("|"):
            table.append(line)
        elif table or line.startswith("#"):
            break
    if len(table) < 3 or not all(_RULE.match(cell) for cell in _cells(table[1])):
        return None
    return _cells(table[0]), [_cells(line) for line in table[2:]]


def option_key(name: str) -> str:
    """The letter or number that starts an option name such as "A. Device id", or the whole name."""
    lead = re.match(r"^([A-Za-z0-9]{1,3})[.):]\s", name)
    return lead.group(1) if lead else name


def decision_choice(
    title: str, state: str, body: str, pictures: Mapping[str, Diagram] | None = None, chosen: str | None = None
) -> Choice | ModelErrors:
    """Reads the options table of a decision.

    A column named Gains or Costs gives that text, and every other column after the first is a
    criterion with a score from 0 to 100. An option is the chosen one when its name ends with
    "(chosen)", or when chosen names it. pictures gives the diagram of an option by its name or by
    the letter that starts its name.
    """
    table = options_table(body)
    if table is None:
        return ModelErrors((f'the decision has no table under "{OPTIONS_HEADING}"',))
    header, rows = table
    columns = [cell.lower() for cell in header]
    criteria = [header[at] for at in range(1, len(header)) if columns[at] not in _TEXT_COLUMNS]
    messages: list[str] = []
    options: list[Option] = []
    used: set[str] = set()
    for row in rows:
        cells = [*row, *[""] * (len(header) - len(row))]
        marked = bool(_CHOSEN.search(cells[0]))
        name = _CHOSEN.sub("", cells[0]).strip()
        if not name:
            continue
        texts: dict[str, str | None] = {"gains": None, "costs": None}
        scores: list[int | None] = []
        for at in range(1, len(header)):
            if columns[at] in _TEXT_COLUMNS:
                texts[columns[at]] = cells[at] or None
                continue
            score = _SCORE.match(cells[at])
            scores.append(int(score.group(1)) if score else None)
            if cells[at] and not score:
                messages.append(f"option {name!r}: the cell under {header[at]!r} is not a score from 0 to 100")
        keys = [key for key in (name, option_key(name)) if pictures and key in pictures]
        used.update(keys)
        options.append(
            Option(
                name,
                marked or chosen in (name, option_key(name)),
                texts["gains"],
                texts["costs"],
                tuple(scores),
                pictures[keys[0]] if pictures and keys else None,
            )
        )
    names = [key for option in options for key in (option.name, option_key(option.name))]
    messages += [f"the pictures name the option {key!r}, which the decision does not have" for key in pictures or () if key not in used]
    if chosen is not None and chosen not in names:
        messages.append(f"the chosen option {chosen!r} is not an option of the decision")
    return ModelErrors(tuple(messages)) if messages else Choice(title, state, tuple(criteria), tuple(options))
