"""The PlantUML presentation: a source that the renderer of the skill turns into an image."""

from __future__ import annotations

from collections.abc import Sequence

from diagram_model import KINDS, Choice, Diagram, Node, Tone, View

_COLORS: dict[Tone, str] = {"settled": "#C8E6C9", "open": "#FFE0B2", "future": "#BBDEFB", "current": "#E0E0E0"}
_CHOSEN = _COLORS["settled"]


def _text(text: str) -> str:
    """A text inside a quoted PlantUML label or after a colon."""
    return text.replace("\\", "<U+005C>").replace('"', "<U+0022>")


def _color(node: Node, diagram: Diagram) -> str:
    return "" if node.state is None else f" {_COLORS[KINDS[diagram.kind].states[node.state].tone]}"


def _box(node: Node, alias: str, diagram: Diagram) -> str:
    parts = [_text(node.label)]
    if node.note is not None:
        parts.append(f"({_text(node.note)})")
    if node.state is not None:
        parts.append(f"[{node.state}]")
    return f'rectangle "{"\\n".join(parts)}" as {alias}{_color(node, diagram)}'


def _participant(node: Node, alias: str, diagram: Diagram) -> str:
    label = _text(node.label) if node.state is None else f"{_text(node.label)} [{node.state}]"
    if node.note is not None:
        label += f"\\n({_text(node.note)})"
    return f'participant "{label}" as {alias}{_color(node, diagram)}'


def _messages(diagram: Diagram, alias: dict[str, str], indent: str = "") -> list[str]:
    return [
        f"{indent}{alias[edge.upper]} {'-->' if edge.answer else '->'} {alias[edge.lower]}"
        + (f" : {_text(edge.label)}" if edge.label else "")
        for edge in diagram.edges
    ]


def _graph_body(diagram: Diagram, prefix: str = "", indent: str = "") -> tuple[list[str], list[str]]:
    """The boxes of a graph and its arrows."""
    alias = {node.id: f"{prefix}n{index}" for index, node in enumerate(diagram.nodes, 1)}
    lines: list[str] = []
    if diagram.layers:
        for index, layer in enumerate(diagram.layers, 1):
            members = [node for node in diagram.nodes if node.layer == layer]
            if not members:
                continue
            lines.append(f'{indent}frame "{_text(layer)}" as {prefix}layer{index} {{')
            lines += [f"{indent}  {_box(node, alias[node.id], diagram)}" for node in members]
            lines.append(f"{indent}}}")
    else:
        lines += [f"{indent}{_box(node, alias[node.id], diagram)}" for node in diagram.nodes]
    return lines, [f"{indent}{alias[edge.upper]} --> {alias[edge.lower]}" for edge in diagram.edges]


def _legend(lines: Sequence[str]) -> list[str]:
    return ["", "legend bottom", *(f"  {line}" for line in lines), "endlegend"] if lines else []


def _states(diagrams: Sequence[Diagram]) -> list[str]:
    if not diagrams:
        return []
    kind = KINDS[diagrams[0].kind]
    used = {node.state for diagram in diagrams for node in diagram.nodes}
    return [kind.arrow, *(f"[{name}]: {state.meaning}." for name, state in kind.states.items() if name in used)]


def _diagram_lines(diagram: Diagram) -> list[str]:
    if KINDS[diagram.kind].form == "sequence":
        alias = {node.id: f"n{index}" for index, node in enumerate(diagram.nodes, 1)}
        return [
            f"title {diagram.title}",
            "skinparam maxMessageSize 150",
            "",
            *(_participant(node, alias[node.id], diagram) for node in diagram.nodes),
            "",
            *_messages(diagram, alias),
            *_legend(_states([diagram])),
        ]
    boxes, arrows = _graph_body(diagram)
    return [
        "top to bottom direction",
        "skinparam shadowing false",
        f"title {diagram.title}",
        "",
        *boxes,
        "",
        *arrows,
        *_legend(_states([diagram])),
    ]


def _scores(choice: Choice) -> list[str]:
    """The options and their scores as a table of the legend."""
    picked = any(option.chosen for option in choice.options)
    if not choice.criteria and not picked:
        return []
    headers = ["Option", *choice.criteria, *(["Choice"] if picked else [])]
    rows = [
        [
            _text(option.name),
            *("-" if score is None else str(score) for score in option.scores),
            *(["chosen" if option.chosen else " "] if picked else []),
        ]
        for option in choice.options
    ]
    return ["|= " + " |= ".join(headers) + " |", *("| " + " | ".join(row) + " |" for row in rows)]


def _choice_lines(choice: Choice) -> list[str]:
    drawn = [option.diagram for option in choice.options if option.diagram is not None]
    sequence = bool(drawn) and KINDS[drawn[0].kind].form == "sequence"
    lines = [f"title {choice.title} [{choice.state}]"]
    if sequence:
        nodes: dict[str, tuple[Node, Diagram]] = {}
        for diagram in drawn:
            for node in diagram.nodes:
                nodes.setdefault(node.id, (node, diagram))
        alias = {node_id: f"n{index}" for index, node_id in enumerate(nodes, 1)}
        lines += ["skinparam maxMessageSize 150", ""]
        lines += [_participant(node, alias[node_id], diagram) for node_id, (node, diagram) in nodes.items()]
        lines.append("")
        opened = False
        for option in choice.options:
            if option.diagram is None:
                continue
            name = f"{_text(option.name)} [{'chosen' if option.chosen else choice.state}]"
            lines.append(f"{'else' if opened else 'alt'} {name}")
            lines += _messages(option.diagram, alias, "  ")
            opened = True
        lines.append("end")
    else:
        lines = ["top to bottom direction", "skinparam shadowing false", *lines, ""]
        for index, option in enumerate(choice.options, 1):
            name = f"{_text(option.name)} (chosen)" if option.chosen else _text(option.name)
            color = f" {_CHOSEN}" if option.chosen else ""
            if option.diagram is None:
                lines.append(f'rectangle "{name}" as o{index}{color}')
                continue
            lines.append(f'frame "{name}" as o{index}{color} {{')
            boxes, arrows = _graph_body(option.diagram, f"o{index}_", "  ")
            lines += [*boxes, *arrows]
            lines.append("}")
    return [*lines, *_legend([*_scores(choice), *_states(drawn)])]


def render_plantuml(view: View, comments: Sequence[str] = ()) -> str:
    """Writes a checked view as a PlantUML source. The comments become its first lines."""
    body = _choice_lines(view) if isinstance(view, Choice) else _diagram_lines(view)
    return "\n".join(["@startuml", *(f"' {comment}" for comment in comments), *body, "@enduml"]) + "\n"
