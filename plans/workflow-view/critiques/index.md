# Critiques

* [Viewer plan, round two](viewer-plan-round-two-terg.md) - Independent red-team, pre-mortem and falsify review of the revised viewer plan; the most serious findings are that neither schema checker supports the if/then rules the required keys need, that the parity criterion asks for equality where the library reports a subset, and that no integration test runs in CI.
* [Viewer plan, round one](viewer-plan-round-one-phue.md) - Independent red-team, pre-mortem and falsify review of the viewer plan; the most serious findings are that a tree check writes git objects and that the change's own bundle fails the keys it introduces.
