# Choosing what gets a picture

## Contents

- The rule
- What can be shown
- The diagrams of the options
- Do not draw
- The choice line
- Worked example

## The rule

This skill shows choices. A picture answers one of three questions: what is settled, what can still be chosen, or what follows from the choices for the work and the packages. Anything else is shown better by a sentence.

## What can be shown

| Subject | Source | Show it when |
| --- | --- | --- |
| The options of one decision | `decision` | A reader must compare the options: their gains, costs, scores and the chosen one |
| The settled flow | `model`, kind `calls` | Something is settled: the flow as it will be, with settled nodes only |
| The packages | `model`, kind `package-dependencies` | The change adds, removes or moves a package, or changes which package uses which |
| The order of the work | `work` | The change has more than one work item |
| The checks of the work | `checks` | A work item has a verdict, or the reader asks what is proven |
| A system model | Structurizr | Several views need the same elements, and keeping them in step by hand would drift |

The current flow, when the options only make sense against it, is a state of a node (`current`) in the settled flow or in the diagram of an option, not a separate picture.

## The diagrams of the options

The `decision` source always gives the options as text and as a table of their scores. Add a diagram for each option only when the options change the topology: who calls whom, who owns a step, which package uses which. Then every option gets a diagram of the same kind with the same nodes, so the arrows are the difference.

## Do not draw

- A diagram for each option when the options differ in a payload shape, a field list, a data format, a gate or a rollout rule. The table of the options and a table of the fields show it.
- A diagram for each option when all options sit inside one component.
- Anything that restates a table the plan already holds.

When asked for one of these, say in one line why the table is better and offer the picture of the topology it sits in, if there is one.

## The choice line

The reply lists every decision once, and the work, the checks and the packages once each, before any drawing:

- `<decision title>`: the options with a diagram for each, because the options move the call from the app to the service.
- `<decision title>`: the options as a table, no diagrams: a payload shape.
- `<decision title>`: settled, shown in the settled flow.
- The work: its order, because the change has five work items.
- The packages: no picture, the change adds none.

## Worked example

A change moves reminders from a nightly job to an event-driven sender. Three decisions:

1. Who triggers the reminder: the booking service on a state change, or a scheduler reading the booking store. The options change who calls whom: the options with a diagram for each.
2. Which fields the reminder message carries. A payload shape: the options as a table, no diagrams.
3. Whether the sender is switched on per market or everywhere. A gate: the options as a table, no diagrams.

The decision on the transport is settled (a message queue), so the settled flow shows the booking service, the queue and the sender, and nothing about the two options of decision 1.
