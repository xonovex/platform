"""The checks source of plan-diagram.py: the work of a change with the result of its criteria."""

import unittest

import plan_diagram_support as S

M = S.model
Record = S.work.WorkRecord
Verdict = S.checks.Verdict

A, B = "work/a", "work/b"
RECORDS = [Record(A, "First", False, "ready", False, ()), Record(B, "Second", False, "ready", False, (A,))]
CRITERIA = {A: ("c1", "c2"), B: ("c1",)}


def nodes(verdicts: list, records: list = RECORDS, criteria: dict = CRITERIA) -> list[tuple]:
    diagram = S.checks.checks_diagram("Checks of X", records, criteria, verdicts)
    assert M.check_diagram(diagram) == (), M.check_diagram(diagram)
    return [(node.id, node.state, node.note) for node in diagram.nodes]


class ChecksDiagram(unittest.TestCase):
    def test_work_without_a_verdict_is_unchecked_and_keeps_its_arrows(self):
        diagram = S.checks.checks_diagram("Checks of X", RECORDS, CRITERIA, [])
        self.assertEqual((diagram.kind, diagram.title, diagram.edges), ("work-checks", "Checks of X", (M.Edge(A, B),)))
        self.assertEqual(
            nodes([]), [(A, "unchecked", "2 criteria, no verdict"), (B, "unchecked", "1 criteria, no verdict")]
        )

    def test_every_criterion_passed(self):
        verdict = Verdict(A, "2026-10-28T09:00:00Z", True, (("c1", "pass"), ("c2", "pass")))
        self.assertEqual(nodes([verdict])[0], (A, "passed", "2 of 2 pass, independent"))

    def test_a_failed_criterion_outweighs_a_blocked_one_and_a_blocked_one_a_missing_one(self):
        at = "2026-10-28T09:00:00Z"
        cases = {
            (("c1", "pass"), ("c2", "fail")): ("failed", "1 of 2 pass, self-check"),
            (("c1", "blocked"), ("c2", "fail")): ("failed", "0 of 2 pass, self-check"),
            (("c1", "pass"), ("c2", "blocked")): ("blocked", "1 of 2 pass, self-check"),
            (("c1", "pass"),): ("unchecked", "1 of 2 pass, self-check"),
        }
        for results, expected in cases.items():
            with self.subTest(results=results):
                self.assertEqual(nodes([Verdict(A, at, False, results)])[0], (A, *expected))

    def test_the_newest_verdict_of_a_work_item_counts(self):
        old = Verdict(A, "2026-10-28T09:00:00Z", False, (("c1", "fail"), ("c2", "pass")))
        new = Verdict(A, "2026-10-29T09:00:00Z", True, (("c1", "pass"), ("c2", "pass")))
        for order in ([old, new], [new, old]):
            self.assertEqual(nodes(order)[0], (A, "passed", "2 of 2 pass, independent"))

    def test_a_verdict_for_other_work_changes_nothing(self):
        self.assertEqual(nodes([Verdict("work/z", "2026-10-28T09:00:00Z", True, (("c1", "pass"),))]), nodes([]))

    def test_a_work_item_without_criteria_is_never_passed(self):
        verdict = Verdict(A, "2026-10-28T09:00:00Z", True, ())
        self.assertEqual(nodes([verdict], criteria={})[0], (A, "unchecked", "0 of 0 pass, independent"))

    def test_deprecated_work_is_left_out_and_a_package_has_no_state(self):
        records = [
            Record("work/gate", "Gate", True, None, False, ()),
            Record("work/group", "Group", True, None, False, ()),
            Record("work/old", "Old", False, "ready", True, ()),
            Record(A, "First", False, "ready", False, ("work/gate", "work/old")),
        ]
        self.assertEqual(
            nodes([], records), [("work/gate", None, None), (A, "unchecked", "2 criteria, no verdict")]
        )


if __name__ == "__main__":
    unittest.main()
