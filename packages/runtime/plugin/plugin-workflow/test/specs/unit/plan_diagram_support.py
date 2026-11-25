"""Shared fixtures for the plan-diagram unit tests: the modules of the script and an arrow tracer."""

from __future__ import annotations

import importlib.machinery
import importlib.util
import re
import sys
from collections.abc import Buffer
from pathlib import Path
from types import ModuleType

sys.dont_write_bytecode = True

SCRIPTS = Path(__file__).resolve().parents[3] / "skills" / "illustrating-plan" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

import diagram_model as model
import diagram_rows as rows
import present_plantuml as plantuml
import present_text as text
import source_checks as checks
import source_decision as decision
import source_work as work

__all__ = ["checks", "command", "decision", "diagram", "model", "plantuml", "rows", "text", "traced_arrows", "work"]


class _NoBytecodeLoader(importlib.machinery.SourceFileLoader):
    def set_data(self, path: str, data: Buffer, *, _mode: int = 0o666) -> None:
        return None


def _load_command() -> ModuleType:
    name = "plan_diagram"
    if name in sys.modules:
        return sys.modules[name]
    path = SCRIPTS / "plan-diagram.py"
    loader = _NoBytecodeLoader(name, str(path))
    spec = importlib.util.spec_from_file_location(name, path, loader=loader)
    assert spec is not None
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    loader.exec_module(module)
    return module


command = _load_command()


def diagram(edges: list[tuple[str, str]], nodes: list[str] | None = None, kind: str = "work-dependencies"):
    """A diagram whose nodes are named by their ids, in the order given or in the order of the edges."""
    names = nodes if nodes is not None else list(dict.fromkeys(end for edge in edges for end in edge))
    return model.Diagram(
        kind, "Title", (), tuple(model.Node(name, name) for name in names), tuple(model.Edge(a, b) for a, b in edges)
    )


def traced_arrows(drawn: str) -> set[tuple[str, str]]:
    """Follows every line of a text diagram as a reader does, and returns the arrows it finds.

    The diagram must hold boxes with one line of text that is the id of the node. A reader goes down
    an upright line, takes a level line at a `+` in both directions, passes over an upright line that
    crosses it, goes down at every `+` of the level line, and arrives at a `v`.
    """
    grid = drawn.split("\n")

    def cell(column: int, row: int) -> str:
        return grid[row][column] if 0 <= row < len(grid) and 0 <= column < len(grid[row]) else " "

    boxes: dict[str, tuple[int, int, int]] = {}
    for row, line in enumerate(grid):
        for match in re.finditer(r"\| (\S+) *\|", line):
            if cell(match.start(), row - 1) == "+" and cell(match.start(), row + 1) == "+":
                boxes[match.group(1)] = (match.start(), match.end() - 1, row)

    def box_under(column: int, row: int) -> str:
        found = [name for name, (left, right, at) in boxes.items() if at - 1 == row and left <= column <= right]
        assert len(found) == 1, f"the arrow head at column {column}, row {row - 1} points at no box"
        return found[0]

    arrows: set[tuple[str, str]] = set()

    def down(column: int, row: int, source: str, seen: set[tuple[int, int]]) -> None:
        while True:
            character = cell(column, row)
            if character == "|":
                row += 1
            elif character == "v":
                arrows.add((source, box_under(column, row + 1)))
                return
            elif character == "+":
                along(column, row, source, seen)
                return
            else:
                raise AssertionError(f"the line of {source} ends in nothing at column {column}, row {row}")

    def below(column: int, row: int, source: str, seen: set[tuple[int, int]]) -> None:
        if cell(column, row + 1) in "|v+":
            down(column, row + 1, source, seen)

    def along(column: int, row: int, source: str, seen: set[tuple[int, int]]) -> None:
        if (column, row) in seen:
            return
        seen.add((column, row))
        below(column, row, source, seen)
        for step in (-1, 1):
            at = column + step
            while cell(at, row) in "-|+":
                if cell(at, row) == "+" and (at, row) not in seen:
                    seen.add((at, row))
                    below(at, row, source, seen)
                at += step

    for name, (left, right, row) in boxes.items():
        starts = [column for column in range(left, right + 1) if cell(column, row + 2) == "|"]
        assert len(starts) <= 1, f"more than one line leaves {name}"
        for column in starts:
            down(column, row + 2, name, set())
    return arrows
