# 0029 Named Captures

## Why

An app's owner gets a picture of each moment that a requirement test names, as a byproduct of running the tests. A map of the app or a website reads them, so none needs a headline.

## Measurement

moments a test names that have a picture on each device

-

moments a test names

## Requirements

1. Takes every moment a test names
   1. GIVEN Owner has an app whose tests name moments on a phone plus a Mac
      1. WHEN Owner runs `capture all`
         1. THEN each device has a folder with a picture plus its places by requirement
         2. THEN the list names the commit of each picture
         3. THEN git ignores every picture as well as every raw one
2. Finds the tests by itself
   1. GIVEN Owner has tests that name a moment through a function or under another name for their suite
      1. WHEN Owner runs `capture all`
         1. THEN each of them runs
         2. THEN no other test runs
3. Takes a bare screen
   1. GIVEN Owner has an app whose config lists no frames
   2. GIVEN a screen that is almost all white
      1. WHEN Owner runs `capture all`
         1. THEN the picture is the screen as it was
4. Cuts a picture to the window
   1. GIVEN Owner has a device whose app fills one corner of the screen
      1. WHEN Owner runs `capture all`
         1. THEN the picture holds that corner alone
         2. THEN each place is a share of that corner
5. Keeps what arrived
   1. GIVEN Owner has a test that fails after another took its picture
      1. WHEN Owner runs `capture all`
         1. THEN the run fails naming what no device has
         2. THEN the picture that arrived is in its folder
         3. THEN the list names what each device is missing
6. Stops on a wrong word
   1. GIVEN Owner has the compiled command without its source
      1. WHEN Owner gives it a word or a folder it cannot use
         1. THEN the run stops naming it
7. Waits for a free simulator
   1. GIVEN Owner has a booted simulator
      1. WHEN Owner runs `capture all`
         1. THEN it exits 75 with the last run's pictures in place
