"""The work source of plan-diagram.py: the dependency diagram of the work files of a change."""

import unittest

import plan_diagram_support as S

M = S.model
Record = S.work.WorkRecord


def record(name: str, depends_on: tuple[str, ...] = (), **changes) -> object:
    values = {"title": name.upper(), "package": False, "readiness": "ready", "deprecated": False}
    values.update(changes)
    return Record(id=f"work/{name}", depends_on=tuple(f"work/{upper}" for upper in depends_on), **values)


class WorkDiagram(unittest.TestCase):
    def test_a_dependency_is_an_arrow_from_the_work_that_comes_first(self):
        diagram = S.work.work_diagram("Work of X", [record("a"), record("b", ("a",), readiness="waiting")])
        self.assertEqual(
            diagram,
            M.Diagram(
                "work-dependencies",
                "Work of X",
                (),
                (M.Node("work/a", "A", None, "ready"), M.Node("work/b", "B", None, "waiting")),
                (M.Edge("work/a", "work/b"),),
            ),
        )
        self.assertEqual(M.check_diagram(diagram), ())

    def test_deprecated_work_is_not_drawn_and_gives_no_arrow(self):
        diagram = S.work.work_diagram("T", [record("old", deprecated=True), record("b", ("old",))])
        self.assertEqual((diagram.nodes, diagram.edges), ((M.Node("work/b", "B", None, "ready"),), ()))

    def test_a_dependency_on_a_file_outside_the_bundle_gives_no_arrow(self):
        diagram = S.work.work_diagram("T", [record("b", ("missing",))])
        self.assertEqual(diagram.edges, ())

    def test_a_work_package_is_drawn_only_where_an_arrow_touches_it(self):
        records = [record("group", package=True, readiness=None), record("gate", package=True, readiness=None), record("a", ("gate",))]
        diagram = S.work.work_diagram("T", records)
        self.assertEqual(diagram.nodes, (M.Node("work/gate", "GATE"), M.Node("work/a", "A", None, "ready")))

    def test_a_readiness_outside_the_kind_gives_no_state(self):
        diagram = S.work.work_diagram("T", [record("a", readiness="soon")])
        self.assertEqual(diagram.nodes, (M.Node("work/a", "A"),))

    def test_a_dependency_named_twice_or_on_itself_gives_one_arrow_or_none(self):
        diagram = S.work.work_diagram("T", [record("a"), record("b", ("a", "a", "b"))])
        self.assertEqual(diagram.edges, (M.Edge("work/a", "work/b"),))

    def test_a_circle_is_left_for_the_check_of_the_model(self):
        diagram = S.work.work_diagram("T", [record("a", ("b",)), record("b", ("a",))])
        self.assertEqual(M.check_diagram(diagram), ("the arrows form a circle through: work/a, work/b",))


if __name__ == "__main__":
    unittest.main()
