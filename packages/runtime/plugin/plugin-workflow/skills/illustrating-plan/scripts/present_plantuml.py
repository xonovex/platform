"""The PlantUML presentation: a source that the renderer of the skill turns into an image."""

from __future__ import annotations

from collections.abc import Sequence

from diagram_model import KINDS, Diagram, Node, Tone

_COLORS: dict[Tone, str] = {"settled": "#C8E6C9", "open": "#FFE0B2", "future": "#BBDEFB", "current": "#E0E0E0"}


def _text(text: str) -> str:
    """A text inside a quoted PlantUML label."""
    return text.replace("\\", "<U+005C>").replace('"', "<U+0022>")


def _box(node: Node, alias: str, diagram: Diagram) -> str:
    parts = [_text(node.label)]
    if node.note is not None:
        parts.append(f"({_text(node.note)})")
    color = ""
    if node.state is not None:
        parts.append(f"[{node.state}]")
        color = f" {_COLORS[KINDS[diagram.kind].states[node.state].tone]}"
    return f'rectangle "{"\\n".join(parts)}" as {alias}{color}'


def render_plantuml(diagram: Diagram, comments: Sequence[str] = ()) -> str:
    """Writes a checked diagram as a PlantUML source. The comments become its first lines."""
    kind = KINDS[diagram.kind]
    alias = {node.id: f"n{index}" for index, node in enumerate(diagram.nodes, 1)}
    lines = ["@startuml", *(f"' {comment}" for comment in comments)]
    lines += ["top to bottom direction", "skinparam shadowing false", f"title {diagram.title}", ""]
    if diagram.layers:
        for index, layer in enumerate(diagram.layers, 1):
            members = [node for node in diagram.nodes if node.layer == layer]
            if not members:
                continue
            lines.append(f'frame "{_text(layer)}" as layer{index} {{')
            lines += [f"  {_box(node, alias[node.id], diagram)}" for node in members]
            lines.append("}")
    else:
        lines += [_box(node, alias[node.id], diagram) for node in diagram.nodes]
    lines.append("")
    lines += [f"{alias[edge.upper]} --> {alias[edge.lower]}" for edge in diagram.edges]
    used = {node.state for node in diagram.nodes}
    lines += ["", "legend bottom", f"  {kind.arrow}"]
    lines += [f"  [{name}]: {state.meaning}." for name, state in kind.states.items() if name in used]
    lines += ["endlegend", "@enduml"]
    return "\n".join(lines) + "\n"
