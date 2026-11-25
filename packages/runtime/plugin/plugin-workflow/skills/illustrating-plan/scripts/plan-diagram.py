#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.12"
# dependencies = []
# ///
"""Draw a view of a change: from a source, through one model, to a presentation.

Usage: uv run plan-diagram.py <source> <path> [options]

A source gives a view, and a presentation draws a view. The two never name each other, so every
source works with every presentation. Only the functions of the file system edge at the end read
files, write files and print.
"""

from __future__ import annotations

import sys

# The modules beside this file load from source, so a run leaves no cache directory in the skill.
sys.dont_write_bytecode = True

import importlib.machinery
import importlib.util
import json
import os
from collections.abc import Callable, Mapping, Sequence
from dataclasses import dataclass

from diagram_model import (
    Diagram,
    ModelErrors,
    View,
    check_view,
    model_value,
    parse_model,
    read_diagram,
)
from present_plantuml import render_plantuml
from present_text import DEFAULT_LABEL_WIDTH, render_text
from source_checks import Verdict, checks_diagram
from source_decision import decision_choice
from source_work import WorkRecord, work_diagram

USAGE = """Usage: uv run plan-diagram.py <source> <path> [options]

Sources:
  decision <decision.md>  the options of one decision, with their scores and the chosen one
  work     <bundle-dir>   the order of the work items of a change
  checks   <bundle-dir>   the work items of a change with the result of their criteria
  model    <model.json>   a view in a file: a settled flow, a package diagram or a choice

Options:
  --pictures <file.json>        with decision: the diagram of each option
  --chosen <option>             with decision: the chosen option, when the decision does not mark it
  --format text|plantuml|model  presentation, text by default
                                text      boxes and arrows in plain characters
                                plantuml  a PlantUML source to render as an image
                                model     the view as JSON
  --output <file>               write the result to a file, not to standard output
  --check                       with --output: write nothing, and report whether the file is current
  --label-width <n>             widest label line of the text presentation, 24 by default
  -h, --help                    print this help

Exit status: 0 drawn or current, 1 the bundle or the model has a fault or the file is stale,
2 usage error.
"""

MIN_LABEL_WIDTH = 8


@dataclass(frozen=True)
class Options:
    source: str
    path: str
    format: str
    output: str | None
    label_width: int
    check: bool = False
    pictures: str | None = None
    chosen: str | None = None


@dataclass(frozen=True)
class HelpRequest:
    pass


@dataclass(frozen=True)
class UsageError:
    message: str


@dataclass(frozen=True)
class Work:
    """The work of a bundle as values: the title of its plan and its work files."""

    title: str
    records: tuple[WorkRecord, ...]


@dataclass(frozen=True)
class Checks:
    """The work of a bundle with its checks: the criteria of each work item and every verdict."""

    work: Work
    criteria: Mapping[str, tuple[str, ...]]
    verdicts: tuple[Verdict, ...]


@dataclass(frozen=True)
class Decision:
    """A decision file as values: its title, its state and its text after the frontmatter."""

    title: str
    state: str
    body: str


@dataclass(frozen=True)
class Fault:
    messages: tuple[str, ...]


@dataclass(frozen=True)
class Ports:
    """Everything the command needs from outside itself."""

    read_text: Callable[[str], str]
    read_work: Callable[[str], Work]
    read_checks: Callable[[str], Checks]
    read_decision: Callable[[str], Decision]
    write_text: Callable[[str, str], None]


@dataclass(frozen=True)
class Result:
    status: int
    output: str
    errors: str


_NO_WORK = "the bundle {} holds no work file. The work outline is written with the plan."
_AT_FAULT = "Validate the bundle to see the files at fault."


def _json(path: str, ports: Ports) -> object | Fault:
    try:
        text = ports.read_text(path)
    except OSError as failure:
        return Fault((f"cannot read {path}: {failure.strerror or failure}",))
    try:
        return json.loads(text)
    except json.JSONDecodeError as failure:
        return Fault((f"{path} is not JSON: {failure.msg} at line {failure.lineno}",))


def _from_work(options: Options, ports: Ports) -> View | Fault:
    try:
        work = ports.read_work(options.path)
    except OSError as failure:
        return Fault((f"cannot read the bundle {options.path}: {failure.strerror or failure}",))
    if not work.records:
        return Fault((_NO_WORK.format(options.path),))
    return work_diagram(f"Work of {work.title}", work.records)


def _from_checks(options: Options, ports: Ports) -> View | Fault:
    try:
        checks = ports.read_checks(options.path)
    except OSError as failure:
        return Fault((f"cannot read the bundle {options.path}: {failure.strerror or failure}",))
    if not checks.work.records:
        return Fault((_NO_WORK.format(options.path),))
    return checks_diagram(f"Checks of {checks.work.title}", checks.work.records, dict(checks.criteria), checks.verdicts)


def _pictures(path: str, ports: Ports) -> dict[str, Diagram] | Fault:
    value = _json(path, ports)
    if isinstance(value, Fault):
        return value
    entries = value.get("options") if isinstance(value, dict) else None
    if not isinstance(entries, dict) or (isinstance(value, dict) and set(value) != {"options"}):
        return Fault((f"{path} must be an object with one key, options, that gives a diagram for each option",))
    pictures: dict[str, Diagram] = {}
    messages: list[str] = []
    for name, entry in entries.items():
        read = read_diagram(entry, f"option {name!r}: ", name)
        if isinstance(read, ModelErrors):
            messages.extend(read.messages)
        else:
            pictures[name] = read
    return Fault(tuple(messages)) if messages else pictures


def _from_decision(options: Options, ports: Ports) -> View | Fault:
    try:
        decision = ports.read_decision(options.path)
    except OSError as failure:
        return Fault((f"cannot read the decision {options.path}: {failure.strerror or failure}",))
    pictures = None
    if options.pictures is not None:
        read = _pictures(options.pictures, ports)
        if isinstance(read, Fault):
            return read
        pictures = read
    choice = decision_choice(decision.title, decision.state, decision.body, pictures, options.chosen)
    return Fault(choice.messages) if isinstance(choice, ModelErrors) else choice


def _from_model(options: Options, ports: Ports) -> View | Fault:
    value = _json(options.path, ports)
    if isinstance(value, Fault):
        return value
    parsed = parse_model(value)  # type: ignore[arg-type]
    return Fault(parsed.messages) if isinstance(parsed, ModelErrors) else parsed


SOURCES: Mapping[str, Callable[[Options, Ports], View | Fault]] = {
    "decision": _from_decision,
    "work": _from_work,
    "checks": _from_checks,
    "model": _from_model,
}


def _as_text(view: View, options: Options) -> str:
    return render_text(view, options.label_width)


def _as_plantuml(view: View, options: Options) -> str:
    # The name without its directories, so the same source gives the same text from every directory.
    origin = os.path.basename(os.path.normpath(options.path))
    comment = f"Generated by plan-diagram.py from the {options.source} source {origin}. Do not edit it by hand."
    return render_plantuml(view, [comment])


def _as_model(view: View, options: Options) -> str:
    return json.dumps(model_value(view), indent=2, ensure_ascii=False) + "\n"


PRESENTATIONS: Mapping[str, Callable[[View, Options], str]] = {
    "text": _as_text,
    "plantuml": _as_plantuml,
    "model": _as_model,
}


def parse_arguments(argv: Sequence[str]) -> Options | HelpRequest | UsageError:
    if "-h" in argv or "--help" in argv:
        return HelpRequest()
    values = {
        "--format": "text",
        "--output": None,
        "--label-width": str(DEFAULT_LABEL_WIDTH),
        "--pictures": None,
        "--chosen": None,
    }
    positional: list[str] = []
    check = False
    index = 0
    while index < len(argv):
        argument = argv[index]
        if argument == "--check":
            check = True
        elif argument in values:
            if index + 1 >= len(argv):
                return UsageError(f"{argument} needs a value")
            values[argument] = argv[index + 1]
            index += 1
        elif argument.startswith("-"):
            return UsageError(f"unknown option: {argument}")
        else:
            positional.append(argument)
        index += 1
    if not positional:
        return UsageError(f"missing source. Sources: {', '.join(SOURCES)}")
    if positional[0] not in SOURCES:
        return UsageError(f"the source must be one of: {', '.join(SOURCES)}. Received: {positional[0]}")
    if len(positional) < 2:
        return UsageError(f"missing path for the {positional[0]} source")
    if len(positional) > 2:
        return UsageError(f"unexpected argument: {positional[2]}")
    if values["--format"] not in PRESENTATIONS:
        return UsageError(f"--format must be one of: {', '.join(PRESENTATIONS)}. Received: {values['--format']}")
    width = values["--label-width"] or ""
    if not width.isascii() or not width.isdigit() or int(width) < MIN_LABEL_WIDTH:
        return UsageError(f"--label-width must be a whole number of {MIN_LABEL_WIDTH} or more. Received: {width}")
    if check and values["--output"] is None:
        return UsageError("--check needs --output, the file to compare with")
    for option in ("--pictures", "--chosen"):
        if values[option] is not None and positional[0] != "decision":
            return UsageError(f"{option} applies only to the decision source")
    return Options(
        positional[0],
        positional[1],
        values["--format"] or "text",
        values["--output"],
        int(width),
        check,
        values["--pictures"],
        values["--chosen"],
    )


def run(argv: Sequence[str], ports: Ports) -> Result:
    """The whole command as a function of its arguments and its ports."""
    parsed = parse_arguments(argv)
    if isinstance(parsed, HelpRequest):
        return Result(0, USAGE, "")
    if isinstance(parsed, UsageError):
        return Result(2, "", f"Error: {parsed.message}\n\n{USAGE}")
    view = SOURCES[parsed.source](parsed, ports)
    faults = view.messages if isinstance(view, Fault) else check_view(view)
    if faults and not isinstance(view, Fault) and parsed.source != "model":
        faults = (*faults, _AT_FAULT)
    if faults or isinstance(view, Fault):
        return Result(1, "", "".join(f"Error: {message}\n" for message in faults))
    drawn = PRESENTATIONS[parsed.format](view, parsed)
    if parsed.output is None:
        return Result(0, drawn, "")
    if parsed.check:
        try:
            current = ports.read_text(parsed.output) == drawn
        except OSError:
            current = False
        if current:
            return Result(0, f"current: {parsed.output}\n", "")
        return Result(1, "", f"Error: {parsed.output} is missing or stale. Run the command again without --check.\n")
    try:
        ports.write_text(parsed.output, drawn)
    except OSError as failure:
        return Result(1, "", f"Error: cannot write {parsed.output}: {failure.strerror or failure}\n")
    return Result(0, f"wrote {parsed.output}\n", "")


# ---------------------------------------------------------------------------
# File system edge
# ---------------------------------------------------------------------------

BUNDLE_SCRIPT = os.path.join(
    os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))),
    "recording-handoff",
    "scripts",
    "plan-bundle.py",
)


class _SourceOnlyLoader(importlib.machinery.SourceFileLoader):
    def set_data(self, path: str, data: bytes, *, _mode: int = 0o666) -> None:
        return None


def _bundle_reader():
    """The bundle reader of recording-handoff, so that one program reads a bundle in one way."""
    name = "plan_bundle"
    if name in sys.modules:
        return sys.modules[name]
    if not os.path.isfile(BUNDLE_SCRIPT):
        raise FileNotFoundError(2, "the bundle reader of recording-handoff is not installed beside this skill", BUNDLE_SCRIPT)
    loader = _SourceOnlyLoader(name, BUNDLE_SCRIPT)
    spec = importlib.util.spec_from_file_location(name, BUNDLE_SCRIPT, loader=loader)
    assert spec is not None
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    loader.exec_module(module)
    return module


def _work_of(reader, bundle, root: str) -> Work:
    plan = bundle.concepts.get("plan")
    title = (plan.data or {}).get("title") if plan is not None else None
    records = []
    for file in bundle.files:
        if file.reserved or file.directory != "work":
            continue
        data = file.data or {}
        name, readiness = data.get("title"), data.get("readiness")
        records.append(
            WorkRecord(
                id=file.id,
                title=name if isinstance(name, str) and name.strip() else file.id,
                package=data.get("kind") == "work-package",
                readiness=readiness if isinstance(readiness, str) else None,
                deprecated=data.get("status") == "deprecated",
                depends_on=tuple(target.id for target in reader.relation_targets(file, "depends_on")),
            )
        )
    name = title if isinstance(title, str) and title.strip() else os.path.basename(os.path.abspath(root))
    return Work(name, tuple(records))


def read_work(root: str) -> Work:
    reader = _bundle_reader()
    return _work_of(reader, reader.load_bundle(reader.read_bundle_source(root)), root)


def read_checks(root: str) -> Checks:
    reader = _bundle_reader()
    bundle = reader.load_bundle(reader.read_bundle_source(root))
    criteria: dict[str, tuple[str, ...]] = {}
    verdicts: list[Verdict] = []
    for file in bundle.files:
        data = file.data or {}
        if file.reserved:
            continue
        if file.directory == "work":
            listed = data.get("criteria")
            criteria[file.id] = tuple(
                entry["id"] for entry in listed if isinstance(entry, dict) and isinstance(entry.get("id"), str)
            ) if isinstance(listed, list) else ()
        elif data.get("type") == "Workflow Verdict" and isinstance(data.get("work"), str):
            generated, results = data.get("generated"), data.get("results")
            at = generated.get("at") if isinstance(generated, dict) else None
            verdicts.append(
                Verdict(
                    work=data["work"],
                    at=at if isinstance(at, str) else "",
                    independent=data.get("source") == "independent",
                    results=tuple(
                        (entry["criterion"], entry["result"])
                        for entry in (results if isinstance(results, list) else [])
                        if isinstance(entry, dict)
                        and isinstance(entry.get("criterion"), str)
                        and isinstance(entry.get("result"), str)
                    ),
                )
            )
    return Checks(_work_of(reader, bundle, root), criteria, tuple(verdicts))


def read_decision(path: str) -> Decision:
    reader = _bundle_reader()
    file = reader.read_bundle_file(os.path.basename(path), read_text(path))
    data = file.data or {}
    title, state = data.get("title"), data.get("state")
    return Decision(
        title if isinstance(title, str) and title.strip() else os.path.basename(path),
        state if isinstance(state, str) else "",
        file.body,
    )


def read_text(path: str) -> str:
    with open(path, encoding="utf-8") as handle:
        return handle.read()


def write_text(path: str, text: str) -> None:
    with open(path, "w", encoding="utf-8", newline="\n") as handle:
        handle.write(text)


def main(argv: Sequence[str]) -> int:
    result = run(argv, Ports(read_text, read_work, read_checks, read_decision, write_text))
    sys.stdout.write(result.output)
    sys.stderr.write(result.errors)
    return result.status


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
