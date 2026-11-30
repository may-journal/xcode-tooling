# 0010 Branded Frames

## Why

An app's store frames carry its own look: its colors, its type, its icon and its name. The capture reads the frames from a numbered Gherkin doc, so a doc the requirements check passes is a doc it can shoot.

## Measurement

frames composed with the app's brand

-

frames composed

## Requirements

1. Reads a Gherkin doc
   1. GIVEN Owner has a numbered Gherkin doc
      1. WHEN a capture runs `screenshots-frames.sh`
         1. THEN each frame takes its number from its requirement
         2. THEN a removed requirement is no frame
         3. THEN a second quoted result is no headline
         4. THEN a quote in another step is no headline
2. Reads the dash form
   1. GIVEN Owner has a doc in the dash form
      1. WHEN a capture runs `screenshots-frames.sh`
         1. THEN it names the same frames
3. Stops at a doc it can't shoot
   1. GIVEN Owner has a requirement doc
   2. GIVEN a capture runs `screenshots-frames.sh` over it
      1. WHEN the doc names no frame
         1. THEN it fails naming the doc
      2. WHEN one requirement names two frames
         1. THEN it fails naming that requirement
4. Fades the background
   1. GIVEN Owner has a brand with a glow color
      1. WHEN the compose tool runs
         1. THEN the image's top is the background color
         2. THEN its bottom is the glow color
5. Reads a color set
   1. GIVEN Owner has colors that name a color set in an asset catalog
      1. WHEN the compose tool runs
         1. THEN the background is the set's light color
         2. THEN the glow is the set's dark color
6. Draws the icon
   1. GIVEN Owner has a brand whose icon is a PNG image
      1. WHEN the compose tool runs
         1. THEN the icon shows above the headline
7. Draws an Icon Composer icon
   1. GIVEN Owner has a brand whose icon is a `.icon` document
      1. WHEN the compose tool runs
         1. THEN the icon tool draws that document
         2. THEN the drawn icon shows above the headline
8. Sets the brand's type
   1. GIVEN Owner has a brand whose headline names a type step
   2. GIVEN the compose tool runs over it
      1. WHEN the tokens hold that step
         1. THEN the headline is set in the step's font file
      2. WHEN the tokens lack that step
         1. THEN the tool fails naming the step
