### 2026.12.30.1230

> An app's pictures come from the tests that prove its features, for the App Store, a website or a map of the app.

- Feat: `capture all` runs every requirement test that names a moment, on each device, and lists each picture with its commit.
- Feat: `capture release` runs only the tests a release file names, light and dark, and saves the framed store pictures as JPG.
- Feat: a run finds the tests in the app's Swift files, and names each requirement whose picture never arrived.
- Feat: `screenshots.sh` can run several tests, light or dark, with no frames, and numbered frames work as before.
- Fix: a mostly white screen that a test named is framed, where it was refused as blank.
