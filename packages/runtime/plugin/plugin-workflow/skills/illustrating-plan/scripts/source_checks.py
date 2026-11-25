"""The checks source: the work of a change with the result of the criteria of each work item."""

from __future__ import annotations

from collections.abc import Sequence
from dataclasses import dataclass

from diagram_model import WORK_CHECKS, Diagram, Edge, Node
from source_work import WorkRecord


@dataclass(frozen=True)
class Verdict:
    """What the diagram needs of one verdict file: its work item, its time and its results."""

    work: str
    at: str
    independent: bool
    results: tuple[tuple[str, str], ...]


def _state(criteria: Sequence[str], verdict: Verdict | None) -> tuple[str, str]:
    """The state of a work item and the note under its title."""
    if verdict is None:
        return "unchecked", f"{len(criteria)} criteria, no verdict"
    result = dict(verdict.results)
    found = [result.get(criterion) for criterion in criteria]
    passed = sum(1 for one in found if one == "pass")
    state = (
        "failed"
        if "fail" in found
        else "blocked"
        if "blocked" in found
        else "passed"
        if criteria and passed == len(criteria)
        else "unchecked"
    )
    return state, f"{passed} of {len(criteria)} pass, {'independent' if verdict.independent else 'self-check'}"


def checks_diagram(
    title: str, records: Sequence[WorkRecord], criteria: dict[str, tuple[str, ...]], verdicts: Sequence[Verdict]
) -> Diagram:
    """Draws every current work item with the result of its newest verdict.

    A work package has no criteria, so it is drawn only where an arrow touches it, with no state.
    """
    current = [record for record in records if not record.deprecated]
    known = {record.id for record in current}
    newest: dict[str, Verdict] = {}
    for verdict in verdicts:
        if verdict.work not in newest or verdict.at > newest[verdict.work].at:
            newest[verdict.work] = verdict
    edges = tuple(
        Edge(upper, record.id)
        for record in current
        for upper in dict.fromkeys(record.depends_on)
        if upper in known and upper != record.id
    )
    touched = {end for edge in edges for end in (edge.upper, edge.lower)}
    nodes: list[Node] = []
    for record in current:
        if record.package:
            if record.id in touched:
                nodes.append(Node(record.id, record.title))
            continue
        state, note = _state(criteria.get(record.id, ()), newest.get(record.id))
        nodes.append(Node(record.id, record.title, None, state, note))
    return Diagram(WORK_CHECKS.name, title, (), tuple(nodes), edges)
