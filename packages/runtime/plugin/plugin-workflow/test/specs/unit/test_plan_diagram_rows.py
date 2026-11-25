"""The rows of plan-diagram.py: which node stands in which row and in which order."""

import unittest

import plan_diagram_support as S

M = S.model


def ids(result) -> list[list[str]]:
    return [[slot.id for slot in row] for row in result.rows]


class Rows(unittest.TestCase):
    def test_a_node_stands_one_row_below_its_lowest_upper_node(self):
        result = S.rows.diagram_rows(S.diagram([("a", "b"), ("b", "c"), ("a", "d")]))
        self.assertEqual(ids(result), [["a"], ["b", "d"], ["c"]])

    def test_a_node_without_an_arrow_stands_in_the_first_row(self):
        result = S.rows.diagram_rows(S.diagram([("a", "b")], ["a", "b", "alone"]))
        self.assertEqual(ids(result), [["a", "alone"], ["b"]])

    def test_an_arrow_that_passes_a_row_gets_a_waypoint_in_it(self):
        result = S.rows.diagram_rows(S.diagram([("a", "b"), ("b", "c"), ("a", "c")]))
        self.assertEqual(ids(result), [["a"], ["b", "a>c@1"], ["c"]])
        self.assertIsNone(result.rows[1][1].node)
        self.assertEqual(
            result.links,
            ((S.rows.Link("a", "b"), S.rows.Link("a", "a>c@1")), (S.rows.Link("b", "c"), S.rows.Link("a>c@1", "c"))),
        )

    def test_a_row_is_ordered_to_keep_arrows_from_crossing(self):
        result = S.rows.diagram_rows(S.diagram([("a", "y"), ("b", "x")], ["a", "b", "x", "y"]))
        self.assertEqual(ids(result), [["a", "b"], ["y", "x"]])

    def test_a_layer_holds_its_own_rows_in_the_order_of_the_layers(self):
        diagram = M.Diagram(
            "package-dependencies",
            "T",
            ("products", "libraries", "kit"),
            (
                M.Node("kit", "kit", "kit"),
                M.Node("app", "app", "products"),
                M.Node("pack", "pack", "libraries"),
                M.Node("core", "core", "libraries"),
            ),
            (M.Edge("app", "pack"), M.Edge("pack", "core"), M.Edge("core", "kit"), M.Edge("app", "kit")),
        )
        result = S.rows.diagram_rows(diagram)
        self.assertEqual(ids(result), [["app"], ["pack", "app>kit@1"], ["core", "app>kit@2"], ["kit"]])
        self.assertEqual(result.layers, ("products", "libraries", "libraries", "kit"))

    def test_a_layer_without_a_node_gets_no_row(self):
        diagram = M.Diagram(
            "package-dependencies", "T", ("products", "empty", "kit"), (M.Node("a", "a", "products"), M.Node("k", "k", "kit")), ()
        )
        self.assertEqual(S.rows.diagram_rows(diagram).layers, ("products", "kit"))


if __name__ == "__main__":
    unittest.main()
