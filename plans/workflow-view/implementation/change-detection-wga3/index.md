# Implementation notes

* [Notes for the change detection port](notes.md) - agent-cli learns of bundle changes through a port with a watching adapter on fsnotify, a polling adapter that takes over when watching fails and polling only on Windows, in commit 9e8d933d.
