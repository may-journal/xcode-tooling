### 2026.12.05.1200

> An app lists its store frames and headlines in its screenshots config, with no requirement doc.

- Feat: `"frames": [{"number", "name", "headline"}]` in `fastlane/screenshots.json` names each store frame.
- Feat: `screenshots-frames.sh` takes the config path, prints the same lines as before and exits 78 on a bad entry.
- Feat: `requirement` is optional, and a config with no `frames` key still reads the doc it names.
- Test: requirement 0014 proves the config, its precedence, the doc fallback and each bad entry.
- Fix: a frame headline with a comma or a carriage return fails the config, as the README says.
