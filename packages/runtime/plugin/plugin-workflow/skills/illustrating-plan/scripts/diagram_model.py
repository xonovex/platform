"""The diagram model: the one data form that every source writes and every presentation reads.

A diagram is a set of nodes and arrows that is drawn from top to bottom. A kind gives the arrows and
the states their meaning. Sources and presentations never name each other: they meet only here.
"""

from __future__ import annotations

import re
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Literal

type Tone = Literal["settled", "open", "future", "current"]
type JsonValue = None | bool | int | float | str | list[JsonValue] | dict[str, JsonValue]


@dataclass(frozen=True)
class State:
    """One state of a node: the tone a presentation may color it with, and what it means."""

    tone: Tone
    meaning: str


@dataclass(frozen=True)
class Kind:
    """What a diagram says: the meaning of an arrow and the states a node can have."""

    name: str
    arrow: str
    states: Mapping[str, State]


WORK_DEPENDENCIES = Kind(
    "work-dependencies",
    "An arrow from A down to B: A is complete before B starts.",
    {
        "ready": State("settled", "no open decision blocks it"),
        "waiting": State("open", "it waits on an open decision"),
    },
)

PACKAGE_DEPENDENCIES = Kind(
    "package-dependencies",
    "An arrow from A down to B: A uses B.",
    {
        "new": State("future", "the change adds it"),
        "changed": State("open", "the change changes it"),
        "unchanged": State("settled", "the change leaves it as it is"),
        "removed": State("current", "the change removes it"),
    },
)

KINDS: Mapping[str, Kind] = {kind.name: kind for kind in (WORK_DEPENDENCIES, PACKAGE_DEPENDENCIES)}


@dataclass(frozen=True)
class Node:
    id: str
    label: str
    layer: str | None = None
    state: str | None = None
    note: str | None = None


@dataclass(frozen=True)
class Edge:
    """An arrow from the upper node to the lower node."""

    upper: str
    lower: str


@dataclass(frozen=True)
class Diagram:
    kind: str
    title: str
    layers: tuple[str, ...]
    nodes: tuple[Node, ...]
    edges: tuple[Edge, ...]


@dataclass(frozen=True)
class ModelErrors:
    messages: tuple[str, ...]


_ID = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._/-]*$")
_NODE_KEYS = frozenset({"id", "label", "layer", "state", "note"})
_EDGE_KEYS = frozenset({"from", "to"})
_MODEL_KEYS = frozenset({"kind", "title", "layers", "nodes", "edges"})


def _one_line(value: object) -> str | None:
    """A text with content and without a line break, or None."""
    if not isinstance(value, str) or not value.strip() or "\n" in value or "\r" in value:
        return None
    return value.strip()


def _cycle(diagram: Diagram) -> tuple[str, ...]:
    """The ids of the nodes that no top-to-bottom order can place, in the order of the model."""
    waiting = {node.id: 0 for node in diagram.nodes}
    for edge in diagram.edges:
        waiting[edge.lower] += 1
    free = [node_id for node_id, count in waiting.items() if count == 0]
    while free:
        placed = free.pop()
        del waiting[placed]
        for edge in diagram.edges:
            if edge.upper == placed:
                waiting[edge.lower] -= 1
                if waiting[edge.lower] == 0:
                    free.append(edge.lower)
    return tuple(waiting)


def check_diagram(diagram: Diagram) -> tuple[str, ...]:
    """The rules that hold for a diagram from any source. An empty result means it can be drawn."""
    messages: list[str] = []
    kind = KINDS.get(diagram.kind)
    if kind is None:
        return (f"kind must be one of: {', '.join(KINDS)}. Received: {diagram.kind!r}",)
    if not diagram.nodes:
        messages.append("nodes must hold at least one node")
    if len(set(diagram.layers)) != len(diagram.layers):
        messages.append("layers must not name a layer twice")
    seen: set[str] = set()
    for node in diagram.nodes:
        if node.id in seen:
            messages.append(f"node {node.id!r} appears twice")
        seen.add(node.id)
        if node.state is not None and node.state not in kind.states:
            messages.append(
                f"node {node.id!r}: state must be one of: {', '.join(kind.states)}. Received: {node.state!r}"
            )
        if diagram.layers and node.layer is None:
            messages.append(f"node {node.id!r}: layer is required when the model names layers")
        elif node.layer is not None and node.layer not in diagram.layers:
            messages.append(f"node {node.id!r}: layer {node.layer!r} is not in layers")
    layer_of = {node.id: node.layer for node in diagram.nodes}
    position = {layer: index for index, layer in enumerate(diagram.layers)}
    arrows: set[tuple[str, str]] = set()
    sound = True
    for edge in diagram.edges:
        ends = (edge.upper, edge.lower)
        unknown = [end for end in ends if end not in seen]
        if unknown:
            messages.extend(f"edge {edge.upper!r} to {edge.lower!r}: no node {end!r}" for end in unknown)
            sound = False
            continue
        if edge.upper == edge.lower:
            messages.append(f"edge {edge.upper!r} to {edge.lower!r}: a node cannot point to itself")
            sound = False
            continue
        if ends in arrows:
            messages.append(f"edge {edge.upper!r} to {edge.lower!r} appears twice")
        arrows.add(ends)
        upper_layer, lower_layer = layer_of[edge.upper], layer_of[edge.lower]
        if upper_layer in position and lower_layer in position and position[upper_layer] > position[lower_layer]:
            messages.append(
                f"edge {edge.upper!r} to {edge.lower!r}: layer {upper_layer!r} is below layer {lower_layer!r},"
                " and an arrow never points up"
            )
            sound = False
    if sound and len(seen) == len(diagram.nodes):
        circle = _cycle(diagram)
        if circle:
            messages.append(f"the arrows form a circle through: {', '.join(circle)}")
    return tuple(messages)


def parse_model(value: JsonValue) -> Diagram | ModelErrors:
    """Reads a model as it is written in a file, and reports every fault in one pass."""
    if not isinstance(value, dict):
        return ModelErrors(("the model must be an object with kind, title, nodes and edges",))
    messages = [f"unknown key {key!r}" for key in value if key not in _MODEL_KEYS]
    kind = value.get("kind")
    if not isinstance(kind, str):
        messages.append(f"kind must be one of: {', '.join(KINDS)}")
    title = _one_line(value.get("title"))
    if title is None:
        messages.append("title must be one line of text")
    raw_layers = value.get("layers", [])
    layers: list[str] = []
    if not isinstance(raw_layers, list):
        messages.append("layers must be a list of names, from the top layer to the bottom layer")
    else:
        for index, raw in enumerate(raw_layers):
            name = _one_line(raw)
            if name is None:
                messages.append(f"layers[{index}] must be one line of text")
            else:
                layers.append(name)
    nodes: list[Node] = []
    raw_nodes = value.get("nodes")
    if not isinstance(raw_nodes, list):
        messages.append("nodes must be a list")
    else:
        for index, raw in enumerate(raw_nodes):
            where = f"nodes[{index}]"
            if not isinstance(raw, dict):
                messages.append(f"{where} must be an object with an id")
                continue
            messages.extend(f"{where}: unknown key {key!r}" for key in raw if key not in _NODE_KEYS)
            node_id = raw.get("id")
            if not isinstance(node_id, str) or not _ID.match(node_id):
                messages.append(f"{where}: id must start with a letter or a digit and hold only letters, digits, . _ / -")
                continue
            texts: dict[str, str | None] = {}
            for key in ("label", "layer", "state", "note"):
                texts[key] = None
                if key in raw:
                    texts[key] = _one_line(raw[key])
                    if texts[key] is None:
                        messages.append(f"{where}: {key} must be one line of text")
            nodes.append(Node(node_id, texts["label"] or node_id, texts["layer"], texts["state"], texts["note"]))
    edges: list[Edge] = []
    raw_edges = value.get("edges", [])
    if not isinstance(raw_edges, list):
        messages.append("edges must be a list")
    else:
        for index, raw in enumerate(raw_edges):
            where = f"edges[{index}]"
            if not isinstance(raw, dict):
                messages.append(f"{where} must be an object with from and to")
                continue
            messages.extend(f"{where}: unknown key {key!r}" for key in raw if key not in _EDGE_KEYS)
            upper, lower = raw.get("from"), raw.get("to")
            if not isinstance(upper, str) or not isinstance(lower, str):
                messages.append(f"{where}: from and to must each be the id of a node")
                continue
            edges.append(Edge(upper, lower))
    if messages or not isinstance(kind, str) or title is None:
        return ModelErrors(tuple(messages))
    diagram = Diagram(kind, title, tuple(layers), tuple(nodes), tuple(edges))
    faults = check_diagram(diagram)
    return ModelErrors(faults) if faults else diagram


def model_value(diagram: Diagram) -> dict[str, JsonValue]:
    """The model as it is written in a file, with only the keys that hold a value."""
    nodes: list[JsonValue] = []
    for node in diagram.nodes:
        entry: dict[str, JsonValue] = {"id": node.id, "label": node.label}
        for key, text in (("layer", node.layer), ("state", node.state), ("note", node.note)):
            if text is not None:
                entry[key] = text
        nodes.append(entry)
    value: dict[str, JsonValue] = {"kind": diagram.kind, "title": diagram.title}
    if diagram.layers:
        value["layers"] = list(diagram.layers)
    value["nodes"] = nodes
    value["edges"] = [{"from": edge.upper, "to": edge.lower} for edge in diagram.edges]
    return value
