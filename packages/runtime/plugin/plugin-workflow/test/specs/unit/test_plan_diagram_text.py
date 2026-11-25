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


CALLS = M.Diagram(
    "calls",
    "Reminders",
    (),
    (M.Node("b", "Booking", None, "settled"), M.Node("q", "Queue", None, "open", "new")),
    (M.Edge("b", "q", "Sends a change"), M.Edge("q", "b", None, True), M.Edge("q", "q", "Keeps it")),
)


def calls(*arrows: tuple[str, str, str]) -> object:
    nodes = (M.Node("a", "App", None, "settled"), M.Node("s", "Service", None, "open"), M.Node("w", "Worker", None, "open"))
    return M.Diagram("calls", "T", (), nodes, tuple(M.Edge(upper, lower, label) for upper, lower, label in arrows))


CHOICE = M.Choice(
    "Who retries",
    "open",
    ("Simple", "Safe"),
    (
        M.Option("A. The service retries", True, "No new part", "The service waits", (80, 60), calls(("a", "s", "Pays"), ("s", "s", "Retries"))),
        M.Option("B. A worker retries", False, None, None, (50, None), calls(("a", "s", "Pays"), ("w", "s", "Retries"))),
        M.Option("C. Nobody retries", False, None, None, (90, 10)),
    ),
)


class Sequence(unittest.TestCase):
    def test_the_arrows_stand_in_their_order_between_the_nodes(self):
        self.assertEqual(
            drawn(CALLS, 16),
            "Reminders\n"
            "\n"
            "+-----------+        +--------+\n"
            "| Booking   |        | Queue  |\n"
            "| [settled] |        | (new)  |\n"
            "+-----------+        | [open] |\n"
            "      |              +--------+\n"
            "      |                   |\n"
            "      | Sends a change    |\n"
            "      |------------------>|\n"
            "      |                   |\n"
            "      |<-- - - - - - - - -|\n"
            "      |                   |\n"
            "      |                   |--+  Keeps it\n"
            "      |                   |<-+\n"
            "      |                   |\n"
            "\n"
            "An arrow from A to B: A calls B. A dashed arrow is an answer.\n"
            "[settled]: a decision settled it.\n"
            "[open]: an open decision can change it.\n",
        )

    def test_a_label_wraps_between_the_two_nodes_of_its_arrow(self):
        diagram = M.Diagram(
            "calls", "T", (), (M.Node("a", "a"), M.Node("b", "b")), (M.Edge("b", "a", "one two three four five six"),)
        )
        self.assertEqual(
            drawn(diagram, 12).split("\n")[5:10],
            ["  |               |", "  | one two three |", "  | four five six |", "  |<--------------|", "  |               |"],
        )

    def test_an_arrow_passes_over_the_node_between(self):
        diagram = M.Diagram(
            "calls", "T", (), (M.Node("a", "a"), M.Node("b", "b"), M.Node("c", "c")), (M.Edge("a", "c", "far"),)
        )
        self.assertIn("  |------------------------------>|", drawn(diagram, 12).split("\n"))


class ChoiceText(unittest.TestCase):
    def test_each_option_has_its_picture_and_the_table_marks_the_chosen_one(self):
        self.assertEqual(
            drawn(CHOICE, 12),
            "Who retries [open]\n"
            "\n"
            "A. The service retries (chosen)\n"
            "\n"
            "  +-----------+    +---------+     +--------+\n"
            "  | App       |    | Service |     | Worker |\n"
            "  | [settled] |    | [open]  |     | [open] |\n"
            "  +-----------+    +---------+     +--------+\n"
            "        |               |               |\n"
            "        | Pays          |               |\n"
            "        |-------------->|               |\n"
            "        |               |               |\n"
            "        |               |--+  Retries   |\n"
            "        |               |<-+            |\n"
            "        |               |               |\n"
            "\n"
            "  Gains: No new part\n"
            "  Costs: The service waits\n"
            "\n"
            "B. A worker retries\n"
            "\n"
            "  +-----------+    +---------+     +--------+\n"
            "  | App       |    | Service |     | Worker |\n"
            "  | [settled] |    | [open]  |     | [open] |\n"
            "  +-----------+    +---------+     +--------+\n"
            "        |               |               |\n"
            "        | Pays          |               |\n"
            "        |-------------->|               |\n"
            "        |               |               |\n"
            "        |               | Retries       |\n"
            "        |               |<--------------|\n"
            "        |               |               |\n"
            "\n"
            "C. Nobody retries\n"
            "\n"
            "+------------------------+--------+------+--------+\n"
            "| Option                 | Simple | Safe | Choice |\n"
            "+------------------------+--------+------+--------+\n"
            "| A. The service retries |     80 |   60 | chosen |\n"
            "| B. A worker retries    |     50 |    - |        |\n"
            "| C. Nobody retries      |     90 |   10 |        |\n"
            "+------------------------+--------+------+--------+\n"
            "\n"
            "An arrow from A to B: A calls B. A dashed arrow is an answer.\n"
            "[settled]: a decision settled it.\n"
            "[open]: an open decision can change it.\n",
        )

    def test_a_choice_without_scores_pictures_or_a_pick_lists_its_options(self):
        choice = M.Choice("Where it is stored", "open", (), (M.Option("Accounts", False, "One place"), M.Option("Search")))
        self.assertEqual(
            drawn(choice), "Where it is stored [open]\n\nAccounts\n  Gains: One place\n\nSearch\n"
        )

    def test_a_long_option_name_wraps_in_the_table_and_long_prose_wraps_under_it(self):
        name = "A. The engine reads the program files beside the assets of the game"
        text = drawn(M.Choice("T", "settled", ("Fit",), (M.Option(name, True, "word " * 30, None, (70,)),)))
        self.assertIn("| A. The engine reads the program files |  70 | chosen |", text)
        self.assertIn("| beside the assets of the game         |     |        |", text)
        self.assertTrue(all(len(line) <= 78 for line in text.split("\n")))

    def test_the_pictures_of_a_choice_can_have_the_graph_form(self):
        flow = M.Diagram("package-dependencies", "T", (), (M.Node("game", "game"), M.Node("engine", "engine")), (M.Edge("game", "engine"),))
        text = drawn(M.Choice("T", "open", (), (M.Option("A", False, None, None, (), flow),)))
        self.assertEqual(S.traced_arrows("\n".join(line[2:] for line in text.split("\n"))), {("game", "engine")})
        self.assertTrue(text.endswith("\nAn arrow from A down to B: A uses B.\n"))


if __name__ == "__main__":
    unittest.main()
