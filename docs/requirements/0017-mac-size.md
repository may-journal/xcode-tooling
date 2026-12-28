# 0017 Mac Size

## Why

An app's owner gets the Mac's store frames from the same run as the iPhone's. A Mac has no simulator, so the run shoots the app's own window.

## Measurement

Mac sizes captured by the tool

-

Mac sizes on a store page

## Requirements

1. Shoots the Mac app's window
   1. GIVEN Owner has an app whose only size is a Mac
      1. WHEN Owner runs a Mac capture
         1. THEN it holds a picture of the window the Mac test names
         2. THEN no simulator is made
2. Leaves out a frame
   1. GIVEN Owner has a size that skips one frame
      1. WHEN the frames of that size are composed
         1. THEN its folder holds every other frame
3. Draws a window with no bezel
   1. GIVEN Owner has a brand with a bezel
      1. WHEN the frame of a Mac size is composed
         1. THEN no bezel goes around its window
4. Says what a refusal needs
   1. GIVEN Owner has a Mac that lets no app picture a window
      1. WHEN Owner runs a refused capture
         1. THEN it stops at the first try naming Screen Recording
