"""The command of plan-diagram.py: its arguments, its sources and its presentations."""

import json
import unittest

import plan_diagram_support as S

C = S.command
Record = S.work.WorkRecord

MODEL = {"kind": "work-dependencies", "title": "T", "nodes": [{"id": "a"}, {"id": "b"}], "edges": [{"from": "a", "to": "b"}]}
WORK = C.Work(
    "The change",
    (Record("work/a", "First", False, "ready", False, ()), Record("work/b", "Second", False, "ready", False, ("work/a",))),
)


class Outside:
    """The ports of the command, held in memory."""

    def __init__(self, files: dict[str, str] | None = None, work: object = WORK) -> None:
        self.files = dict(files or {})
        self.work = work
        self.written: dict[str, str] = {}

    def read_text(self, path: str) -> str:
        if path not in self.files:
            raise FileNotFoundError(2, "No such file or directory", path)
        return self.files[path]

    def read_work(self, path: str) -> object:
        if isinstance(self.work, OSError):
            raise self.work
        return self.work

    def write_text(self, path: str, text: str) -> None:
        if path.startswith("/denied/"):
            raise PermissionError(13, "Permission denied", path)
        self.written[path] = text

    def ports(self) -> object:
        return C.Ports(self.read_text, self.read_work, self.write_text)


def run(argv: list[str], outside: Outside | None = None) -> object:
    return C.run(argv, (outside or Outside({"m.json": json.dumps(MODEL)})).ports())


class Arguments(unittest.TestCase):
    def test_defaults(self):
        self.assertEqual(C.parse_arguments(["work", "plans/x"]), C.Options("work", "plans/x", "text", None, 24, False))

    def test_options_in_any_place(self):
        self.assertEqual(
            C.parse_arguments(["--format", "plantuml", "model", "--output", "o.puml", "m.json", "--label-width", "30"]),
            C.Options("model", "m.json", "plantuml", "o.puml", 30),
        )

    def test_help(self):
        self.assertEqual(C.parse_arguments(["nonsense", "--help"]), C.HelpRequest())
        self.assertEqual(C.parse_arguments(["-h"]), C.HelpRequest())

    def test_usage_errors_name_what_is_accepted(self):
        cases = {
            (): "missing source. Sources: work, model",
            ("draw", "x"): "the source must be one of: work, model. Received: draw",
            ("work",): "missing path for the work source",
            ("work", "a", "b"): "unexpected argument: b",
            ("work", "a", "--format"): "--format needs a value",
            ("work", "a", "--format", "svg"): "--format must be one of: text, plantuml, model. Received: svg",
            ("work", "a", "--label-width", "wide"): "--label-width must be a whole number of 8 or more. Received: wide",
            ("work", "a", "--label-width", "7"): "--label-width must be a whole number of 8 or more. Received: 7",
            ("work", "a", "--colour"): "unknown option: --colour",
            ("work", "a", "--check"): "--check needs --output, the file to compare with",
        }
        for argv, message in cases.items():
            with self.subTest(argv=argv):
                self.assertEqual(C.parse_arguments(argv), C.UsageError(message))


class Run(unittest.TestCase):
    def test_help_prints_the_usage(self):
        self.assertEqual(run(["--help"]), C.Result(0, C.USAGE, ""))

    def test_a_usage_error_ends_with_status_two_and_the_usage(self):
        result = run(["work"])
        self.assertEqual((result.status, result.output), (2, ""))
        self.assertEqual(result.errors, f"Error: missing path for the work source\n\n{C.USAGE}")

    def test_the_work_source_draws_text_by_default(self):
        result = run(["work", "plans/x"])
        self.assertEqual((result.status, result.errors), (0, ""))
        self.assertTrue(result.output.startswith("Work of The change\n\n"))
        self.assertIn("| First   |", result.output)

    def test_every_source_works_with_every_presentation(self):
        for source, path in (("work", "plans/x"), ("model", "m.json")):
            for name in C.PRESENTATIONS:
                with self.subTest(source=source, presentation=name):
                    result = run([source, path, "--format", name])
                    self.assertEqual((result.status, result.errors), (0, ""))
                    self.assertTrue(result.output)

    def test_the_model_presentation_of_a_model_file_is_the_same_model(self):
        result = run(["model", "m.json", "--format", "model"])
        self.assertEqual(json.loads(result.output), {**MODEL, "nodes": [{"id": "a", "label": "a"}, {"id": "b", "label": "b"}]})

    def test_the_plantuml_source_names_where_it_came_from_and_how_to_render_it(self):
        result = run(["work", "../plans/x/", "--format", "plantuml", "--output", "diagrams/x-work.puml"], outside := Outside())
        self.assertEqual(result, C.Result(0, "wrote diagrams/x-work.puml\n", ""))
        lines = outside.written["diagrams/x-work.puml"].split("\n")
        self.assertEqual(
            lines[:3],
            [
                "@startuml",
                "' Generated by plan-diagram.py from the work source x. Do not edit it by hand.",
                "' Render: plantuml --svg x-work.puml",
            ],
        )

    def test_a_fault_of_the_model_ends_with_status_one(self):
        outside = Outside({"m.json": json.dumps({**MODEL, "edges": [{"from": "a", "to": "z"}]})})
        self.assertEqual(run(["model", "m.json"], outside), C.Result(1, "", "Error: edge 'a' to 'z': no node 'z'\n"))

    def test_a_file_that_is_missing_or_no_json_is_reported(self):
        self.assertEqual(
            run(["model", "none.json"]), C.Result(1, "", "Error: cannot read the model none.json: No such file or directory\n")
        )
        self.assertEqual(
            run(["model", "m.json"], Outside({"m.json": "{"})).errors,
            "Error: m.json is not JSON: Expecting property name enclosed in double quotes at line 1\n",
        )

    def test_a_bundle_that_cannot_be_read_or_holds_no_work_is_reported(self):
        missing = Outside(work=FileNotFoundError(2, "No such file or directory", "plans/x"))
        self.assertEqual(
            run(["work", "plans/x"], missing), C.Result(1, "", "Error: cannot read the bundle plans/x: No such file or directory\n")
        )
        self.assertEqual(
            run(["work", "plans/x"], Outside(work=C.Work("T", ()))).errors,
            "Error: the bundle plans/x holds no work file. The work outline is written with the plan.\n",
        )

    def test_a_circle_in_the_work_points_to_the_validator(self):
        circle = C.Work("T", (Record("work/a", "A", False, "ready", False, ("work/b",)), Record("work/b", "B", False, "ready", False, ("work/a",))))
        self.assertEqual(
            run(["work", "plans/x"], Outside(work=circle)).errors,
            "Error: the arrows form a circle through: work/a, work/b\nError: Validate the bundle to see the work files at fault.\n",
        )

    def test_check_writes_nothing_and_reports_a_current_file(self):
        outside = Outside()
        argv = ["work", "plans/x", "--format", "plantuml", "--output", "x-work.puml"]
        run(argv, outside)
        outside.files.update(outside.written)
        outside.written.clear()
        self.assertEqual(run([*argv, "--check"], outside), C.Result(0, "current: x-work.puml\n", ""))
        self.assertEqual(outside.written, {})

    def test_check_reports_a_stale_or_missing_file(self):
        argv = ["work", "plans/x", "--output", "x-work.txt", "--check"]
        message = "Error: x-work.txt is missing or stale. Run the command again without --check.\n"
        self.assertEqual(run(argv, Outside()), C.Result(1, "", message))
        self.assertEqual(run(argv, Outside({"x-work.txt": "an older drawing\n"})), C.Result(1, "", message))

    def test_a_file_that_cannot_be_written_is_reported(self):
        result = run(["work", "plans/x", "--output", "/denied/x.txt"])
        self.assertEqual(result, C.Result(1, "", "Error: cannot write /denied/x.txt: Permission denied\n"))


if __name__ == "__main__":
    unittest.main()
