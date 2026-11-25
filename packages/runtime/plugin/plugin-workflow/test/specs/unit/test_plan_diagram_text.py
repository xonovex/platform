"""The text presentation of plan-diagram.py: boxes and arrows in plain characters."""

import random
import unittest

import plan_diagram_support as S

M = S.model


def drawn(diagram, label_width: int = 24) -> str:
    return S.text.render_text(diagram, label_width)


class Form(unittest.TestCase):
    def test_one_arrow_goes_straight_down(self):
        self.assertEqual(
            drawn(S.diagram([("first", "second")])),
            "Title\n"
            "\n"
            " +-------+\n"
            " | first |\n"
            " +-------+\n"
            "     |\n"
            "     v\n"
            "+--------+\n"
            "| second |\n"
            "+--------+\n"
            "\n"
            "An arrow from A down to B: A is complete before B starts.\n",
        )

    def test_the_arrows_of_one_box_share_one_line(self):
        self.assertEqual(
            drawn(S.diagram([("a", "b"), ("a", "c")])),
            "Title\n"
            "\n"
            "    +---+\n"
            "    | a |\n"
            "    +---+\n"
            "      |\n"
            "  +---+---+\n"
            "  v       v\n"
            "+---+   +---+\n"
            "| b |   | c |\n"
            "+---+   +---+\n"
            "\n"
            "An arrow from A down to B: A is complete before B starts.\n",
        )

    def test_two_arrows_arrive_at_one_box_apart_from_each_other(self):
        self.assertEqual(
            drawn(S.diagram([("a", "c"), ("b", "c")])),
            "Title\n"
            "\n"
            "+---+   +---+\n"
            "| a |   | b |\n"
            "+---+   +---+\n"
            "  |       |\n"
            "  +--+ +--+\n"
            "     v v\n"
            "   +-----+\n"
            "   | c   |\n"
            "   +-----+\n"
            "\n"
            "An arrow from A down to B: A is complete before B starts.\n",
        )

    def test_a_long_arrow_passes_a_row_as_an_upright_line(self):
        text = drawn(S.diagram([("a", "b"), ("b", "c"), ("a", "c")]))
        self.assertEqual(S.traced_arrows(text), {("a", "b"), ("b", "c"), ("a", "c")})

    def test_a_label_wraps_and_a_note_and_a_state_get_their_own_lines(self):
        diagram = M.Diagram(
            "package-dependencies",
            "Packages",
            (),
            (M.Node("p", "a package with a long name", None, "new", "it runs programs"),),
            (),
        )
        self.assertEqual(
            drawn(diagram, 16),
            "Packages\n"
            "\n"
            "+------------------+\n"
            "| a package with a |\n"
            "| long name        |\n"
            "| (it runs         |\n"
            "| programs)        |\n"
            "| [new]            |\n"
            "+------------------+\n"
            "\n"
            "An arrow from A down to B: A uses B.\n"
            "[new]: the change adds it.\n",
        )

    def test_the_name_of_a_layer_stands_left_of_its_first_row(self):
        diagram = M.Diagram(
            "package-dependencies",
            "Packages",
            ("products", "kit"),
            (M.Node("app", "app", "products"), M.Node("kit", "kit", "kit", "unchanged")),
            (M.Edge("app", "kit"),),
        )
        self.assertEqual(
            drawn(diagram),
            "Packages\n"
            "\n"
            "              +-----+\n"
            "products      | app |\n"
            "              +-----+\n"
            "                 |\n"
            "                 v\n"
            "          +-------------+\n"
            "kit       | kit         |\n"
            "          | [unchanged] |\n"
            "          +-------------+\n"
            "\n"
            "An arrow from A down to B: A uses B.\n"
            "[unchanged]: the change leaves it as it is.\n",
        )

    def test_the_legend_explains_only_the_states_in_use(self):
        diagram = M.Diagram(
            "work-dependencies", "T", (), (M.Node("a", "a", None, "waiting"), M.Node("b", "b")), (M.Edge("a", "b"),)
        )
        self.assertTrue(
            drawn(diagram).endswith(
                "An arrow from A down to B: A is complete before B starts.\n[waiting]: it waits on an open decision.\n"
            )
        )

    def test_no_line_ends_in_a_space(self):
        text = drawn(S.diagram([("a", "c"), ("b", "c"), ("a", "d"), ("c", "e"), ("a", "e")]))
        self.assertEqual([line for line in text.split("\n") if line != line.rstrip()], [])

    def test_the_same_diagram_gives_the_same_text(self):
        diagram = S.diagram([("a", "c"), ("b", "c"), ("a", "d"), ("c", "e"), ("a", "e")])
        self.assertEqual(drawn(diagram), drawn(diagram))


class EveryArrowCanBeFollowed(unittest.TestCase):
    def test_two_lines_that_cross_stay_apart(self):
        edges = [("a", "y"), ("a", "z"), ("b", "x"), ("b", "z"), ("c", "x"), ("c", "y")]
        self.assertEqual(S.traced_arrows(drawn(S.diagram(edges, ["a", "b", "c", "x", "y", "z"]))), set(edges))

    def test_a_box_takes_many_arrows(self):
        edges = [(f"s{index}", "sink") for index in range(7)]
        self.assertEqual(S.traced_arrows(drawn(S.diagram(edges))), set(edges))

    def test_generated_diagrams_read_back_as_their_model(self):
        for seed in range(150):
            generator = random.Random(seed)
            names = [f"n{index}" for index in range(generator.randint(2, 11))]
            density = generator.choice((0.15, 0.3, 0.5))
            edges = [
                (upper, lower)
                for at, upper in enumerate(names)
                for lower in names[at + 1 :]
                if generator.random() < density
            ]
            with self.subTest(seed=seed):
                text = drawn(S.diagram(edges, names))
                self.assertEqual(S.traced_arrows(text), set(edges), f"\n{text}")

    def test_generated_layered_diagrams_read_back_as_their_model(self):
        layers = ("top", "middle", "bottom")
        for seed in range(80):
            generator = random.Random(1000 + seed)
            names = [f"n{index}" for index in range(generator.randint(3, 10))]
            layer = {name: layers[min(2, index * 3 // len(names))] for index, name in enumerate(names)}
            edges = [
                (upper, lower)
                for at, upper in enumerate(names)
                for lower in names[at + 1 :]
                if generator.random() < 0.3
            ]
            diagram = M.Diagram(
                "package-dependencies",
                "T",
                layers,
                tuple(M.Node(name, name, layer[name]) for name in names),
                tuple(M.Edge(upper, lower) for upper, lower in edges),
            )
            with self.subTest(seed=seed):
                self.assertEqual(M.check_diagram(diagram), ())
                text = drawn(diagram)
                self.assertEqual(S.traced_arrows(text), set(edges), f"\n{text}")


if __name__ == "__main__":
    unittest.main()
