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
                self.assertRegex(S.plantuml.render_plantuml(diagram), rf'rectangle "a\\n\[{name}\]" as n1 #[0-9A-F]{{6}}\n')


if __name__ == "__main__":
    unittest.main()
