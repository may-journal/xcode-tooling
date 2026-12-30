### 2026.12.30.0900

> Two HTML checks no longer fail a page that does nothing wrong.

- Fix: `html-native-elements` passes a `div` or `span` with `tabindex="-1"`, which only lets a script move focus there.
- Fix: `html-no-script-needed` passes a script with `async`, since the page goes on while it loads.
- Feat: `html-native-elements` also fails a `div` or `span` with an `onclick` attribute.
- Test: requirement 0022 covers a dialog that takes focus, an `async` script and an import map.
