### 2026.11.30.1600

> An app's store frames are captured from its Gherkin requirement doc again, and can carry its brand.

- Fix: the capture reads frames from the numbered Gherkin form, which no capture could read since the docs moved to it.
- Feat: `screenshots-frames.sh` prints a doc's frames for any capture, and stops at a requirement that names two.
- Feat: a `brand` in the config adds the app's icon, name, type design, ink and a background that fades.
- Feat: a color can name a color set in the app's asset catalog, so no config copies a palette value.
- Test: requirement 0010 proves both doc forms and each part of the brand.
