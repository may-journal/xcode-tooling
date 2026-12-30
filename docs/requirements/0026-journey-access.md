# 0026 Journey Access

## Why

Some readers have no script, no mouse, a small window or a sheet of paper. Each of them gets the whole map.

## Measurement

ways to read the map that the check tries

-

ways readers have

## Requirements

1. Reads without script
   1. GIVEN Owner has a map whose script never runs
      1. WHEN a reader opens a screen
         1. THEN its way back is in sight
         2. THEN the keyboard never stops on what the screen covers
      2. WHEN the map is one page
         1. THEN every picture is there
         2. THEN the page holds each picture once
2. Works by keyboard alone
   1. GIVEN Owner has a map on two devices
      1. WHEN a reader uses the link that skips the bar
         1. THEN the device stays the same
      2. WHEN a reader steps back through the map
         1. THEN no stop is under the bar
      3. WHEN a reader opens the address of a part
         1. THEN the title of that part is in sight
3. Opens a map of any shape
   1. GIVEN Owner has an app whose first screen leads to every other one
      1. WHEN Owner runs `journey check`
         1. THEN it finds no fault
4. Fits a small window
   1. GIVEN Owner has a map in a window 320 pixels wide
      1. WHEN a reader opens each screen
         1. THEN none of them scrolls sideways
         2. THEN no words run out of their place
      2. WHEN a reader opens the list of what has no picture
         1. THEN it fits as well
5. Prints every screen
   1. GIVEN Owner has a map nobody has scrolled yet
      1. WHEN a reader prints it
         1. THEN each screen is on paper
6. Fits a doc of any length
   1. GIVEN Owner has a doc with more screens than a row holds
      1. WHEN a reader opens its part of the map
         1. THEN the rest start a row under it
         2. THEN no words cover others
