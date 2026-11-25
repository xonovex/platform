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
        self.assertEqual(messages([]), ("the model must be an object with a kind",))

    def test_every_fault_of_the_form_is_reported_in_one_pass(self):
        found = messages(
            {
                "kind": 3,
                "title": "two\nlines",
                "extra": 1,
                "layers": "top",
                "nodes": [{"id": "a b"}, "x", {"id": "c", "label": "", "colour": "red"}],
                "edges": [{"from": "a"}, 4, {"from": "c", "to": "c", "why": 1, "label": 5, "answer": "yes"}],
            }
        )
        self.assertEqual(
            found,
            (
                "unknown key 'extra'",
                "kind must be one of: calls, work-dependencies, work-checks, package-dependencies, choice",
                "title must be one line of text",
                "layers must be a list of names, from the top layer to the bottom layer",
                "nodes[0]: id must start with a letter or a digit and hold only letters, digits, . _ / -",
                "nodes[1] must be an object with an id",
                "nodes[2]: unknown key 'colour'",
                "nodes[2]: label must be one line of text",
                "edges[0]: from and to must each be the id of a node",
                "edges[1] must be an object with from and to",
                "edges[2]: unknown key 'why'",
                "edges[2]: label must be one line of text",
                "edges[2]: answer must be true or false",
            ),
        )


class RulesOfADiagram(unittest.TestCase):
    def test_an_unknown_kind_names_the_kinds(self):
        self.assertEqual(
            messages({"kind": "flow", "title": "T", "nodes": [{"id": "a"}]}),
            ("kind must be one of: calls, work-dependencies, work-checks, package-dependencies, choice. Received: 'flow'",),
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


CALLS = {
    "kind": "calls",
    "title": "Reminders",
    "nodes": [{"id": "a", "state": "settled"}, {"id": "b", "state": "future"}],
    "edges": [
        {"from": "a", "to": "b", "label": "Asks"},
        {"from": "b", "to": "a", "label": "Answers", "answer": True},
        {"from": "a", "to": "b", "label": "Asks"},
        {"from": "b", "to": "b"},
    ],
}


class RulesOfASequence(unittest.TestCase):
    def test_a_sequence_may_repeat_an_arrow_turn_back_and_point_to_its_own_node(self):
        parsed = M.parse_model(CALLS)
        assert isinstance(parsed, M.Diagram), parsed
        self.assertEqual(parsed.edges[1], M.Edge("b", "a", "Answers", True))
        self.assertEqual(M.parse_model(M.model_value(parsed)), parsed)

    def test_a_sequence_has_no_layers(self):
        self.assertEqual(
            messages({**CALLS, "layers": ["top"]}),
            ("layers do not apply to the kind calls, which is drawn as a sequence",),
        )

    def test_a_graph_has_no_label_and_no_answer_on_an_arrow(self):
        found = messages(
            {
                "kind": "work-dependencies",
                "title": "T",
                "nodes": [{"id": "a"}, {"id": "b"}],
                "edges": [{"from": "a", "to": "b", "label": "then"}],
            }
        )
        self.assertEqual(
            found, ("edge 'a' to 'b': label and answer apply only to a kind that is drawn as a sequence",)
        )

    def test_every_kind_gives_each_state_a_tone_and_a_meaning(self):
        for kind in M.KINDS.values():
            self.assertIn(kind.form, ("graph", "sequence"))
            for state in kind.states.values():
                self.assertIn(state.tone, ("settled", "open", "future", "current"))
                self.assertTrue(state.meaning)


CHOICE = {
    "kind": "choice",
    "title": "Who retries",
    "state": "open",
    "criteria": ["Simple", "Safe"],
    "options": [
        {
            "name": "A. The service",
            "chosen": True,
            "gains": "No new part",
            "costs": "It waits",
            "scores": [80, None],
            "diagram": {"kind": "calls", "nodes": [{"id": "s"}], "edges": [{"from": "s", "to": "s", "label": "Retries"}]},
        },
        {"name": "B. A worker", "scores": [50, 90]},
    ],
}


class Choices(unittest.TestCase):
    def test_a_choice_holds_its_options_with_scores_and_diagrams(self):
        parsed = M.parse_model(CHOICE)
        assert isinstance(parsed, M.Choice), parsed
        first, second = parsed.options
        self.assertEqual((parsed.title, parsed.state, parsed.criteria), ("Who retries", "open", ("Simple", "Safe")))
        self.assertEqual((first.name, first.chosen, first.gains, first.costs, first.scores), ("A. The service", True, "No new part", "It waits", (80, None)))
        self.assertEqual(first.diagram, M.Diagram("calls", "A. The service", (), (M.Node("s", "s"),), (M.Edge("s", "s", "Retries"),)))
        self.assertEqual(second, M.Option("B. A worker", False, None, None, (50, 90)))

    def test_the_written_form_reads_back_as_the_same_choice(self):
        parsed = M.parse_model(CHOICE)
        assert isinstance(parsed, M.Choice)
        self.assertEqual(M.parse_model(M.model_value(parsed)), parsed)

    def test_an_option_without_scores_gets_none_for_each_criterion(self):
        parsed = M.parse_model({**CHOICE, "options": [{"name": "A"}]})
        assert isinstance(parsed, M.Choice), parsed
        self.assertEqual(parsed.options[0].scores, (None, None))

    def test_the_form_of_a_choice_is_checked_in_one_pass(self):
        found = messages(
            {
                "kind": "choice",
                "title": "",
                "why": 1,
                "criteria": "Simple",
                "options": [3, {"name": "A", "chosen": "yes", "gains": 4, "scores": [True], "diagram": [], "x": 1}, {}],
            }
        )
        self.assertEqual(
            found,
            (
                "unknown key 'why'",
                "title must be one line of text",
                "state must be one of: settled, open, paused, partly-settled",
                "criteria must be a list of names",
                "options[0] must be an object with a name",
                "options[1]: unknown key 'x'",
                "options[1]: chosen must be true or false",
                "options[1]: gains must be one line of text",
                "options[1]: scores must be a list of whole numbers, with null for no score",
                "options[1]: diagram: a diagram must be an object with kind, title, nodes and edges",
                "options[2]: name must be one line of text",
            ),
        )

    def test_the_rules_of_a_choice(self):
        graph = {"kind": "package-dependencies", "nodes": [{"id": "p", "state": "big"}]}
        found = messages(
            {
                "kind": "choice",
                "title": "T",
                "state": "decided",
                "criteria": ["Simple", "Simple"],
                "options": [
                    {"name": "A", "chosen": True, "scores": [101, 5], "diagram": CHOICE["options"][0]["diagram"]},
                    {"name": "A", "chosen": True, "scores": [1], "diagram": graph},
                ],
            }
        )
        self.assertEqual(
            found,
            (
                "state must be one of: settled, open, paused, partly-settled. Received: 'decided'",
                "criteria must not name a criterion twice",
                "option 'A': a score is a whole number from 0 to 100",
                "option 'A' appears twice",
                "option 'A': scores must hold one entry for each of the 2 criteria",
                "option 'A': node 'p': state must be one of: new, changed, unchanged, removed. Received: 'big'",
                "at most one option is chosen",
                "the diagrams of the options must have one kind. Received: calls, package-dependencies",
            ),
        )

    def test_a_choice_needs_an_option(self):
        self.assertEqual(
            messages({"kind": "choice", "title": "T", "state": "open", "options": []}),
            ("options must hold at least one option",),
        )


if __name__ == "__main__":
    unittest.main()
