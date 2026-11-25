"""The work source: the dependency diagram of the work of a change, from its work files as values."""

from __future__ import annotations

from collections.abc import Sequence
from dataclasses import dataclass

from diagram_model import WORK_DEPENDENCIES, Diagram, Edge, Node


@dataclass(frozen=True)
class WorkRecord:
    """What the diagram needs of one work file."""

    id: str
    title: str
    package: bool
    readiness: str | None
    deprecated: bool
    depends_on: tuple[str, ...]


def work_diagram(title: str, records: Sequence[WorkRecord]) -> Diagram:
    """Draws every current work item, and a work package only where an arrow touches it.

    A dependency on a file that is deprecated or not in the bundle gives no arrow: the validator of
    the bundle reports it.
    """
    current = [record for record in records if not record.deprecated]
    known = {record.id for record in current}
    edges = tuple(
        Edge(upper, record.id)
        for record in current
        for upper in dict.fromkeys(record.depends_on)
        if upper in known and upper != record.id
    )
    touched = {end for edge in edges for end in (edge.upper, edge.lower)}
    nodes = tuple(
        Node(
            record.id,
            record.title,
            state=record.readiness if record.readiness in WORK_DEPENDENCIES.states else None,
        )
        for record in current
        if not record.package or record.id in touched
    )
    return Diagram(WORK_DEPENDENCIES.name, title, (), nodes, edges)
