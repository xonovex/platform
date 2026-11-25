"""The PlantUML presentation of plan-diagram.py."""

import unittest

import plan_diagram_support as S

M = S.model


class Source(unittest.TestCase):
    def test_a_diagram_without_layers(self):
        diagram = M.Diagram(
            "work-dependencies",
            "Work of the change",
            (),
            (M.Node("work/a-2345", "First step", None, "ready"), M.Node("work/b-2345", "Second step", None, "waiting")),
            (M.Edge("work/a-2345", "work/b-2345"),),
        )
        self.assertEqual(
            S.plantuml.render_plantuml(diagram, ("Generated.", "Render: plantuml --svg work.puml")),
            "@startuml\n"
            "' Generated.\n"
            "' Render: plantuml --svg work.puml\n"
            "top to bottom direction\n"
            "skinparam shadowing false\n"
            "title Work of the change\n"
            "\n"
            'rectangle "First step\\n[ready]" as n1 #C8E6C9\n'
            'rectangle "Second step\\n[waiting]" as n2 #FFE0B2\n'
            "\n"
            "n1 --> n2\n"
            "\n"
            "legend bottom\n"
            "  An arrow from A down to B: A is complete before B starts.\n"
            "  [ready]: no open decision blocks it.\n"
            "  [waiting]: it waits on an open decision.\n"
            "endlegend\n"
            "@enduml\n",
        )

    def test_a_layer_is_a_frame_around_its_nodes(self):
        diagram = M.Diagram(
            "package-dependencies",
            "Packages",
            ("products", "empty", "kit"),
            (M.Node("app", "app", "products", "new", "the editor"), M.Node("kit", "kit", "kit")),
            (M.Edge("app", "kit"),),
        )
        self.assertEqual(
            S.plantuml.render_plantuml(diagram),
            "@startuml\n"
            "top to bottom direction\n"
            "skinparam shadowing false\n"
            "title Packages\n"
            "\n"
            'frame "products" as layer1 {\n'
            '  rectangle "app\\n(the editor)\\n[new]" as n1 #BBDEFB\n'
            "}\n"
            'frame "kit" as layer3 {\n'
            '  rectangle "kit" as n2\n'
            "}\n"
            "\n"
            "n1 --> n2\n"
            "\n"
            "legend bottom\n"
            "  An arrow from A down to B: A uses B.\n"
            "  [new]: the change adds it.\n"
            "endlegend\n"
            "@enduml\n",
        )

    def test_a_quote_and_a_backslash_cannot_end_a_label(self):
        diagram = M.Diagram("work-dependencies", "T", (), (M.Node("a", 'the "new" C:\\path'),), ())
        self.assertIn('rectangle "the <U+0022>new<U+0022> C:<U+005C>path" as n1\n', S.plantuml.render_plantuml(diagram))

    def test_every_state_of_every_kind_has_a_color(self):
        for kind in M.KINDS.values():
            for name in kind.states:
                diagram = M.Diagram(kind.name, "T", (), (M.Node("a", "a", None, name),), ())
                box = rf'rectangle "a\\n\[{name}\]"' if kind.form == "graph" else rf'participant "a \[{name}\]"'
                self.assertRegex(S.plantuml.render_plantuml(diagram), rf"{box} as n1 #[0-9A-F]{{6}}\n")


CALLS = M.Diagram(
    "calls",
    "Reminders",
    (),
    (M.Node("b", "Booking", None, "settled"), M.Node("q", "Queue", None, "open", "new")),
    (M.Edge("b", "q", "Sends a change"), M.Edge("q", "b", None, True), M.Edge("q", "q", 'Keeps "it"')),
)


def calls(*arrows: tuple[str, str, str]) -> object:
    nodes = (M.Node("a", "App", None, "settled"), M.Node("s", "Service", None, "open"), M.Node("w", "Worker", None, "open"))
    return M.Diagram("calls", "T", (), nodes, tuple(M.Edge(upper, lower, label) for upper, lower, label in arrows))


class SequenceSource(unittest.TestCase):
    def test_a_node_is_a_participant_and_an_answer_is_a_dashed_arrow(self):
        self.assertEqual(
            S.plantuml.render_plantuml(CALLS),
            "@startuml\n"
            "title Reminders\n"
            "skinparam maxMessageSize 150\n"
            "\n"
            'participant "Booking [settled]" as n1 #C8E6C9\n'
            'participant "Queue [open]\\n(new)" as n2 #FFE0B2\n'
            "\n"
            "n1 -> n2 : Sends a change\n"
            "n2 --> n1\n"
            "n2 -> n2 : Keeps <U+0022>it<U+0022>\n"
            "\n"
            "legend bottom\n"
            "  An arrow from A to B: A calls B. A dashed arrow is an answer.\n"
            "  [settled]: a decision settled it.\n"
            "  [open]: an open decision can change it.\n"
            "endlegend\n"
            "@enduml\n",
        )


class ChoiceSource(unittest.TestCase):
    def test_sequence_pictures_become_one_branch_for_each_option(self):
        choice = M.Choice(
            "Who retries",
            "open",
            ("Simple", "Safe"),
            (
                M.Option("A. The service retries", True, "No new part", None, (80, 60), calls(("a", "s", "Pays"), ("s", "s", "Retries"))),
                M.Option("B. A worker retries", False, None, None, (50, None), calls(("a", "s", "Pays"), ("w", "s", "Retries"))),
                M.Option("C. Nobody retries", False, None, None, (90, 10)),
            ),
        )
        self.assertEqual(
            S.plantuml.render_plantuml(choice),
            "@startuml\n"
            "title Who retries [open]\n"
            "skinparam maxMessageSize 150\n"
            "\n"
            'participant "App [settled]" as n1 #C8E6C9\n'
            'participant "Service [open]" as n2 #FFE0B2\n'
            'participant "Worker [open]" as n3 #FFE0B2\n'
            "\n"
            "alt A. The service retries [chosen]\n"
            "  n1 -> n2 : Pays\n"
            "  n2 -> n2 : Retries\n"
            "else B. A worker retries [open]\n"
            "  n1 -> n2 : Pays\n"
            "  n3 -> n2 : Retries\n"
            "end\n"
            "\n"
            "legend bottom\n"
            "  |= Option |= Simple |= Safe |= Choice |\n"
            "  | A. The service retries | 80 | 60 | chosen |\n"
            "  | B. A worker retries | 50 | - |   |\n"
            "  | C. Nobody retries | 90 | 10 |   |\n"
            "  An arrow from A to B: A calls B. A dashed arrow is an answer.\n"
            "  [settled]: a decision settled it.\n"
            "  [open]: an open decision can change it.\n"
            "endlegend\n"
            "@enduml\n",
        )

    def test_graph_pictures_become_one_frame_for_each_option(self):
        flow = M.Diagram("package-dependencies", "T", (), (M.Node("game", "game", None, "new"), M.Node("engine", "engine")), (M.Edge("game", "engine"),))
        choice = M.Choice("How", "settled", (), (M.Option("A", True, None, None, (), flow), M.Option("B")))
        self.assertEqual(
            S.plantuml.render_plantuml(choice),
            "@startuml\n"
            "top to bottom direction\n"
            "skinparam shadowing false\n"
            "title How [settled]\n"
            "\n"
            'frame "A (chosen)" as o1 #C8E6C9 {\n'
            '  rectangle "game\\n[new]" as o1_n1 #BBDEFB\n'
            '  rectangle "engine" as o1_n2\n'
            "  o1_n1 --> o1_n2\n"
            "}\n"
            'rectangle "B" as o2\n'
            "\n"
            "legend bottom\n"
            "  |= Option |= Choice |\n"
            "  | A | chosen |\n"
            "  | B |   |\n"
            "  An arrow from A down to B: A uses B.\n"
            "  [new]: the change adds it.\n"
            "endlegend\n"
            "@enduml\n",
        )

    def test_a_choice_with_nothing_to_explain_has_no_legend(self):
        choice = M.Choice("Where", "open", (), (M.Option("Accounts"), M.Option("Search")))
        self.assertNotIn("legend", S.plantuml.render_plantuml(choice))


if __name__ == "__main__":
    unittest.main()
