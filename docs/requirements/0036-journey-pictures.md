# 0036 Journey Pictures

## Why

Git shows a picture only when its screen changed, and the map shows what no test has pictured yet. Nothing else about the map is in git.

## Measurement

pictures in git that no test or screen changed

-

pictures in git

## Requirements

1. Shows a requirement with no picture as an empty frame
   1. GIVEN Owner has a requirement that no test took a picture of
      1. WHEN Owner opens the map
         1. THEN its frame is empty
         2. THEN no line leads to it unless an arrow does
2. Stops on a config that is checked in
   1. GIVEN Owner has an app in git
      1. WHEN git holds a config for the map
         1. THEN the run stops naming that file
      2. WHEN the app runs `journey build` twice
         1. THEN git sees no change
3. Replaces a picture only when its screen changed
   1. GIVEN Owner has an app with the pictures of an earlier build
      1. WHEN a few pixels of a capture differ
         1. THEN the picture keeps its bytes
      2. WHEN a word of the screen differs
         1. THEN the picture is the new one
      3. WHEN a moment is gone from the tests
         1. THEN its picture is gone too
      4. WHEN there is no capture run
         1. THEN the map shows the pictures the app has
