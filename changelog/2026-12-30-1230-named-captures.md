### 2026.12.30.1230

> An app's pictures come from the tests that prove its features, for the App Store, a website or a map of the app.

- Feat: `capture all` runs every requirement test that names a moment, on each device, and names any that none of them ran.
- Feat: `capture release` runs only the tests a release file names, light and dark, and saves the framed store pictures as JPG.
- Feat: a moment that a passing test never reached on one device is listed as absent at the end of the run.
- Fix: a mostly white screen that a test named is framed, where it was refused as blank.
- Fix: a capture on a busy machine no longer waits minutes for a timer that missed its signal to stop.
