# 0048 Journey Top

## Why

A reader sees the top of the map first, or the one screen a link leads to. Both have to look right for any app.

## Measurement

maps with a clear top that open at any screen

-

maps that apps build

## Requirements

1. Fits the app's name at the top
   1. GIVEN Owner has an app with a name of any length
      1. WHEN Owner runs `journey check`
         1. THEN the name takes one line in the bar
         2. THEN no line touches the title
      2. WHEN the name takes a second line
         1. THEN the check names it
      3. WHEN a line touches the title
         1. THEN the run names that line
      4. WHEN a window that grew leaves a line behind
         1. THEN the run names the window too
2. Opens a screen by its own address
   1. GIVEN Owner has a map whose last screen is far below the first
      1. WHEN a reader opens the address of that screen
         1. THEN the screen is in sight
      2. WHEN that address shows the map alone
         1. THEN `journey check` names the address
