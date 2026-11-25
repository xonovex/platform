"""The rows of a diagram: which node stands in which row, and in which order along it.

A presentation that places its own boxes reads the rows from here. An arrow always joins two
neighbouring rows: an arrow that passes a row gets a waypoint in it.
"""

from __future__ import annotations

from dataclasses import dataclass

from diagram_model import Diagram, Node

_SWEEPS = 4


@dataclass(frozen=True)
class Slot:
    """One place in a row: a node, or the waypoint of an arrow that passes the row."""

    id: str
    node: Node | None


@dataclass(frozen=True)
class Link:
    """The part of an arrow between a slot and a slot of the next row."""

    upper: str
    lower: str


@dataclass(frozen=True)
class Rows:
    rows: tuple[tuple[Slot, ...], ...]
    layers: tuple[str | None, ...]
    links: tuple[tuple[Link, ...], ...]


def _depths(diagram: Diagram, members: list[Node]) -> dict[str, int]:
    """The longest chain of arrows above each member, counted inside the group only."""
    inside = {node.id for node in members}
    above: dict[str, list[str]] = {node.id: [] for node in members}
    for edge in diagram.edges:
        if edge.upper in inside and edge.lower in inside:
            above[edge.lower].append(edge.upper)
    depth: dict[str, int] = {}

    def depth_of(node_id: str) -> int:
        if node_id not in depth:
            depth[node_id] = 1 + max((depth_of(upper) for upper in above[node_id]), default=-1)
        return depth[node_id]

    for node in members:
        depth_of(node.id)
    return depth


def _ranks(diagram: Diagram) -> tuple[dict[str, int], list[str | None]]:
    rank: dict[str, int] = {}
    row_layers: list[str | None] = []
    groups: list[tuple[str | None, list[Node]]] = (
        [(layer, [node for node in diagram.nodes if node.layer == layer]) for layer in diagram.layers]
        if diagram.layers
        else [(None, list(diagram.nodes))]
    )
    for layer, members in groups:
        if not members:
            continue
        depth = _depths(diagram, members)
        first = len(row_layers)
        for node in members:
            rank[node.id] = first + depth[node.id]
        row_layers.extend([layer] * (1 + max(depth.values())))
    return rank, row_layers


def _sorted_by_neighbours(row: list[Slot], neighbours: dict[str, list[str]], place: dict[str, int]) -> list[Slot]:
    """Moves each slot toward the middle of its neighbours in the fixed row beside it."""

    def key(indexed: tuple[int, Slot]) -> tuple[float, int]:
        index, slot = indexed
        beside = [place[other] for other in neighbours.get(slot.id, ())]
        return (sum(beside) / len(beside) if beside else float(index), index)

    return [slot for _, slot in sorted(enumerate(row), key=key)]


def diagram_rows(diagram: Diagram) -> Rows:
    """Places every node of a checked diagram in a row, and orders each row to keep arrows short."""
    rank, row_layers = _ranks(diagram)
    rows: list[list[Slot]] = [[] for _ in row_layers]
    for node in diagram.nodes:
        rows[rank[node.id]].append(Slot(node.id, node))
    links: list[list[Link]] = [[] for _ in range(max(len(rows) - 1, 0))]
    for edge in diagram.edges:
        upper = edge.upper
        for row in range(rank[edge.upper] + 1, rank[edge.lower]):
            waypoint = Slot(f"{edge.upper}>{edge.lower}@{row}", None)
            rows[row].append(waypoint)
            links[row - 1].append(Link(upper, waypoint.id))
            upper = waypoint.id
        links[rank[edge.lower] - 1].append(Link(upper, edge.lower))
    below: dict[str, list[str]] = {}
    above: dict[str, list[str]] = {}
    for band in links:
        for link in band:
            below.setdefault(link.upper, []).append(link.lower)
            above.setdefault(link.lower, []).append(link.upper)
    for _ in range(_SWEEPS):
        for index in range(1, len(rows)):
            place = {slot.id: at for at, slot in enumerate(rows[index - 1])}
            rows[index] = _sorted_by_neighbours(rows[index], above, place)
        for index in range(len(rows) - 2, -1, -1):
            place = {slot.id: at for at, slot in enumerate(rows[index + 1])}
            rows[index] = _sorted_by_neighbours(rows[index], below, place)
    return Rows(tuple(tuple(row) for row in rows), tuple(row_layers), tuple(tuple(band) for band in links))
