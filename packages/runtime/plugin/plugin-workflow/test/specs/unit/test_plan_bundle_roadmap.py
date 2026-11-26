"""The roadmap of a family: its schema, the family rules and the report of a family with roadmap findings."""

import unittest


import plan_bundle_support as S
pb = S.pb

MEMBERS = ("alpha", "beta", "gamma")
LISTED = "  - bundle: alpha\n    depends_on: []\n  - bundle: beta\n    depends_on: [alpha]\n  - bundle: gamma\n    depends_on: [alpha, beta]\n"


def schema_problems(text: str) -> list[tuple[str, int, str, str]]:
    found = pb.schema_findings(pb.load_bundle(pb.BundleSource((("roadmap.md", text),))), S.registry())
    return [(f.path, f.line, f.severity, f.message) for f in found]


def family(text: str, members: tuple[str, ...] = MEMBERS) -> list[tuple[str, int, str, str]]:
    found = pb.roadmap_findings(text, members, S.registry())
    return [(f.path, f.line, f.severity, f.message) for f in found]


def rules(changes: str, members: tuple[str, ...] = MEMBERS) -> list[tuple[str, int, str, str]]:
    return family(S.roadmap(changes), members)


class RoadmapSchema(unittest.TestCase):
    def test_a_valid_roadmap_passes(self):
        self.assertEqual(schema_problems(S.roadmap(LISTED)), [])

    def test_a_roadmap_with_no_changes_key_fails(self):
        text = S.doc(S.header("Workflow Roadmap", "workflow/roadmap/1"))
        self.assertEqual(
            schema_problems(text), [("roadmap.md", 2, "error", "missing required key changes")]
        )

    def test_a_change_needs_both_keys(self):
        found = schema_problems(S.roadmap("  - bundle: alpha\n  - depends_on: []\n"))
        self.assertEqual(
            [message for *_, message in found],
            ["changes[0]: missing required key depends_on", "changes[1]: missing required key bundle"],
        )

    def test_names_are_kebab_case_and_dependencies_are_unique(self):
        found = schema_problems(S.roadmap("  - bundle: Alpha\n    depends_on: [beta, beta, Gamma_1]\n"))
        self.assertEqual(len(found), 3)
        self.assertTrue(all(severity == "error" for _, _, severity, _ in found))

    def test_a_document_of_another_type_is_not_a_roadmap(self):
        text = S.doc(S.header("Workflow Roadmap", "workflow/plan/1", extra="changes: []\n"))
        self.assertTrue(schema_problems(text))


class FamilyRules(unittest.TestCase):
    def test_a_valid_roadmap_has_no_finding(self):
        self.assertEqual(rules(LISTED), [])

    def test_a_roadmap_may_list_no_change_of_an_empty_family(self):
        self.assertEqual(rules("  []\n", ()), [])

    def test_member_that_is_not_listed(self):
        changes = "  - bundle: alpha\n    depends_on: []\n  - bundle: gamma\n    depends_on: []\n"
        self.assertEqual(
            rules(changes),
            [("roadmap.md", 7, "error", "member bundle is not listed in changes: beta")],
        )

    def test_every_unlisted_member_is_reported(self):
        self.assertEqual(
            rules("  []\n"),
            [("roadmap.md", 7, "error", f"member bundle is not listed in changes: {name}") for name in MEMBERS],
        )

    def test_bundle_that_names_no_member(self):
        changes = LISTED + "  - bundle: delta\n    depends_on: []\n"
        self.assertEqual(rules(changes), [("roadmap.md", 14, "error", "bundle names no member bundle: delta")])

    def test_depends_on_that_names_no_member(self):
        changes = "  - bundle: alpha\n    depends_on: []\n  - bundle: beta\n    depends_on:\n      - alpha\n      - delta\n  - bundle: gamma\n    depends_on: []\n"
        self.assertEqual(rules(changes), [("roadmap.md", 13, "error", "depends_on names no member bundle: delta")])

    def test_a_dependency_on_an_unlisted_member_is_one_finding(self):
        changes = "  - bundle: alpha\n    depends_on: [beta]\n  - bundle: gamma\n    depends_on: []\n"
        self.assertEqual(
            rules(changes), [("roadmap.md", 7, "error", "member bundle is not listed in changes: beta")]
        )

    def test_bundle_listed_twice(self):
        changes = LISTED + "  - bundle: beta\n    depends_on: []\n"
        self.assertEqual(rules(changes), [("roadmap.md", 14, "error", "bundle is listed twice: beta")])

    def test_depends_on_that_names_its_own_change(self):
        changes = "  - bundle: alpha\n    depends_on: [alpha]\n  - bundle: beta\n    depends_on: []\n  - bundle: gamma\n    depends_on: []\n"
        self.assertEqual(
            rules(changes), [("roadmap.md", 9, "error", "depends_on refers to the change itself: alpha")]
        )

    def test_a_self_reference_is_no_cycle(self):
        changes = "  - bundle: alpha\n    depends_on: [alpha]\n  - bundle: beta\n    depends_on: [alpha]\n  - bundle: gamma\n    depends_on: []\n"
        self.assertEqual([m for *_, m in rules(changes)], ["depends_on refers to the change itself: alpha"])

    def test_a_cycle_is_reported_once_in_name_order(self):
        changes = "  - bundle: gamma\n    depends_on: [beta]\n  - bundle: beta\n    depends_on: [alpha]\n  - bundle: alpha\n    depends_on: [gamma]\n"
        self.assertEqual(
            rules(changes), [("roadmap.md", 13, "error", "depends_on forms a cycle: alpha, beta, gamma")]
        )

    def test_two_cycles_are_two_findings_and_a_tail_is_no_part_of_one(self):
        members = ("a", "b", "c", "d", "e")
        changes = (
            "  - bundle: a\n    depends_on: [b]\n  - bundle: b\n    depends_on: [a]\n"
            "  - bundle: c\n    depends_on: [d]\n  - bundle: d\n    depends_on: [c]\n"
            "  - bundle: e\n    depends_on: [a]\n"
        )
        self.assertEqual(
            [(line, message) for _, line, _, message in rules(changes, members)],
            [(9, "depends_on forms a cycle: a, b"), (13, "depends_on forms a cycle: c, d")],
        )

    def test_a_dependency_chain_is_no_cycle(self):
        changes = "  - bundle: gamma\n    depends_on: [beta]\n  - bundle: beta\n    depends_on: [alpha]\n  - bundle: alpha\n    depends_on: []\n"
        self.assertEqual(rules(changes), [])

    def test_findings_of_the_schema_do_not_hide_the_family_rules(self):
        found = rules("  - bundle: alpha\n  - bundle: beta\n    depends_on: []\n  - bundle: gamma\n    depends_on: []\n")
        self.assertEqual([m for *_, m in found], ["changes[0]: missing required key depends_on"])
        found = rules("  - bundle: alpha\n    depends_on: []\n  - bundle: delta\n    depends_on: []\n")
        self.assertEqual(
            sorted(m for *_, m in found),
            [
                "bundle names no member bundle: delta",
                "member bundle is not listed in changes: beta",
                "member bundle is not listed in changes: gamma",
            ],
        )

    def test_a_roadmap_without_changes_leaves_the_members_to_the_schema(self):
        text = S.doc(S.header("Workflow Roadmap", "workflow/roadmap/1"))
        self.assertEqual([m for *_, m in family(text)], ["missing required key changes"])

    def test_a_prose_roadmap_has_no_frontmatter(self):
        self.assertEqual(
            family("# Roadmap\n\nalpha, then beta.\n"),
            [("roadmap.md", 1, "error", "no frontmatter: a concept document starts with a --- line")],
        )

    def test_a_schema_that_is_not_found_is_a_warning(self):
        found = pb.roadmap_findings(S.roadmap(LISTED), MEMBERS, S.registry(S.schema_sources({"common.schema.json": S.COMMON})))
        self.assertEqual(
            [(f.path, f.severity, f.message) for f in found],
            [("roadmap.md", "warning", "schema file for workflow/roadmap/1 not found")],
        )

    def test_a_dependency_cycle_check_of_the_graph(self):
        graph = {"a": ("b",), "b": ("c", "x"), "c": ("a",), "d": ("d",), "e": ("a",)}
        self.assertEqual(pb.dependency_cycles(graph), (("a", "b", "c"),))


class FamilyReport(unittest.TestCase):
    def test_roadmap_findings_keep_their_bare_path_beside_member_findings(self):
        findings = pb.finish(
            (
                pb.prefix_finding(pb.error("plan.md", 3, "m"), "alpha"),
                *pb.roadmap_findings(S.roadmap("  []\n"), ("alpha",), S.registry()),
            )
        )
        self.assertEqual(
            [(f.path, f.line) for f in findings], [("alpha/plan.md", 3), ("roadmap.md", 7)]
        )

    def test_an_empty_family_with_roadmap_findings_prints_them(self):
        findings = pb.roadmap_findings(S.roadmap("  - bundle: alpha\n    depends_on: []\n"), (), S.registry())
        self.assertEqual(
            pb.render_report(findings, None, "text", "/cwd", ("plans", ())),
            "roadmap.md:8: error: bundle names no member bundle: alpha\n1 finding: 1 error, 0 warnings\n",
        )

    def test_json_report_of_a_family_with_roadmap_findings(self):
        findings = pb.roadmap_findings(S.roadmap("  - bundle: alpha\n    depends_on: []\n"), ("alpha", "beta"), S.registry())
        self.assertEqual(
            pb.render_report(findings, None, "json", "/cwd", ("plans", ("alpha", "beta"))),
            "{\n"
            '  "findings": [\n'
            "    {\n"
            '      "path": "roadmap.md",\n'
            '      "line": 7,\n'
            '      "severity": "error",\n'
            '      "message": "member bundle is not listed in changes: beta"\n'
            "    }\n"
            "  ],\n"
            '  "summary": {\n'
            '    "findings": 1,\n'
            '    "errors": 1,\n'
            '    "warnings": 0\n'
            "  },\n"
            '  "bundles": [\n'
            '    "alpha",\n'
            '    "beta"\n'
            "  ]\n"
            "}\n",
        )

    def test_the_exit_status_is_the_worst_of_members_and_roadmap(self):
        findings = pb.roadmap_findings(S.roadmap("  []\n"), ("alpha",), S.registry())
        self.assertEqual(pb.exit_status(findings), 1)
        self.assertEqual(pb.exit_status(pb.roadmap_findings(S.roadmap(LISTED), MEMBERS, S.registry())), 0)


if __name__ == "__main__":
    unittest.main()
