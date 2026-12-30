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
3. Puts the window in a laptop
   1. GIVEN Owner has a brand with a bezel
      1. WHEN the frame of a Mac size is composed
         1. THEN the window is whole inside a lid
         2. THEN a wider base is under the lid
4. Says what a refusal needs
   1. GIVEN Owner has a Mac that lets no app picture a window
      1. WHEN Owner runs a refused capture
         1. THEN it stops at the first try naming Screen Recording
5. Draws the same frame each time
   1. GIVEN Owner has the captures of one run
      1. WHEN they are composed twice
         1. THEN both sets hold the same bytes
6. Waits for the window to hold still
   1. GIVEN Owner has an app whose photos load for a while
      1. WHEN Owner runs a Mac capture
         1. THEN the picture kept is one of three alike in a row
7. Waits for another checkout's tests
   1. GIVEN Owner has a Mac app whose tests hold its lock file
      1. WHEN a capture tests that app
         1. THEN no other holder of the lock runs meanwhile
      2. WHEN another checkout holds the lock for too long
         1. THEN the run fails naming the lock
