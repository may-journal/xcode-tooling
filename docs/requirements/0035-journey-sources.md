# 0035 Journey Sources

## Why

The requirement docs and the tests are the map's config. Nobody types a second one, so the map changes when they do.

## Measurement

words, links and devices the map reads from the app

-

words, links and devices on the map

## Requirements

1. Takes its words from the requirement docs
   1. GIVEN Owner has an app whose tests took a picture of each moment
      1. WHEN the app runs `journey build`
         1. THEN a screen's title is its requirement's name
         2. THEN what to tap is the WHEN
         3. THEN what the screen says is the THEN
         4. THEN each doc is a part of the map under its Why
      2. WHEN Owner changes a doc
         1. THEN the next map has the new words
2. Links what one test tapped
   1. GIVEN Owner has a test that took two pictures
      1. WHEN the app runs `journey build`
         1. THEN the first picture leads to the second
         2. THEN two moments of one WHEN differ by what the test tapped
3. Links requirements by the journey diagram
   1. GIVEN Owner has a journey diagram whose nodes name their requirements
      1. WHEN an arrow joins two nodes
         1. THEN the first picture of one leads to the other
         2. THEN no way leads back where the breadcrumbs do
      2. WHEN a node between them has no picture
         1. THEN the arrows go through it
4. Follows the order of the journey diagram
   1. GIVEN Owner has a journey diagram whose order is not that of the numbers
      1. WHEN the app runs `journey build`
         1. THEN each part stands where the diagram first names its doc
         2. THEN the screens in a part follow the diagram too
         3. THEN a doc the diagram never names is the last part
      2. WHEN no line leads to a doc
         1. THEN its part keeps its place
5. Carries the app's own name
   1. GIVEN Owner has an app with no `project.yml`
      1. WHEN the target has a display name in its settings or in an `Info.plist`
         1. THEN the map has that name
      2. WHEN no name is typed there
         1. THEN the map has the scheme's name
