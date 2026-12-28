### 2026.12.28.0923

> An app's owner gets the Mac's store frames from the same run as the iPhone's.

- Feat: a size with `"platform": "mac"` runs the Mac app's own test and shoots its window, behind every other window.
- Feat: a size's `scheme`, `test` and `bundle` win over the config's, and its `skip` leaves out frames by number.
- Feat: a Mac window has no bezel, whatever the brand sets.
- Feat: a Mac that refuses to picture a window stops the run and names Screen Recording.
- Test: requirement 0017 proves the window, the skipped frame, the bare window and the refusal.
