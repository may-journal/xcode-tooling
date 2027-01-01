### 2027.01.01.2030

> The journey map carries the app's own name when the app has no `project.yml`.

- Fix: the map's title comes from the display name in the Xcode project, or in the `Info.plist` its target names.
- Fix: a test target never names the map, since the name comes from the target with the bundle ID in the config.
- Fix: the scheme names the map when the project has no name, or one that Xcode fills in such as `$(PRODUCT_NAME)`.
