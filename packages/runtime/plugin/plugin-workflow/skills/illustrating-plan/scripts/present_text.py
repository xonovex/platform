"""The text presentation: boxes and arrows in plain characters, for a reply or a terminal.

Every arrow can be followed without doubt. All arrows that leave one box share one line, and a line
of one box never joins a line of another box: two lines only cross, and a crossing shows as a
straight upright line through a level line. A `+` is always a turn or a branch of one box's line.
"""

from __future__ import annotations

import textwrap
from dataclasses import dataclass

from diagram_model import KINDS, Diagram
from diagram_rows import Rows, Slot, diagram_rows

DEFAULT_LABEL_WIDTH = 24
_GAP = 3
_STEP = 2
_WAYPOINT_WIDTH = 3


@dataclass(frozen=True)
class _Shape:
    lines: tuple[str, ...]
    width: int
    height: int


class _TooNarrow(Exception):
    """A slot has too few free columns for the arrows that arrive at it."""

    def __init__(self, slot: str) -> None:
        super().__init__(slot)
        self.slot = slot


def _shape(slot: Slot, label_width: int, arriving: int, extra: int) -> _Shape:
    if slot.node is None:
        return _Shape((), _WAYPOINT_WIDTH + extra, 1)
    node = slot.node
    lines = textwrap.wrap(node.label, label_width) or [node.label]
    if node.note is not None:
        lines += textwrap.wrap(f"({node.note})", label_width)
    if node.state is not None:
        lines.append(f"[{node.state}]")
    inner = max(len(line) for line in lines)
    return _Shape(tuple(lines), max(inner + 4, 2 * arriving + 3) + extra, len(lines) + 2)


def _settle(
    row: tuple[Slot, ...], shapes: dict[str, _Shape], x: dict[str, int], beside: dict[str, list[str]]
) -> None:
    """Moves each slot of a row as near to the middle of its neighbours as the order of the row allows.

    A slot without a neighbour wants to stay where it is. The slots keep their order and their gap,
    and the sum of the squared distances to the wanted places is the smallest possible.
    """

    def middle(slot_id: str) -> int:
        return x[slot_id] + shapes[slot_id].width // 2

    offsets: list[int] = []
    for slot in row:
        offsets.append(offsets[-1] + shapes[row[len(offsets) - 1].id].width + _GAP if offsets else 0)
    blocks: list[tuple[int, int]] = []
    for slot, offset in zip(row, offsets):
        near = [middle(other) for other in beside.get(slot.id, ())]
        want = sum(near) // len(near) - shapes[slot.id].width // 2 if near else x[slot.id]
        total, count = want - offset, 1
        while blocks and blocks[-1][0] * count > total * blocks[-1][1]:
            earlier_total, earlier_count = blocks.pop()
            total, count = total + earlier_total, count + earlier_count
        blocks.append((total, count))
    starts = [total // count for total, count in blocks for _ in range(count)]
    for slot, start, offset in zip(row, starts, offsets):
        x[slot.id] = start + offset


def _place(
    rows: Rows, shapes: dict[str, _Shape], above: dict[str, list[str]], below: dict[str, list[str]]
) -> dict[str, int]:
    x: dict[str, int] = {}
    for row in rows.rows:
        at = 0
        for slot in row:
            x[slot.id] = at
            at += shapes[slot.id].width + _GAP
    for _ in range(2):
        for row in rows.rows[1:]:
            _settle(row, shapes, x, above)
        for row in reversed(rows.rows[:-1]):
            _settle(row, shapes, x, below)
    for row in rows.rows[1:]:
        _settle(row, shapes, x, above)
    left = min(x.values())
    return {slot_id: at - left for slot_id, at in x.items()}


def _room(free: list[int], after: int) -> int:
    """How many more arrows can arrive right of a column, each two columns from the one before."""
    count = 0
    for column in free:
        if column >= after + _STEP:
            count += 1
            after = column
    return count


def _ports(
    rows: Rows, shapes: dict[str, _Shape], x: dict[str, int], above: dict[str, list[str]]
) -> tuple[dict[str, int], dict[tuple[str, str], int]]:
    """The column where the line of each slot leaves it, and the column where each arrow arrives.

    No two upright lines between two rows stand in the same column or in neighbouring columns, so
    the end of a level line never touches the line of another slot. An arrow may arrive in the
    column where its own line leaves: it then goes straight down.
    """
    leave: dict[str, int] = {}
    arrive: dict[tuple[str, str], int] = {}
    for slot in rows.rows[0]:
        leave[slot.id] = x[slot.id] + shapes[slot.id].width // 2
    for band, lower_row in enumerate(rows.rows[1:]):
        taken = {leave[link.upper] for link in rows.links[band]}
        for slot in lower_row:
            width = shapes[slot.id].width
            columns = range(x[slot.id], x[slot.id] + width) if slot.node is None else range(x[slot.id] + 1, x[slot.id] + width - 1)
            free = [column for column in columns if all(abs(column - other) >= _STEP for other in taken)]
            uppers = sorted(above.get(slot.id, ()), key=lambda upper: leave[upper])
            last = -_STEP
            for index, upper in enumerate(uppers):
                still = len(uppers) - 1 - index
                spread = x[slot.id] + width // 2 + _STEP * index - (len(uppers) - 1)
                straight = [leave[upper]] if leave[upper] in columns else []
                choices = [
                    column
                    for column in (*free, *straight)
                    if column >= last + _STEP and _room(free, column) >= still
                ]
                if not choices:
                    raise _TooNarrow(slot.id)
                last = min(choices, key=lambda column: (column != leave[upper], abs(column - spread), column))
                arrive[(upper, slot.id)] = last
            leave[slot.id] = last if slot.node is None else x[slot.id] + width // 2
    return leave, arrive


@dataclass(frozen=True)
class _Line:
    """The line of one upper slot in a band: its level part, or none when it goes straight down."""

    upper: str
    lowers: tuple[str, ...]
    left: int
    right: int
    track: int | None


def _lines(
    band: int, rows: Rows, leave: dict[str, int], arrive: dict[tuple[str, str], int], below: dict[str, list[str]]
) -> tuple[list[_Line], int]:
    spans = []
    for slot in rows.rows[band]:
        lowers = tuple(below.get(slot.id, ()))
        if not lowers:
            continue
        columns = [leave[slot.id], *(arrive[(slot.id, lower)] for lower in lowers)]
        spans.append((min(columns), max(columns), slot.id, lowers))
    ends: list[int] = []
    lines: list[_Line] = []
    for left, right, upper, lowers in sorted(spans):
        if left == right:
            lines.append(_Line(upper, lowers, left, right, None))
            continue
        track = next((index for index, end in enumerate(ends) if end + 1 < left), len(ends))
        if track == len(ends):
            ends.append(right)
        else:
            ends[track] = right
        lines.append(_Line(upper, lowers, left, right, track))
    return lines, len(ends)


def render_text(diagram: Diagram, label_width: int = DEFAULT_LABEL_WIDTH) -> str:
    """Draws a checked diagram. The same diagram always gives the same text."""
    rows = diagram_rows(diagram)
    above: dict[str, list[str]] = {}
    below: dict[str, list[str]] = {}
    for band_links in rows.links:
        for link in band_links:
            above.setdefault(link.lower, []).append(link.upper)
            below.setdefault(link.upper, []).append(link.lower)
    extra: dict[str, int] = {}
    while True:
        shapes = {
            slot.id: _shape(slot, label_width, len(above.get(slot.id, ())), extra.get(slot.id, 0))
            for row in rows.rows
            for slot in row
        }
        x = _place(rows, shapes, above, below)
        try:
            leave, arrive = _ports(rows, shapes, x, above)
        except _TooNarrow as narrow:
            extra[narrow.slot] = extra.get(narrow.slot, 0) + 2
            continue
        break

    names = [layer for layer in rows.layers if layer is not None]
    gutter = max(len(name) for name in names) + 2 if names else 0
    level: dict[tuple[int, int], str] = {}
    upright: dict[tuple[int, int], str] = {}
    marks: dict[tuple[int, int], str] = {}
    top = 0
    for index, row in enumerate(rows.rows):
        height = max(shapes[slot.id].height for slot in row)
        if rows.layers[index] is not None and (index == 0 or rows.layers[index - 1] != rows.layers[index]):
            for offset, character in enumerate(rows.layers[index] or ""):
                marks[(offset - gutter, top + 1)] = character
        for slot in row:
            shape = shapes[slot.id]
            if slot.node is None:
                for y in range(top, top + height):
                    upright[(leave[slot.id], y)] = "|"
                continue
            edge = "+" + "-" * (shape.width - 2) + "+"
            body = [edge, *(f"| {line.ljust(shape.width - 4)} |" for line in shape.lines), edge]
            for dy, text in enumerate(body):
                for dx, character in enumerate(text):
                    marks[(x[slot.id] + dx, top + dy)] = character
            if slot.id in below:
                for y in range(top + shape.height, top + height):
                    upright[(leave[slot.id], y)] = "|"
        top += height
        if index == len(rows.rows) - 1:
            break
        lines, tracks = _lines(index, rows, leave, arrive, below)
        waypoints = {slot.id for slot in rows.rows[index + 1] if slot.node is None}
        first, heads = top + 1, top + 1 + tracks
        for line in lines:
            turn = heads if line.track is None else first + line.track
            for y in range(top, turn):
                upright[(leave[line.upper], y)] = "|"
            if line.track is not None:
                for column in range(line.left, line.right + 1):
                    level[(column, turn)] = "-"
                marks[(leave[line.upper], turn)] = "+"
            for lower in line.lowers:
                column = arrive[(line.upper, lower)]
                if line.track is not None:
                    marks[(column, turn)] = "+"
                    for y in range(turn + 1, heads):
                        upright[(column, y)] = "|"
                marks[(column, heads)] = "|" if lower in waypoints else "v"
        top = heads + 1

    cells = {**level, **upright, **marks}
    width = max(column for column, _ in cells) + 1
    drawn = [
        "".join(cells.get((column, y), " ") for column in range(-gutter, width)).rstrip() for y in range(top)
    ]
    kind = KINDS[diagram.kind]
    used = {node.state for node in diagram.nodes}
    legend = [kind.arrow, *(f"[{name}]: {state.meaning}." for name, state in kind.states.items() if name in used)]
    return "\n".join([diagram.title, "", *drawn, "", *legend]) + "\n"
