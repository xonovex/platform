"""The text presentation: a view in plain characters, for a reply or a terminal."""

from __future__ import annotations

import textwrap

from diagram_model import KINDS, Choice, Diagram, View
from text_graph import graph_lines
from text_sequence import sequence_lines

DEFAULT_LABEL_WIDTH = 24
_PROSE_WIDTH = 78
_NAME_WIDTH = 40


def _drawn(diagram: Diagram, label_width: int) -> list[str]:
    draw = graph_lines if KINDS[diagram.kind].form == "graph" else sequence_lines
    return draw(diagram, label_width)


def _legend(diagrams: list[Diagram]) -> list[str]:
    """The meaning of an arrow and of each state in use, for diagrams of one kind."""
    if not diagrams:
        return []
    kind = KINDS[diagrams[0].kind]
    used = {node.state for diagram in diagrams for node in diagram.nodes}
    return [kind.arrow, *(f"[{name}]: {state.meaning}." for name, state in kind.states.items() if name in used)]


def _table(headers: list[str], rows: list[list[str]]) -> list[str]:
    """A table whose first column wraps and whose other columns hold short values."""
    wrapped = [[textwrap.wrap(row[0], _NAME_WIDTH) or [""], *row[1:]] for row in rows]
    widths = [max(len(headers[0]), *(len(line) for row in wrapped for line in row[0]))]
    widths += [max(len(headers[at]), *(len(row[at]) for row in wrapped)) for at in range(1, len(headers))]
    rule = "+" + "+".join("-" * (width + 2) for width in widths) + "+"

    def line(first: str, others: list[str]) -> str:
        cells = [first.ljust(widths[0]), *(other.rjust(widths[at + 1]) for at, other in enumerate(others))]
        return "| " + " | ".join(cells) + " |"

    lines = [rule, line(headers[0], headers[1:]), rule]
    for row in wrapped:
        lines.append(line(row[0][0], row[1:]))
        lines += [line(more, [""] * (len(headers) - 1)) for more in row[0][1:]]
    return [*lines, rule]


def _prose(label: str, text: str | None) -> list[str]:
    if text is None:
        return []
    return textwrap.wrap(f"{label}: {text}", _PROSE_WIDTH, initial_indent="  ", subsequent_indent="    ")


def _choice_lines(choice: Choice, label_width: int) -> list[str]:
    lines = [f"{choice.title} [{choice.state}]", ""]
    for option in choice.options:
        lines.append(f"{option.name} (chosen)" if option.chosen else option.name)
        if option.diagram is not None:
            lines += ["", *(f"  {line}".rstrip() for line in _drawn(option.diagram, label_width)), ""]
        lines += [*_prose("Gains", option.gains), *_prose("Costs", option.costs), ""]
    picked = any(option.chosen for option in choice.options)
    if choice.criteria or picked:
        headers = ["Option", *choice.criteria, *(["Choice"] if picked else [])]
        rows = [
            [
                option.name,
                *("-" if score is None else str(score) for score in option.scores),
                *(["chosen" if option.chosen else ""] if picked else []),
            ]
            for option in choice.options
        ]
        lines += [*_table(headers, rows), ""]
    lines += _legend([option.diagram for option in choice.options if option.diagram is not None])
    while lines[-1] == "":
        lines.pop()
    return [line for at, line in enumerate(lines) if line or lines[at - 1]]


def render_text(view: View, label_width: int = DEFAULT_LABEL_WIDTH) -> str:
    """Draws a checked view. The same view always gives the same text."""
    if isinstance(view, Choice):
        return "\n".join(_choice_lines(view, label_width)) + "\n"
    return "\n".join([view.title, "", *_drawn(view, label_width), "", *_legend([view])]) + "\n"
