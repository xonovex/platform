"""The decision source of plan-diagram.py: the options of a decision file as a choice."""

import unittest

import plan_diagram_support as S

M = S.model
D = S.decision

BODY = """
# Decision

When a customer saves a search, the Accounts service shall store it.

# Reason

Customer data stays in one place.

# Options considered

| Option                       | Simple | Safe | Gains                   | Costs               |
| ---------------------------- | ------ | ---- | ----------------------- | ------------------- |
| A. Accounts service (chosen) | 80     | 90%  | One place               | A new kind of record |
| B. Search service            | 70     |      | Close to the query code | A second place \\| a copy |

# Holds either way

- A guest cannot save a search.
"""

PICTURE = M.Diagram("calls", "A", (), (M.Node("shop", "shop"),), ())


def choice(body: str = BODY, **more) -> object:
    return D.decision_choice("Where it is stored", "settled", body, **more)


class OptionsTable(unittest.TestCase):
    def test_the_table_gives_the_options_their_texts_scores_and_the_marked_pick(self):
        self.assertEqual(
            choice(),
            M.Choice(
                "Where it is stored",
                "settled",
                ("Simple", "Safe"),
                (
                    M.Option("A. Accounts service", True, "One place", "A new kind of record", (80, 90)),
                    M.Option("B. Search service", False, "Close to the query code", "A second place | a copy", (70, None)),
                ),
            ),
        )
        self.assertEqual(M.check_choice(choice()), ())

    def test_a_table_with_only_gains_and_costs_has_no_criteria(self):
        body = "# Options considered\n\n| Option | Gains | Costs |\n| --- | --- | --- |\n| Device id | Fits | Needs the id |\n"
        self.assertEqual(
            choice(body), M.Choice("Where it is stored", "settled", (), (M.Option("Device id", False, "Fits", "Needs the id"),))
        )

    def test_a_row_shorter_than_the_header_and_an_empty_cell_give_no_text(self):
        body = "# Options considered\n| Option | Gains | Costs |\n|---|:--|--:|\n| A | Fits |\n| B |  | Slow |\n|  | x | y |\n"
        found = choice(body)
        assert isinstance(found, M.Choice), found
        self.assertEqual(found.options, (M.Option("A", False, "Fits", None), M.Option("B", False, None, "Slow")))

    def test_the_table_ends_at_the_first_line_that_is_no_row(self):
        body = BODY.replace("# Holds either way", "| C. Not an option | 1 | 1 | x | y |")
        found = choice(body)
        assert isinstance(found, M.Choice), found
        self.assertEqual(len(found.options), 2)

    def test_a_decision_without_the_table_is_reported(self):
        for body in ("# Decision\n\nText.\n", "# Options considered\n\nNone were weighed.\n\n# Reason\n", "# Options considered\n| A |\n| B |\n| C |\n"):
            self.assertEqual(choice(body), M.ModelErrors(('the decision has no table under "# Options considered"',)))

    def test_a_cell_under_a_criterion_that_is_no_score_is_reported(self):
        found = choice(BODY.replace("| 70     |", "| high   |"))
        self.assertEqual(
            found, M.ModelErrors(("option 'B. Search service': the cell under 'Simple' is not a score from 0 to 100",))
        )


class PickAndPictures(unittest.TestCase):
    def test_the_caller_names_the_pick_by_letter_or_by_name_when_the_table_marks_none(self):
        body = BODY.replace(" (chosen)", "         ")
        for name in ("B", "B. Search service"):
            found = choice(body, chosen=name)
            assert isinstance(found, M.Choice), found
            self.assertEqual([option.chosen for option in found.options], [False, True])
        self.assertEqual([option.chosen for option in choice(body).options], [False, False])

    def test_a_pick_that_is_no_option_is_reported(self):
        self.assertEqual(choice(chosen="C"), M.ModelErrors(("the chosen option 'C' is not an option of the decision",)))

    def test_a_picture_belongs_to_the_option_with_its_letter_or_its_name(self):
        found = choice(pictures={"A": PICTURE, "B. Search service": PICTURE})
        assert isinstance(found, M.Choice), found
        self.assertEqual([option.diagram for option in found.options], [PICTURE, PICTURE])

    def test_a_picture_for_no_option_is_reported(self):
        self.assertEqual(
            choice(pictures={"C": PICTURE}),
            M.ModelErrors(("the pictures name the option 'C', which the decision does not have",)),
        )

    def test_the_letter_of_an_option(self):
        self.assertEqual([D.option_key(name) for name in ("A. Device id", "b) x", "12: y", "Device id", "An option. Long")], ["A", "b", "12", "Device id", "An option. Long"])


if __name__ == "__main__":
    unittest.main()
