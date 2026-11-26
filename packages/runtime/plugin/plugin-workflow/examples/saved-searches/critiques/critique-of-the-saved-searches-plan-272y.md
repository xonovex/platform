---
type: Workflow Critique
schema: workflow/critique/1
title: Critique of the saved searches plan
description: Review of the draft plan, whose most serious finding is a success criterion that nothing can observe.
generated: {by: critiquing-plan/0.1.1, at: 2026-10-28T09:03:17Z}
plan: plan
lenses:
  - red-team
  - pre-mortem
blind: true
findings:
  - id: f1
    title: Success criterion cannot be observed
    severity: high
    confidence: confirmed
    pass: first
    review: confirmed
    section: "# Success criteria"
    failure_mode: "The only criterion reads \"Saved searches work for customers\", so a team can call the change done with no check that could fail."
    evidence: The sentence in the criteria section of the draft plan.
    direction: Name each result with the request or page that shows it.
  - id: f2
    title: No limit on saved searches
    severity: medium
    confidence: likely
    pass: first
    review: changed
    section: "# Scope"
    failure_mode: A script that saves searches in a loop fills the store for one customer and slows the account page for everyone.
    evidence: The scope lists saving and opening but says nothing about a maximum.
    direction: State a limit for each customer and the response when it is reached.
  - id: f3
    title: The storage item waits on an open decision
    severity: low
    confidence: confirmed
    pass: second
    section: "# Scope"
    failure_mode: "The first work item cannot start until `decisions/where-saved-searches-are-stored-anxr` is settled, and nothing in the plan schedules that."
    evidence: "`decisions/where-saved-searches-are-stored-anxr` has state open."
    direction: Settle the decision with the Accounts team before the plan is revised.
---

# First pass, blind

1. Success criterion cannot be observed
   - Severity: high
   - Confidence: confirmed
   - Section: `# Success criteria`
   - Failure mode: The only criterion reads "Saved searches work for customers", so a team can call the change done with no check that could fail.
   - Evidence: The sentence in the criteria section of the draft plan.
   - Direction: Name each result with the request or page that shows it.

2. No limit on saved searches
   - Severity: medium
   - Confidence: likely
   - Section: `# Scope`
   - Failure mode: A script that saves searches in a loop fills the store for one customer and slows the account page for everyone.
   - Evidence: The scope lists saving and opening but says nothing about a maximum.
   - Direction: State a limit for each customer and the response when it is reached.

# Second pass

## First-pass findings after context

1. Confirmed: Neither decision covers the criterion, so it needs a rewrite in the plan.
2. Changed: The limit belongs to the storage decision, which is still open, so the direction is to settle it there and then state it in the criteria. Severity stays medium.

## New findings

3. The storage item waits on an open decision
   - Severity: low
   - Confidence: confirmed
   - Section: `# Scope`
   - Failure mode: The first work item cannot start until `decisions/where-saved-searches-are-stored-anxr` is settled, and nothing in the plan schedules that.
   - Evidence: `decisions/where-saved-searches-are-stored-anxr` has state open.
   - Direction: Settle the decision with the Accounts team before the plan is revised.

# Could not check

- Nothing was left unchecked.
