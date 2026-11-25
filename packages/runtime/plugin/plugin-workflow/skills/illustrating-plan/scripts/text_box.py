"""The box of a node in text: its lines and its border."""

from __future__ import annotations

import textwrap

from diagram_model import Node


def box_text(node: Node, label_width: int) -> list[str]:
    """The lines of text inside the box of a node: its label, its note and its state."""
    lines = textwrap.wrap(node.label, label_width) or [node.label]
    if node.note is not None:
        lines += textwrap.wrap(f"({node.note})", label_width)
    if node.state is not None:
        lines.append(f"[{node.state}]")
    return lines


def box_lines(text: list[str], width: int) -> list[str]:
    """A box of a width around lines of text."""
    edge = "+" + "-" * (width - 2) + "+"
    return [edge, *(f"| {line.ljust(width - 4)} |" for line in text), edge]
