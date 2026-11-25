"""The diagram model of plan-diagram.py: reading a model file and the rules of a diagram."""

import unittest

import plan_diagram_support as S

M = S.model

PACKAGES = {
    "kind": "package-dependencies",
    "title": "Packages",
    "layers": ["products", "kit"],
    "nodes": [
        {"id": "app", "layer": "products", "state": "changed", "note": "the editor"},
        {"id": "kit", "label": "the kit", "layer": "kit"},
    ],
    "edges": [{"from": "app", "to": "kit"}],
}


def messages(value) -> tuple[str, ...]:
    parsed = M.parse_model(value)
    assert isinstance(parsed, M.ModelErrors), parsed
    return parsed.messages


class ReadingAModel(unittest.TestCase):
    def test_a_model_becomes_a_diagram(self):
        self.assertEqual(
            M.parse_model(PACKAGES),
            M.Diagram(
                "package-dependencies",
                "Packages",
                ("products", "kit"),
                (M.Node("app", "app", "products", "changed", "the editor"), M.Node("kit", "the kit", "kit")),
                (M.Edge("app", "kit"),),
            ),
        )

    def test_the_written_form_reads_back_as_the_same_diagram(self):
        parsed = M.parse_model(PACKAGES)
        assert isinstance(parsed, M.Diagram)
        self.assertEqual(M.parse_model(M.model_value(parsed)), parsed)

    def test_the_written_form_holds_only_keys_with_a_value(self):
        parsed = M.parse_model({"kind": "work-dependencies", "title": "T", "nodes": [{"id": "a"}]})
        assert isinstance(parsed, M.Diagram)
        self.assertEqual(
            M.model_value(parsed),
            {"kind": "work-dependencies", "title": "T", "nodes": [{"id": "a", "label": "a"}], "edges": []},
        )

    def test_a_value_that_is_no_object_is_refused(self):
        self.assertEqual(messages([]), ("the model must be an object with kind, title, nodes and edges",))

    def test_every_fault_of_the_form_is_reported_in_one_pass(self):
        found = messages(
            {
                "kind": 3,
                "title": "two\nlines",
                "extra": 1,
                "layers": "top",
                "nodes": [{"id": "a b"}, "x", {"id": "c", "label": "", "colour": "red"}],
                "edges": [{"from": "a"}, 4, {"from": "c", "to": "c", "why": 1}],
            }
        )
        self.assertEqual(
            found,
            (
                "unknown key 'extra'",
                "kind must be one of: work-dependencies, package-dependencies",
                "title must be one line of text",
                "layers must be a list of names, from the top layer to the bottom layer",
                "nodes[0]: id must start with a letter or a digit and hold only letters, digits, . _ / -",
                "nodes[1] must be an object with an id",
                "nodes[2]: unknown key 'colour'",
                "nodes[2]: label must be one line of text",
                "edges[0]: from and to must each be the id of a node",
                "edges[1] must be an object with from and to",
                "edges[2]: unknown key 'why'",
            ),
        )


class RulesOfADiagram(unittest.TestCase):
    def test_an_unknown_kind_names_the_kinds(self):
        self.assertEqual(
            messages({"kind": "flow", "title": "T", "nodes": [{"id": "a"}]}),
            ("kind must be one of: work-dependencies, package-dependencies. Received: 'flow'",),
        )

    def test_a_diagram_needs_a_node(self):
        self.assertEqual(
            messages({"kind": "work-dependencies", "title": "T", "nodes": []}), ("nodes must hold at least one node",)
        )

    def test_a_state_belongs_to_the_kind(self):
        self.assertEqual(
            messages({"kind": "work-dependencies", "title": "T", "nodes": [{"id": "a", "state": "new"}]}),
            ("node 'a': state must be one of: ready, waiting. Received: 'new'",),
        )

    def test_a_node_and_an_edge_appear_once(self):
        found = messages(
            {
                "kind": "work-dependencies",
                "title": "T",
                "nodes": [{"id": "a"}, {"id": "a"}, {"id": "b"}],
                "edges": [{"from": "a", "to": "b"}, {"from": "a", "to": "b"}],
            }
        )
        self.assertEqual(found, ("node 'a' appears twice", "edge 'a' to 'b' appears twice"))

    def test_an_edge_joins_two_different_nodes_of_the_model(self):
        found = messages(
            {
                "kind": "work-dependencies",
                "title": "T",
                "nodes": [{"id": "a"}],
                "edges": [{"from": "a", "to": "a"}, {"from": "a", "to": "z"}],
            }
        )
        self.assertEqual(
            found, ("edge 'a' to 'a': a node cannot point to itself", "edge 'a' to 'z': no node 'z'")
        )

    def test_a_circle_of_arrows_names_its_nodes(self):
        found = messages(
            {
                "kind": "work-dependencies",
                "title": "T",
                "nodes": [{"id": "a"}, {"id": "b"}, {"id": "c"}, {"id": "d"}],
                "edges": [{"from": "a", "to": "b"}, {"from": "b", "to": "c"}, {"from": "c", "to": "b"}, {"from": "c", "to": "d"}],
            }
        )
        self.assertEqual(found, ("the arrows form a circle through: b, c, d",))

    def test_layers_are_named_once_and_every_node_has_one(self):
        found = messages(
            {
                "kind": "package-dependencies",
                "title": "T",
                "layers": ["top", "top"],
                "nodes": [{"id": "a"}, {"id": "b", "layer": "side"}],
            }
        )
        self.assertEqual(
            found,
            (
                "layers must not name a layer twice",
                "node 'a': layer is required when the model names layers",
                "node 'b': layer 'side' is not in layers",
            ),
        )

    def test_an_arrow_never_points_to_a_higher_layer(self):
        found = messages(
            {
                "kind": "package-dependencies",
                "title": "T",
                "layers": ["products", "kit"],
                "nodes": [{"id": "app", "layer": "products"}, {"id": "kit", "layer": "kit"}],
                "edges": [{"from": "kit", "to": "app"}],
            }
        )
        self.assertEqual(
            found, ("edge 'kit' to 'app': layer 'kit' is below layer 'products', and an arrow never points up",)
        )

    def test_an_arrow_may_join_two_nodes_of_one_layer(self):
        parsed = M.parse_model(
            {
                "kind": "package-dependencies",
                "title": "T",
                "layers": ["libraries"],
                "nodes": [{"id": "a", "layer": "libraries"}, {"id": "b", "layer": "libraries"}],
                "edges": [{"from": "a", "to": "b"}],
            }
        )
        self.assertIsInstance(parsed, M.Diagram)


if __name__ == "__main__":
    unittest.main()
