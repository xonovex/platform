"""Layer 3 of plan-bundle.py: rules that span files, file locations and footnotes."""

import unittest


import plan_bundle_support as S
pb = S.pb

OLD = "decisions/old-abcd"
NEW = "decisions/new-abcd"


def cross(files: dict[str, str]) -> list[tuple[str, int, str, str]]:
    return [(f.path, f.line, f.severity, f.message) for f in pb.cross_file_findings(S.bundle(files))]


def located(path: str, text: str) -> list[str]:
    return [f.message for f in pb.location_findings(pb.read_bundle_file(path, text))]


class Relations(unittest.TestCase):
    def test_relation_refers_to_its_own_file(self):
        files = {"work/w-abcd.md": S.work(extra="depends_on: [work/w-abcd]\nparent: work/w-abcd\n")}
        self.assertEqual(
            cross(files),
            [
                ("work/w-abcd.md", 10, "error", "depends_on refers to this file itself"),
                ("work/w-abcd.md", 11, "error", "parent refers to this file itself"),
            ],
        )

    def test_refinement_relation_keys_are_not_relations(self):
        files = {"work/w-abcd.md": S.work(extra="session: work/w-abcd\nfolded_into: [work/w-abcd]\n")}
        self.assertEqual(cross(files), [])

    def test_unknown_lists_are_not_checked(self):
        extra = "links:\n  - {service: s, key: K, fields: {title: ''}}\n  - {service: s, key: K}\n"
        self.assertEqual(cross({"work/w-abcd.md": S.work(extra=extra)}), [])

    def test_decision_relation_must_name_a_decision(self):
        files = {
            "work/w-abcd.md": S.work(),
            "verdicts/w-abcd.md": S.doc(S.header("Workflow Verdict", "workflow/verdict/1", extra="decision: work/w-abcd\n")),
        }
        self.assertEqual(
            cross(files),
            [("verdicts/w-abcd.md", 7, "error", "decision does not resolve to a Workflow Decision: work/w-abcd")],
        )


class Decisions(unittest.TestCase):
    def test_consistent_supersession_passes(self):
        files = {
            f"{OLD}.md": S.decision(extra=f"status: deprecated\nsuperseded_by: {NEW}\n"),
            f"{NEW}.md": S.decision(extra=f"supersedes: [{OLD}]\n"),
        }
        self.assertEqual(cross(files), [])

    def test_deprecated_without_replacement(self):
        self.assertEqual(
            cross({f"{OLD}.md": S.decision(extra="status: deprecated\n")}),
            [(f"{OLD}.md", 8, "error", "a deprecated decision names its replacement in superseded_by")],
        )

    def test_replacement_without_deprecation(self):
        files = {f"{OLD}.md": S.decision(extra=f"superseded_by: {NEW}\n"), f"{NEW}.md": S.decision(extra=f"supersedes: [{OLD}]\n")}
        found = cross(files)
        self.assertIn((f"{OLD}.md", 8, "error", "superseded_by is set but status is not deprecated"), found)
        self.assertIn((f"{NEW}.md", 8, "error", f"supersedes {OLD}, which is not deprecated"), found)

    def test_replacement_is_not_a_decision(self):
        files = {f"{OLD}.md": S.decision(extra="status: deprecated\nsuperseded_by: work/w-abcd\n"), "work/w-abcd.md": S.work()}
        self.assertEqual(cross(files), [(f"{OLD}.md", 9, "error", "superseded_by does not resolve to a decision: work/w-abcd")])

    def test_replacement_does_not_list_it(self):
        files = {f"{OLD}.md": S.decision(extra=f"status: deprecated\nsuperseded_by: {NEW}\n"), f"{NEW}.md": S.decision()}
        self.assertEqual(cross(files), [(f"{OLD}.md", 9, "error", f"{NEW} does not list this decision in supersedes")])

    def test_supersedes_a_file_that_is_no_decision(self):
        files = {f"{NEW}.md": S.decision(extra="supersedes: [work/w-abcd]\n"), "work/w-abcd.md": S.work()}
        self.assertEqual(cross(files), [(f"{NEW}.md", 8, "error", "supersedes does not resolve to a decision: work/w-abcd")])

    def test_supersedes_a_decision_replaced_by_another(self):
        files = {
            f"{OLD}.md": S.decision(extra="status: deprecated\nsuperseded_by: decisions/third-abcd\n"),
            f"{NEW}.md": S.decision(extra=f"supersedes: [{OLD}]\n"),
            "decisions/third-abcd.md": S.decision(extra=f"supersedes: [{OLD}]\n"),
        }
        self.assertEqual(cross(files), [(f"{NEW}.md", 8, "error", f"supersedes {OLD}, whose superseded_by is not this decision")])

    def test_unresolved_targets_are_left_to_the_schema(self):
        self.assertEqual(cross({f"{NEW}.md": S.decision(extra="supersedes: [decisions/none-abcd]\n")}), [])


class WorkItems(unittest.TestCase):
    def test_waiting_without_waits_on(self):
        self.assertEqual(
            cross({"work/w-abcd.md": S.work(readiness="waiting", extra="waits_on: []\n")}),
            [("work/w-abcd.md", 9, "error", "readiness is waiting but waits_on names no decision")],
        )

    def test_ready_with_waits_on_is_a_warning(self):
        files = {"work/w-abcd.md": S.work(extra=f"waits_on: [{OLD}]\n"), f"{OLD}.md": S.decision()}
        self.assertEqual(cross(files), [("work/w-abcd.md", 10, "warning", "readiness is ready but waits_on still names decisions")])

    def test_parent_must_be_a_work_package(self):
        files = {
            "work/w-abcd.md": S.work(extra="parent: work/other-abcd\n"),
            "work/other-abcd.md": S.work(),
            "work/p-abcd.md": S.work(kind="work-package"),
            "work/ok-abcd.md": S.work(extra="parent: work/p-abcd\n"),
        }
        self.assertEqual(cross(files), [("work/w-abcd.md", 10, "error", "parent is not a work package: work/other-abcd")])

    def test_dependency_cycle(self):
        files = {
            "work/a-abcd.md": S.work(extra="depends_on: [work/b-abcd]\n"),
            "work/b-abcd.md": S.work(extra="depends_on: [work/c-abcd]\n"),
            "work/c-abcd.md": S.work(extra="depends_on: [work/a-abcd, work/d-abcd]\n"),
            "work/d-abcd.md": S.work(),
        }
        self.assertEqual(
            cross(files),
            [("work/a-abcd.md", 10, "error", "depends_on forms a cycle: work/a-abcd, work/b-abcd, work/c-abcd")],
        )

    def test_unique_ids(self):
        extra = "criteria:\n  - {id: c1, text: a}\n  - {id: c1, text: b}\nsources:\n  - {resource: r, id: s}\n  - {resource: r, id: s}\n"
        found = cross({"work/w-abcd.md": S.work(extra=extra)})
        self.assertIn(("work/w-abcd.md", 12, "error", "id c1 is already used by criteria[0]"), found)
        self.assertIn(("work/w-abcd.md", 15, "error", "id s is already used by sources[0]"), found)

    def test_unique_ids_of_the_typed_lists(self):
        cases = (
            ("plan.md", S.plan(extra="success_criteria:\n  - {id: s1, text: a}\n  - {id: s1, text: b}\n"), 9, "id s1 is already used by success_criteria[0]"),
            ("critiques/c-abcd.md", critique("findings:\n  - {id: f1}\n  - {id: f2}\n  - {id: f1}\n"), 10, "id f1 is already used by findings[0]"),
            ("research/r-abcd.md", research("page_corrections:\n  - {id: p1}\n  - {id: p1}\n"), 10, "id p1 is already used by page_corrections[0]"),
        )
        for path, text, line, message in cases:
            with self.subTest(path):
                self.assertEqual(cross({path: text}), [(path, line, "error", message)])


def research(extra: str = "questions:\n  - {id: q-one, text: One}\n  - {id: q-two, text: Two}\n") -> str:
    return S.doc(S.header("Workflow Research", "workflow/research/1", extra=f"subject: s\n{extra}"))


def answering(research_id: str, question: str) -> str:
    return S.decision(extra=f"answers:\n  - research: {research_id}\n    question: {question}\n")


class Answers(unittest.TestCase):
    def test_answer_of_a_current_research_question_passes(self):
        files = {"research/r-abcd.md": research(), f"{OLD}.md": answering("research/r-abcd", "q-two")}
        self.assertEqual(cross(files), [])

    def test_empty_answers_and_unanswered_questions_pass(self):
        files = {"research/r-abcd.md": research(), f"{OLD}.md": S.decision(extra="answers: []\n")}
        self.assertEqual(cross(files), [])

    def test_research_must_be_research_and_a_missing_file_is_left_to_the_schema(self):
        files = {"work/w-abcd.md": S.work(), f"{OLD}.md": answering("research/gone-abcd", "q-one"), f"{NEW}.md": answering("work/w-abcd", "q-one")}
        self.assertEqual(
            cross(files),
            [(f"{NEW}.md", 9, "error", "answers research does not resolve to a Workflow Research: work/w-abcd")],
        )

    def test_deprecated_research_is_not_current(self):
        files = {"research/r-abcd.md": research("status: deprecated\nquestions:\n  - {id: q-one, text: One}\n"), f"{OLD}.md": answering("research/r-abcd", "q-one")}
        self.assertEqual(cross(files), [(f"{OLD}.md", 9, "error", "answers research is deprecated: research/r-abcd")])

    def test_corrected_research_is_not_current(self):
        files = {
            "research/r-abcd.md": research(),
            "research/s-abcd.md": research("corrects: [research/r-abcd]\nquestions: []\n"),
            f"{OLD}.md": answering("research/r-abcd", "q-one"),
        }
        self.assertEqual(
            cross(files), [(f"{OLD}.md", 9, "error", "answers research is corrected by research/s-abcd: research/r-abcd")]
        )

    def test_question_must_be_a_question_of_the_file(self):
        files = {"research/r-abcd.md": research(), f"{OLD}.md": answering("research/r-abcd", "q-three")}
        self.assertEqual(
            cross(files), [(f"{OLD}.md", 10, "error", "answers question is not a question of research/r-abcd: q-three")]
        )

    def test_entries_with_missing_or_mistyped_keys_are_left_to_the_schema(self):
        extra = "answers:\n  - {question: q-one}\n  - {research: 7, question: q-one}\n  - {research: research/r-abcd}\n  - {research: research/r-abcd, question: 7}\n  - text\n"
        files = {"research/r-abcd.md": research(), f"{OLD}.md": S.decision(extra=extra)}
        self.assertEqual(cross(files), [])


def critique(extra: str = "findings:\n  - {id: f1}\n") -> str:
    return S.doc(S.header("Workflow Critique", "workflow/critique/1", extra=extra))


def dispositions(source: str, item: str) -> str:
    entry = f"skill: revising-plan\naction: Update\ndispositions:\n  - source: {source}\n    item: {item}\n"
    return S.doc(S.header("Workflow Log Entry", "workflow/log-entry/1", "Entry", extra=entry), "\nRevised.\n")


LOG = "log/2026-10-28-revising-plan-abcd.md"


class Dispositions(unittest.TestCase):
    def test_item_of_a_critique_finding_passes(self):
        self.assertEqual(cross({"critiques/c-abcd.md": critique(), LOG: dispositions("critiques/c-abcd", "f1")}), [])

    def test_item_must_be_a_finding_of_the_critique(self):
        files = {"critiques/c-abcd.md": critique(), LOG: dispositions("critiques/c-abcd", "f2")}
        self.assertEqual(cross(files), [(LOG, 11, "error", "dispositions item is not a finding of critiques/c-abcd: f2")])

    def test_critique_without_findings_has_no_item(self):
        files = {"critiques/c-abcd.md": critique("tags: [a]\n"), LOG: dispositions("critiques/c-abcd", "f1")}
        self.assertEqual(cross(files), [(LOG, 11, "error", "dispositions item is not a finding of critiques/c-abcd: f1")])

    def test_page_correction_must_exist_in_the_research_file(self):
        corrections = "page_corrections:\n  - {id: p1, page: x, text: y}\n"
        files = {"research/r-abcd.md": research(corrections)}
        self.assertEqual(cross({**files, LOG: dispositions("research/r-abcd", "p1")}), [])
        self.assertEqual(
            cross({**files, LOG: dispositions("research/r-abcd", "p2")}),
            [(LOG, 11, "error", "dispositions item is not a page correction of research/r-abcd: p2")],
        )

    def test_quoted_note_text_of_a_research_source_is_not_checked(self):
        files = {"research/r-abcd.md": research(), LOG: dispositions("research/r-abcd", "'FIXME: reword p2'")}
        self.assertEqual(cross(files), [])

    def test_other_sources_are_not_checked(self):
        files = {"work/w-abcd.md": S.work(), LOG: dispositions("work/w-abcd", "f9")}
        self.assertEqual(cross(files), [])
        for source in ("plan", "a.jansen", "critiques/gone-abcd", "plan.md:4"):
            with self.subTest(source):
                self.assertEqual(cross({LOG: dispositions(f"'{source}'", "f9")}), [])

    def test_mistyped_entries_are_left_to_the_schema(self):
        extra = "skill: revising-plan\naction: Update\ndispositions:\n  - {source: critiques/c-abcd}\n  - {item: f9}\n  - {source: 7, item: f9}\n  - {source: critiques/c-abcd, item: 7}\n"
        entry = S.doc(S.header("Workflow Log Entry", "workflow/log-entry/1", "Entry", extra=extra), "\nRevised.\n")
        self.assertEqual(cross({"critiques/c-abcd.md": critique(), LOG: entry}), [])


def close_out(criteria: str, plan_id: str = "plan") -> str:
    return S.doc(S.header("Workflow Close-out Record", "workflow/close-out/1", extra=f"plan: {plan_id}\ncriteria:\n{criteria}"))


def plan_with(criteria: str) -> str:
    return S.plan(extra=criteria)


class CloseOut(unittest.TestCase):
    PLAN = plan_with("success_criteria:\n  - {id: s1, text: a}\n")

    def test_success_criterion_of_the_plan_passes(self):
        files = {"plan.md": self.PLAN, "close-out.md": close_out("  - {criterion: a, success_criterion: s1}\n")}
        self.assertEqual(cross(files), [])

    def test_success_criterion_must_be_a_plan_criterion(self):
        files = {"plan.md": self.PLAN, "close-out.md": close_out("  - {criterion: a, success_criterion: s1}\n  - {criterion: b, success_criterion: s2}\n")}
        self.assertEqual(
            cross(files),
            [("close-out.md", 10, "error", "criteria success_criterion is not a success_criteria id of plan: s2")],
        )

    def test_plan_without_criteria_has_no_id(self):
        files = {"plan.md": S.plan(), "close-out.md": close_out("  - {criterion: a, success_criterion: s1}\n")}
        self.assertEqual(
            cross(files),
            [("close-out.md", 9, "error", "criteria success_criterion is not a success_criteria id of plan: s1")],
        )

    def test_missing_plan_and_mistyped_keys_are_left_to_the_schema(self):
        self.assertEqual(cross({"close-out.md": close_out("  - {criterion: a, success_criterion: s1}\n")}), [])
        files = {"plan.md": self.PLAN, "close-out.md": close_out("  - {criterion: a}\n  - {criterion: b, success_criterion: 7}\n  - c\n")}
        self.assertEqual(cross(files), [])
        self.assertEqual(cross({"plan.md": self.PLAN, "close-out.md": S.doc(S.header("Workflow Close-out Record", "workflow/close-out/1", extra="plan: [x]\ncriteria: 7\n"))}), [])


def notes(self_check: str, work_id: str = "work/w-abcd") -> str:
    return S.doc(S.header("Workflow Implementation Notes", "workflow/implementation-notes/1", extra=f"work: {work_id}\nself_check:\n{self_check}"))


def accepting(work_id: str, criterion: str, state: str = "settled", by: str = "human:dana") -> str:
    entry = f"accepts:\n  - work: {work_id}\n    criterion: {criterion}\n"
    return S.decision(state=state, extra=f"verified: {{by: {by}, at: {S.AT}}}\n{entry}")


class Accepts(unittest.TestCase):
    WORK = S.work(extra="criteria:\n  - {id: c1, text: a}\n  - {id: c2, text: b}\n")

    def test_criterion_of_a_work_item_on_a_settled_verified_decision_passes(self):
        files = {"work/w-abcd.md": self.WORK, f"{OLD}.md": accepting("work/w-abcd", "c2")}
        self.assertEqual(cross(files), [])

    def test_a_person_among_several_verifications_is_enough(self):
        extra = f"verified:\n  - {{by: tester/1.0.0, at: {S.AT}}}\n  - {{by: human:dana, at: {S.AT}}}\naccepts:\n  - {{work: work/w-abcd, criterion: c1}}\n"
        self.assertEqual(cross({"work/w-abcd.md": self.WORK, f"{OLD}.md": S.decision(extra=extra)}), [])

    def test_empty_accepts_needs_no_settled_or_verified_decision(self):
        self.assertEqual(cross({f"{OLD}.md": S.decision(state="open", extra="accepts: []\n")}), [])

    def test_work_must_be_a_work_item_and_a_missing_file_is_left_to_the_schema(self):
        files = {
            "work/n-abcd.md": S.decision(),
            f"{OLD}.md": accepting("work/gone-abcd", "c1"),
            f"{NEW}.md": accepting("work/n-abcd", "c1"),
        }
        self.assertEqual(
            cross(files),
            [
                (f"{NEW}.md", 10, "error", "accepts work does not resolve to a Workflow Work Item: work/n-abcd"),
                ("work/n-abcd.md", 2, "error", "a Workflow Decision belongs at decisions/"),
            ],
        )

    def test_criterion_must_be_a_criterion_of_the_work_item(self):
        files = {"work/w-abcd.md": self.WORK, f"{OLD}.md": accepting("work/w-abcd", "c3")}
        self.assertEqual(
            cross(files), [(f"{OLD}.md", 11, "error", "accepts criterion is not a criteria id of work/w-abcd: c3")]
        )

    def test_decision_must_be_settled(self):
        files = {"work/w-abcd.md": self.WORK, f"{OLD}.md": accepting("work/w-abcd", "c1", state="partly-settled")}
        self.assertEqual(cross(files), [(f"{OLD}.md", 9, "error", "accepts names criteria but state is not settled")])

    def test_decision_must_be_verified_by_a_person(self):
        files = {"work/w-abcd.md": self.WORK, f"{OLD}.md": accepting("work/w-abcd", "c1", by="tester/1.0.0")}
        self.assertEqual(
            cross(files), [(f"{OLD}.md", 9, "error", "accepts names criteria but no human: actor verified the decision")]
        )
        unverified = S.decision(extra="accepts:\n  - {work: work/w-abcd, criterion: c1}\n")
        self.assertEqual(
            cross({"work/w-abcd.md": self.WORK, f"{OLD}.md": unverified}),
            [(f"{OLD}.md", 8, "error", "accepts names criteria but no human: actor verified the decision")],
        )

    def test_entries_with_missing_or_mistyped_keys_are_left_to_the_schema(self):
        entries = (
            "accepts:\n  - {criterion: c1}\n  - {work: 7, criterion: c1}\n  - {work: work/w-abcd}\n"
            "  - {work: work/w-abcd, criterion: 7}\n  - {work: work/n-abcd, criterion: c1}\n  - text\n"
        )
        extra = f"verified: {{by: human:dana, at: {S.AT}}}\n{entries}"
        files = {"work/w-abcd.md": self.WORK, "work/n-abcd.md": "No frontmatter.\n", f"{OLD}.md": S.decision(extra=extra)}
        self.assertEqual(cross(files), [])
        self.assertEqual(cross({f"{OLD}.md": S.decision(state="open", extra="accepts: work/w-abcd\n")}), [])


class SelfCheck(unittest.TestCase):
    WORK = S.work(extra="criteria:\n  - {id: c1, text: a}\n")
    PATH = "implementation/w-abcd/notes.md"

    def test_criterion_of_the_work_item_passes(self):
        files = {"work/w-abcd.md": self.WORK, self.PATH: notes("  - {criterion: c1, result: met}\n")}
        self.assertEqual(cross(files), [])

    def test_criterion_must_be_a_criterion_of_the_work_item(self):
        files = {"work/w-abcd.md": self.WORK, self.PATH: notes("  - {criterion: c1, result: met}\n  - {criterion: c2, result: met}\n")}
        self.assertEqual(
            cross(files), [(self.PATH, 10, "error", "self_check criterion is not a criteria id of work/w-abcd: c2")]
        )

    def test_missing_work_item_and_mistyped_keys_are_left_to_the_schema(self):
        self.assertEqual(cross({self.PATH: notes("  - {criterion: c1, result: met}\n")}), [])
        files = {"work/w-abcd.md": self.WORK, self.PATH: notes("  - {result: met}\n  - {criterion: 7}\n  - x\n")}
        self.assertEqual(cross(files), [])


COMMITS = "deliveries/w-abcd/commit-messages"
RENAME = f"{COMMITS}/rename-m3ab"
SHIP = f"{COMMITS}/ship-k2fa"


def commit(extra: str = "", work: str = "work/w-abcd") -> str:
    """A commit message whose work key is on line 7 and whose extra keys start on line 8."""
    return S.doc(S.header("Workflow Commit Message", "workflow/commit-message/1", extra=f"work: {work}\n{extra}"))


class CommitOrder(unittest.TestCase):
    def test_one_message_without_follows_and_paths_passes(self):
        self.assertEqual(cross({f"{SHIP}.md": commit()}), [])

    def test_two_ordered_messages_pass(self):
        files = {f"{RENAME}.md": commit("paths: [src/old.ts, src/new.ts]\n"), f"{SHIP}.md": commit(f"follows: {RENAME}\n")}
        self.assertEqual(cross(files), [])

    def test_two_first_messages_are_reported(self):
        files = {f"{RENAME}.md": commit("paths: [src/new.ts]\n"), f"{SHIP}.md": commit()}
        self.assertEqual(
            cross(files), [(f"{SHIP}.md", 2, "error", f"follows is missing, but {RENAME} already applies first")]
        )

    def test_two_messages_that_follow_one_are_reported(self):
        files = {
            f"{RENAME}.md": commit("paths: [src/new.ts]\n"),
            f"{COMMITS}/fix-q7ma.md": commit(f"follows: {RENAME}\n"),
            f"{SHIP}.md": commit(f"follows: {RENAME}\n"),
        }
        self.assertEqual(
            cross(files),
            [(f"{SHIP}.md", 8, "error", f"follows {RENAME}, which {COMMITS}/fix-q7ma already follows")],
        )

    def test_a_cycle_is_reported(self):
        files = {f"{RENAME}.md": commit(f"follows: {SHIP}\n"), f"{SHIP}.md": commit(f"follows: {RENAME}\n")}
        self.assertEqual(
            cross(files),
            [
                (f"{RENAME}.md", 8, "error", f"every commit message in {COMMITS} names follows, so none applies first"),
                (f"{RENAME}.md", 8, "error", f"follows forms a cycle: {RENAME}, {SHIP}"),
            ],
        )

    def test_follows_stays_in_its_delivery_and_type(self):
        other = "deliveries/v-abcd/commit-messages/ship-k2fa"
        files = {
            f"{other}.md": commit(work="work/v-abcd"),
            f"{SHIP}.md": commit(f"follows: {other}\n"),
            f"{RENAME}.md": commit("follows: deliveries/w-abcd/pull-request\n"),
            "deliveries/w-abcd/pull-request.md": S.doc(S.header("Workflow Pull Request Description", "workflow/pull-request/1")),
        }
        self.assertEqual(
            cross(files),
            [
                (f"{RENAME}.md", 8, "error", "follows does not resolve to a Workflow Commit Message: deliveries/w-abcd/pull-request"),
                (f"{SHIP}.md", 8, "error", f"follows names a commit message of another delivery: {other}"),
                (f"{RENAME}.md", 8, "error", f"every commit message in {COMMITS} names follows, so none applies first"),
            ],
        )

    def test_each_commit_but_the_last_names_its_paths(self):
        files = {
            f"{RENAME}.md": commit(),
            f"{COMMITS}/move-q7ma.md": commit(f"follows: {RENAME}\npaths: [src/a.ts, src/b.ts]\n"),
            f"{SHIP}.md": commit(f"follows: {COMMITS}/move-q7ma\npaths: [src/a.ts]\n"),
        }
        self.assertEqual(
            cross(files),
            [
                (f"{RENAME}.md", 2, "error", "paths is missing; each commit message except the last names the paths of its commit"),
                (f"{SHIP}.md", 9, "error", "paths is set on the last commit message, which commits the rest of the worktree"),
            ],
        )

    def test_a_path_belongs_to_one_commit(self):
        files = {
            f"{RENAME}.md": commit("paths: [src/a.ts]\n"),
            f"{COMMITS}/move-q7ma.md": commit(f"follows: {RENAME}\npaths:\n  - src/b.ts\n  - src/a.ts\n"),
            f"{SHIP}.md": commit(f"follows: {COMMITS}/move-q7ma\n"),
        }
        self.assertEqual(
            cross(files), [(f"{COMMITS}/move-q7ma.md", 11, "error", f"path src/a.ts is already in the commit of {RENAME}")]
        )

    def test_work_names_the_work_item_of_the_directory(self):
        self.assertEqual(
            cross({f"{SHIP}.md": commit(work="work/v-abcd")}),
            [(f"{SHIP}.md", 7, "error", "work must name work/w-abcd, the work item of its delivery directory: work/v-abcd")],
        )


class InlineCommentDecision(unittest.TestCase):
    PATH = "deliveries/w-abcd/comments/abcd.md"

    def comment(self, target: str) -> str:
        return S.doc(S.header("Workflow Inline Comment", "workflow/inline-comment/1", extra=f"label: decision\ndecision: {target}\n"))

    def test_decision_resolves_to_a_decision(self):
        self.assertEqual(cross({self.PATH: self.comment(OLD), f"{OLD}.md": S.decision()}), [])

    def test_decision_naming_another_type_is_reported(self):
        files = {self.PATH: self.comment("work/w-abcd"), "work/w-abcd.md": S.work()}
        self.assertEqual(
            cross(files), [(self.PATH, 8, "error", "decision does not resolve to a Workflow Decision: work/w-abcd")]
        )


class UnansweredQuestions(unittest.TestCase):
    def test_research_question_without_a_decision_is_no_finding(self):
        self.assertEqual(cross({"research/r-abcd.md": research()}), [])
        self.assertEqual(cross({"research/r-abcd.md": research(), f"{OLD}.md": S.decision(extra="answers: []\n")}), [])


class Footnotes(unittest.TestCase):
    def file(self, sources: str, body: str) -> dict[str, str]:
        return {"research/r-abcd.md": S.doc(S.header("Workflow Research", "workflow/research/1", extra=f"sources:\n{sources}"), body)}

    def test_cited_and_defined_source_passes(self):
        files = self.file("  - {resource: r, id: api}\n", "Claim.[^api]\n\n[^api]: Reference\n")
        self.assertEqual(cross(files), [])

    def test_footnote_without_source(self):
        files = self.file("  - {resource: r, id: api}\n", "Claim.[^api][^other]\n\n[^api]: R\n[^other]: R\n")
        self.assertEqual(
            cross(files),
            [
                ("research/r-abcd.md", 10, "error", "footnote [^other] matches no sources id"),
                ("research/r-abcd.md", 13, "error", "footnote [^other] matches no sources id"),
            ],
        )

    def test_footnote_without_definition(self):
        files = self.file("  - {resource: r, id: api}\n", "Claim.[^api]\n")
        self.assertEqual(cross(files), [("research/r-abcd.md", 10, "error", "footnote [^api] has no definition")])

    def test_source_never_cited(self):
        files = self.file("  - {resource: r}\n  - {resource: r, id: api}\n", "No claim.\n")
        self.assertEqual(cross(files), [("research/r-abcd.md", 9, "warning", "source api is never cited in the body")])

    def test_code_is_not_prose(self):
        files = self.file("  - {resource: r, id: api}\n", "Claim.[^api] `[^x]`\n\n```\n[^y]\n```\n\n[^api]: R\n")
        self.assertEqual(cross(files), [])

    def test_prose_lines_blank_fences_and_spans(self):
        self.assertEqual(pb.prose_lines("a `b` c\n~~~\nx\n~~~~\nd"), ("a     c", "", "", "", "d"))


class Locations(unittest.TestCase):
    def test_fixed_file_in_the_wrong_directory(self):
        self.assertEqual(located("work/plan.md", S.plan()), ["a Workflow Plan belongs at plan.md"])

    def test_fixed_file_with_the_wrong_name(self):
        self.assertEqual(located("plan2.md", S.plan()), ["a Workflow Plan belongs at plan.md"])

    def test_type_in_the_wrong_directory(self):
        self.assertEqual(located("research/w-abcd.md", S.work()), ["a Workflow Work Item belongs at work/"])

    def test_slug_suffix_name(self):
        rule = pb.SLUG_SUFFIX_RULE
        self.assertEqual(located("work/Bad-abcd.md", S.work()), [f"file name Bad-abcd.md does not match {rule}"])
        self.assertEqual(located("work/w-abc1.md", S.work()), [f"file name w-abc1.md does not match {rule}"])
        self.assertEqual(located(f"work/{'a' * 49}-abcd.md", S.work()), [f"file name {'a' * 49}-abcd.md does not match {rule}"])
        self.assertEqual(located(f"work/{'a' * 48}-abcd.md", S.work()), [])

    def test_log_name(self):
        self.assertEqual(located("log/2026-10-28-writing-plan-abcd.md", S.log_entry()), [])
        self.assertEqual(
            located("log/2026-02-30-writing-plan-abcd.md", S.log_entry()),
            ["file name 2026-02-30-writing-plan-abcd.md does not match <YYYY-MM-DD>-<skill>-<suffix>"],
        )

    def test_work_item_directory(self):
        notes = S.doc(S.header("Workflow Implementation Notes", "workflow/implementation-notes/1"))
        self.assertEqual(located("implementation/w-abcd/notes.md", notes), [])
        self.assertEqual(located("implementation/bad/notes.md", notes), [f"work item directory bad does not match {pb.SLUG_SUFFIX_RULE}"])
        self.assertEqual(
            located("implementation/w-abcd/other.md", notes),
            ["a Workflow Implementation Notes belongs at implementation/<work-id>/notes.md"],
        )

    def test_commit_message_name(self):
        message = S.doc(S.header("Workflow Commit Message", "workflow/commit-message/1"))
        self.assertEqual(located(f"{SHIP}.md", message), [])
        self.assertEqual(
            located("deliveries/w-abcd/commit-message.md", message),
            ["a Workflow Commit Message belongs at deliveries/<work-id>/commit-messages/"],
        )
        self.assertEqual(located(f"{COMMITS}/abcd.md", message), [f"file name abcd.md does not match {pb.SLUG_SUFFIX_RULE}"])

    def test_inline_comment_name(self):
        comment = S.doc(S.header("Workflow Inline Comment", "workflow/inline-comment/1"))
        self.assertEqual(located("deliveries/w-abcd/comments/abcd.md", comment), [])
        self.assertEqual(
            located("deliveries/w-abcd/comments/abc1.md", comment),
            ["file name abc1.md does not match <suffix>: 4 characters from a-z and 2-7"],
        )

    def test_removed_types_have_no_location(self):
        for kind, path in (
            ("Workflow Refinement Session", "refinement/2026-10-28-x/pack.md"),
            ("Workflow Outcome", "refinement/bad/outcomes/abcd.md"),
            ("Workflow Sync Operation", "operations/run/op.md"),
        ):
            with self.subTest(kind):
                self.assertEqual(located(path, S.doc(S.header(kind, "workflow/x/1"))), [])


if __name__ == "__main__":
    unittest.main()
