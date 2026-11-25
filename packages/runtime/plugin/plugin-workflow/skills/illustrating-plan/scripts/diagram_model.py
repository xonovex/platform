"""The view model: the one data form that every source writes and every presentation reads.

A view is a diagram or a choice. A diagram is a set of nodes and arrows, and its kind gives the
arrows and the states their meaning and the form of the picture. A choice is the options of one
decision, each with its scores and its own diagram. Sources and presentations never name each
other: they meet only here.
"""

from __future__ import annotations

import re
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Literal

type Tone = Literal["settled", "open", "future", "current"]
type Form = Literal["graph", "sequence"]
type JsonValue = None | bool | int | float | str | list[JsonValue] | dict[str, JsonValue]

CHOICE = "choice"
DECISION_STATES = ("settled", "open", "paused", "partly-settled")


@dataclass(frozen=True)
class State:
    """One state of a node: the tone a presentation may color it with, and what it means."""

    tone: Tone
    meaning: str


@dataclass(frozen=True)
class Kind:
    """What a diagram says: its form, the meaning of an arrow and the states a node can have.

    A graph is drawn from top to bottom and its arrows form no circle. A sequence shows its arrows
    in their order, from the first to the last, between nodes that stand side by side.
    """

    name: str
    form: Form
    arrow: str
    states: Mapping[str, State]


CALLS = Kind(
    "calls",
    "sequence",
    "An arrow from A to B: A calls B. A dashed arrow is an answer.",
    {
        "settled": State("settled", "a decision settled it"),
        "open": State("open", "an open decision can change it"),
        "future": State("future", "a later target"),
        "current": State("current", "it exists today and will be retired"),
    },
)

WORK_DEPENDENCIES = Kind(
    "work-dependencies",
    "graph",
    "An arrow from A down to B: A is complete before B starts.",
    {
        "ready": State("settled", "no open decision blocks it"),
        "waiting": State("open", "it waits on an open decision"),
    },
)

WORK_CHECKS = Kind(
    "work-checks",
    "graph",
    "An arrow from A down to B: A is complete before B starts.",
    {
        "passed": State("settled", "every criterion passed in its newest verdict"),
        "failed": State("open", "a criterion failed in its newest verdict"),
        "blocked": State("future", "a criterion could not be checked"),
        "unchecked": State("current", "it has no verdict, or its verdict leaves a criterion out"),
    },
)

PACKAGE_DEPENDENCIES = Kind(
    "package-dependencies",
    "graph",
    "An arrow from A down to B: A uses B.",
    {
        "new": State("future", "the change adds it"),
        "changed": State("open", "the change changes it"),
        "unchanged": State("settled", "the change leaves it as it is"),
        "removed": State("current", "the change removes it"),
    },
)

KINDS: Mapping[str, Kind] = {
    kind.name: kind for kind in (CALLS, WORK_DEPENDENCIES, WORK_CHECKS, PACKAGE_DEPENDENCIES)
}


@dataclass(frozen=True)
class Node:
    id: str
    label: str
    layer: str | None = None
    state: str | None = None
    note: str | None = None


@dataclass(frozen=True)
class Edge:
    """An arrow. In a graph it goes from the upper node to the lower node."""

    upper: str
    lower: str
    label: str | None = None
    answer: bool = False


@dataclass(frozen=True)
class Diagram:
    kind: str
    title: str
    layers: tuple[str, ...]
    nodes: tuple[Node, ...]
    edges: tuple[Edge, ...]


@dataclass(frozen=True)
class Option:
    """One option of a decision. scores holds one entry for each criterion of the choice."""

    name: str
    chosen: bool = False
    gains: str | None = None
    costs: str | None = None
    scores: tuple[int | None, ...] = ()
    diagram: Diagram | None = None


@dataclass(frozen=True)
class Choice:
    """The options of one decision, side by side."""

    title: str
    state: str
    criteria: tuple[str, ...]
    options: tuple[Option, ...]


type View = Diagram | Choice


@dataclass(frozen=True)
class ModelErrors:
    messages: tuple[str, ...]


_ID = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._/-]*$")
_NODE_KEYS = frozenset({"id", "label", "layer", "state", "note"})
_EDGE_KEYS = frozenset({"from", "to", "label", "answer"})
_DIAGRAM_KEYS = frozenset({"kind", "title", "layers", "nodes", "edges"})
_CHOICE_KEYS = frozenset({"kind", "title", "state", "criteria", "options"})
_OPTION_KEYS = frozenset({"name", "chosen", "gains", "costs", "scores", "diagram"})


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
        return (f"kind must be one of: {', '.join((*KINDS, CHOICE))}. Received: {diagram.kind!r}",)
    graph = kind.form == "graph"
    if not diagram.nodes:
        messages.append("nodes must hold at least one node")
    if len(set(diagram.layers)) != len(diagram.layers):
        messages.append("layers must not name a layer twice")
    if diagram.layers and not graph:
        messages.append(f"layers do not apply to the kind {kind.name}, which is drawn as a sequence")
    seen: set[str] = set()
    for node in diagram.nodes:
        if node.id in seen:
            messages.append(f"node {node.id!r} appears twice")
        seen.add(node.id)
        if node.state is not None and node.state not in kind.states:
            messages.append(
                f"node {node.id!r}: state must be one of: {', '.join(kind.states)}. Received: {node.state!r}"
            )
        if not graph:
            continue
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
        unknown = [end for end in dict.fromkeys(ends) if end not in seen]
        if unknown:
            messages.extend(f"edge {edge.upper!r} to {edge.lower!r}: no node {end!r}" for end in unknown)
            sound = False
            continue
        if not graph:
            continue
        if edge.label is not None or edge.answer:
            messages.append(
                f"edge {edge.upper!r} to {edge.lower!r}: label and answer apply only to a kind that is drawn as a sequence"
            )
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
    if graph and sound and len(seen) == len(diagram.nodes):
        circle = _cycle(diagram)
        if circle:
            messages.append(f"the arrows form a circle through: {', '.join(circle)}")
    return tuple(messages)


def check_choice(choice: Choice) -> tuple[str, ...]:
    """The rules that hold for a choice from any source. An empty result means it can be drawn."""
    messages: list[str] = []
    if choice.state not in DECISION_STATES:
        messages.append(f"state must be one of: {', '.join(DECISION_STATES)}. Received: {choice.state!r}")
    if not choice.options:
        messages.append("options must hold at least one option")
    if len(set(choice.criteria)) != len(choice.criteria):
        messages.append("criteria must not name a criterion twice")
    names: set[str] = set()
    kinds: set[str] = set()
    for option in choice.options:
        if option.name in names:
            messages.append(f"option {option.name!r} appears twice")
        names.add(option.name)
        if len(option.scores) != len(choice.criteria):
            messages.append(
                f"option {option.name!r}: scores must hold one entry for each of the {len(choice.criteria)} criteria"
            )
        if any(score is not None and not 0 <= score <= 100 for score in option.scores):
            messages.append(f"option {option.name!r}: a score is a whole number from 0 to 100")
        if option.diagram is not None:
            kinds.add(option.diagram.kind)
            messages.extend(f"option {option.name!r}: {fault}" for fault in check_diagram(option.diagram))
    if sum(1 for option in choice.options if option.chosen) > 1:
        messages.append("at most one option is chosen")
    if len(kinds) > 1:
        messages.append(f"the diagrams of the options must have one kind. Received: {', '.join(sorted(kinds))}")
    return tuple(messages)


def check_view(view: View) -> tuple[str, ...]:
    return check_choice(view) if isinstance(view, Choice) else check_diagram(view)


def _read_diagram(value: dict[str, JsonValue], where: str, default_title: str | None) -> tuple[Diagram | None, list[str]]:
    """Reads the form of a diagram. The rules of check_diagram are not applied here."""
    messages = [f"{where}unknown key {key!r}" for key in value if key not in _DIAGRAM_KEYS]
    kind = value.get("kind")
    if not isinstance(kind, str):
        messages.append(f"{where}kind must be one of: {', '.join((*KINDS, CHOICE))}")
    title = _one_line(value["title"]) if "title" in value else default_title
    if title is None:
        messages.append(f"{where}title must be one line of text")
    raw_layers = value.get("layers", [])
    layers: list[str] = []
    if not isinstance(raw_layers, list):
        messages.append(f"{where}layers must be a list of names, from the top layer to the bottom layer")
    else:
        for index, raw in enumerate(raw_layers):
            name = _one_line(raw)
            if name is None:
                messages.append(f"{where}layers[{index}] must be one line of text")
            else:
                layers.append(name)
    nodes: list[Node] = []
    raw_nodes = value.get("nodes")
    if not isinstance(raw_nodes, list):
        messages.append(f"{where}nodes must be a list")
    else:
        for index, raw in enumerate(raw_nodes):
            at = f"{where}nodes[{index}]"
            if not isinstance(raw, dict):
                messages.append(f"{at} must be an object with an id")
                continue
            messages.extend(f"{at}: unknown key {key!r}" for key in raw if key not in _NODE_KEYS)
            node_id = raw.get("id")
            if not isinstance(node_id, str) or not _ID.match(node_id):
                messages.append(f"{at}: id must start with a letter or a digit and hold only letters, digits, . _ / -")
                continue
            texts: dict[str, str | None] = {}
            for key in ("label", "layer", "state", "note"):
                texts[key] = None
                if key in raw:
                    texts[key] = _one_line(raw[key])
                    if texts[key] is None:
                        messages.append(f"{at}: {key} must be one line of text")
            nodes.append(Node(node_id, texts["label"] or node_id, texts["layer"], texts["state"], texts["note"]))
    edges: list[Edge] = []
    raw_edges = value.get("edges", [])
    if not isinstance(raw_edges, list):
        messages.append(f"{where}edges must be a list")
    else:
        for index, raw in enumerate(raw_edges):
            at = f"{where}edges[{index}]"
            if not isinstance(raw, dict):
                messages.append(f"{at} must be an object with from and to")
                continue
            messages.extend(f"{at}: unknown key {key!r}" for key in raw if key not in _EDGE_KEYS)
            upper, lower = raw.get("from"), raw.get("to")
            if not isinstance(upper, str) or not isinstance(lower, str):
                messages.append(f"{at}: from and to must each be the id of a node")
                continue
            label = None
            if "label" in raw:
                label = _one_line(raw["label"])
                if label is None:
                    messages.append(f"{at}: label must be one line of text")
            answer = raw.get("answer", False)
            if not isinstance(answer, bool):
                messages.append(f"{at}: answer must be true or false")
                answer = False
            edges.append(Edge(upper, lower, label, answer))
    if messages or not isinstance(kind, str) or title is None:
        return None, messages
    return Diagram(kind, title, tuple(layers), tuple(nodes), tuple(edges)), messages


def read_diagram(value: JsonValue, where: str = "", default_title: str | None = None) -> Diagram | ModelErrors:
    """Reads a diagram as it is written in a file, without the rules of its kind."""
    if not isinstance(value, dict):
        return ModelErrors((f"{where}a diagram must be an object with kind, title, nodes and edges",))
    diagram, messages = _read_diagram(value, where, default_title)
    return diagram if diagram is not None else ModelErrors(tuple(messages))


def _read_choice(value: dict[str, JsonValue]) -> Choice | ModelErrors:
    messages = [f"unknown key {key!r}" for key in value if key not in _CHOICE_KEYS]
    title = _one_line(value.get("title"))
    if title is None:
        messages.append("title must be one line of text")
    state = value.get("state")
    if not isinstance(state, str):
        messages.append(f"state must be one of: {', '.join(DECISION_STATES)}")
    criteria: list[str] = []
    raw_criteria = value.get("criteria", [])
    if not isinstance(raw_criteria, list):
        messages.append("criteria must be a list of names")
    else:
        for index, raw in enumerate(raw_criteria):
            name = _one_line(raw)
            if name is None:
                messages.append(f"criteria[{index}] must be one line of text")
            else:
                criteria.append(name)
    options: list[Option] = []
    raw_options = value.get("options")
    if not isinstance(raw_options, list):
        messages.append("options must be a list")
    else:
        for index, raw in enumerate(raw_options):
            at = f"options[{index}]"
            if not isinstance(raw, dict):
                messages.append(f"{at} must be an object with a name")
                continue
            messages.extend(f"{at}: unknown key {key!r}" for key in raw if key not in _OPTION_KEYS)
            name = _one_line(raw.get("name"))
            if name is None:
                messages.append(f"{at}: name must be one line of text")
                continue
            chosen = raw.get("chosen", False)
            if not isinstance(chosen, bool):
                messages.append(f"{at}: chosen must be true or false")
                chosen = False
            texts: dict[str, str | None] = {}
            for key in ("gains", "costs"):
                texts[key] = None
                if key in raw:
                    texts[key] = _one_line(raw[key])
                    if texts[key] is None:
                        messages.append(f"{at}: {key} must be one line of text")
            raw_scores = raw.get("scores", [None] * len(criteria))
            scores: list[int | None] = []
            if not isinstance(raw_scores, list) or any(
                score is not None and (isinstance(score, bool) or not isinstance(score, int)) for score in raw_scores
            ):
                messages.append(f"{at}: scores must be a list of whole numbers, with null for no score")
            else:
                scores = [score if isinstance(score, int) else None for score in raw_scores]
            diagram = None
            if "diagram" in raw:
                read = read_diagram(raw["diagram"], f"{at}: diagram: ", name)
                if isinstance(read, ModelErrors):
                    messages.extend(read.messages)
                else:
                    diagram = read
            options.append(Option(name, chosen, texts["gains"], texts["costs"], tuple(scores), diagram))
    if messages or title is None or not isinstance(state, str):
        return ModelErrors(tuple(messages))
    return Choice(title, state, tuple(criteria), tuple(options))


def parse_model(value: JsonValue) -> View | ModelErrors:
    """Reads a view as it is written in a file, and reports every fault in one pass."""
    if not isinstance(value, dict):
        return ModelErrors(("the model must be an object with a kind",))
    view = _read_choice(value) if value.get("kind") == CHOICE else read_diagram(value)
    if isinstance(view, ModelErrors):
        return view
    faults = check_view(view)
    return ModelErrors(faults) if faults else view


def _diagram_value(diagram: Diagram, title: bool = True) -> dict[str, JsonValue]:
    nodes: list[JsonValue] = []
    for node in diagram.nodes:
        entry: dict[str, JsonValue] = {"id": node.id, "label": node.label}
        for key, text in (("layer", node.layer), ("state", node.state), ("note", node.note)):
            if text is not None:
                entry[key] = text
        nodes.append(entry)
    edges: list[JsonValue] = []
    for edge in diagram.edges:
        arrow: dict[str, JsonValue] = {"from": edge.upper, "to": edge.lower}
        if edge.label is not None:
            arrow["label"] = edge.label
        if edge.answer:
            arrow["answer"] = True
        edges.append(arrow)
    value: dict[str, JsonValue] = {"kind": diagram.kind}
    if title:
        value["title"] = diagram.title
    if diagram.layers:
        value["layers"] = list(diagram.layers)
    value["nodes"] = nodes
    value["edges"] = edges
    return value


def model_value(view: View) -> dict[str, JsonValue]:
    """The view as it is written in a file, with only the keys that hold a value."""
    if isinstance(view, Diagram):
        return _diagram_value(view)
    options: list[JsonValue] = []
    for option in view.options:
        entry: dict[str, JsonValue] = {"name": option.name}
        if option.chosen:
            entry["chosen"] = True
        for key, text in (("gains", option.gains), ("costs", option.costs)):
            if text is not None:
                entry[key] = text
        if view.criteria:
            entry["scores"] = list(option.scores)
        if option.diagram is not None:
            entry["diagram"] = _diagram_value(option.diagram, title=option.diagram.title != option.name)
        options.append(entry)
    value: dict[str, JsonValue] = {"kind": CHOICE, "title": view.title, "state": view.state}
    if view.criteria:
        value["criteria"] = list(view.criteria)
    value["options"] = options
    return value
