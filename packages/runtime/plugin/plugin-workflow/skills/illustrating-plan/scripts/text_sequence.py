"""The sequence form in text: the nodes side by side, and the arrows in their order from the top."""

from __future__ import annotations

import textwrap

from diagram_model import Diagram
from text_graph import box_lines, box_text

_GAP = 3
_LOOP = 3


def sequence_lines(diagram: Diagram, label_width: int) -> list[str]:
    """Draws a checked diagram of the sequence form. The same diagram always gives the same lines."""
    texts = [box_text(node, label_width) for node in diagram.nodes]
    widths = [max(len(line) for line in text) + 4 for text in texts]
    middle: dict[str, int] = {}
    left: list[int] = []
    for index, node in enumerate(diagram.nodes):
        at = 0
        if index:
            previous = diagram.nodes[index - 1]
            beside = left[-1] + widths[index - 1] + _GAP
            apart = middle[previous.id] + label_width + 4 - widths[index] // 2
            at = max(beside, apart)
        left.append(at)
        middle[node.id] = at + widths[index] // 2
    lifelines = sorted(middle.values())
    rows: list[dict[int, str]] = []

    def row() -> dict[int, str]:
        rows.append({column: "|" for column in lifelines})
        return rows[-1]

    def write(cells: dict[int, str], column: int, text: str) -> None:
        for offset, character in enumerate(text):
            cells[column + offset] = character

    height = max(len(text) for text in texts) + 2
    for at in range(height):
        cells = row()
        for index, text in enumerate(texts):
            box = box_lines(text, widths[index])
            if at < len(box):
                cells.pop(middle[diagram.nodes[index].id], None)
                write(cells, left[index], box[at])
    for edge in diagram.edges:
        row()
        start, end = middle[edge.upper], middle[edge.lower]
        if start == end:
            label = textwrap.wrap(edge.label, label_width) if edge.label else []
            for at, loop in enumerate(("--+", "<-+")):
                cells = row()
                write(cells, start + 1, loop)
                if at < len(label):
                    write(cells, start + _LOOP + 3, label[at])
            for line in label[2:]:
                write(row(), start + _LOOP + 3, line)
            continue
        low, high = min(start, end), max(start, end)
        for line in textwrap.wrap(edge.label, high - low - 3) if edge.label else []:
            write(row(), low + 2, line)
        cells = row()
        for column in range(low + 1, high):
            cells[column] = " " if edge.answer and (column - low) % 2 == 0 else "-"
        if end > start:
            write(cells, high - 2, "->")
        else:
            write(cells, low + 1, "<-")
    row()
    width = max(max(cells) for cells in rows) + 1
    return ["".join(cells.get(column, " ") for column in range(width)).rstrip() for cells in rows]
