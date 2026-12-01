# Choosing what gets a picture

## Contents

- The rule
- What can be shown
- An explanation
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

## An explanation

A request to explain the plan, or to walk through it, gets two text pictures before any prose, and then one table:

1. The order of the work: the `work` source.
2. The packages in their layers: a model file of kind `package-dependencies` with `layers`.
3. The table, with one row for each package that is new, changed, removed or not made, and a few words on it. A package that is not made is one that the scope excludes or that a settled decision did not choose, so no picture holds it.

When the script cannot run, the model files and the commands that draw them open the reply in the place of the pictures, with one line on why, and the table and the prose follow. Leave out a picture that has nothing to show, such as the order of one work item, and say so in one line. An explanation needs `plan.md` and no decision file. A request to draw the diagrams of a change is not an explanation and keeps the precondition of the skill.

An explanation changes nothing in the repository: the model file goes to a scratch directory outside it and no log entry is written. Offer an image.

## The diagrams of the options

The `decision` source always gives the options as text and as a table of their scores. Add a diagram for each option only when the options change the topology: who calls whom, who owns a step, which package uses which. Then every option gets a diagram of the same kind with the same nodes, so the arrows are the difference.

## Do not draw

- A diagram for each option when the options differ in a payload shape, a field list, a data format, a gate or a rollout rule. The table of the options and a table of the fields show it.
- A diagram for each option when all options sit inside one component.
- Anything that restates a table the plan already holds.

When asked for one of these, say in one line why the table is better and offer the picture of the topology it sits in, if there is one.

## The choice line

The reply lists every decision once, and the work, the checks and the packages once each, before any drawing. An explanation has no choice lines, because its pictures come first:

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
