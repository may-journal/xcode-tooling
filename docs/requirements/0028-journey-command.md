# 0028 Journey Command

## Why

An app needs one command for its map, with no copy of its source and no script of its own. A wrong word should say so at once.

## Measurement

runs that say what to fix

-

runs that go wrong

## Requirements

1. Tells what it can do
   1. GIVEN Owner has the compiled command without its source
      1. WHEN Owner runs `journey help`
         1. THEN it lists each command with its flags
         2. THEN it names each file the map comes from
      2. WHEN Owner names no command
         1. THEN the run stops with the same list
2. Stops on a wrong word
   1. GIVEN Owner has the compiled command without its source
      1. WHEN Owner gives it a word it does not know
         1. THEN the run stops naming that word
      2. WHEN Owner gives it a wrong flag
         1. THEN the run stops naming that flag
3. Leaves nothing behind when it is stopped
   1. GIVEN Owner has the compiled command plus an app with its pictures
      1. WHEN Owner stops `journey check` partway
         1. THEN its browser ends
         2. THEN its folder is gone
         3. THEN the run says what stopped it
4. Opens the map in the browser
   1. GIVEN Owner has an app with its captures
      1. WHEN Owner runs the one command that the README gives
         1. THEN the browser opens the map it has just built
      2. WHEN a fault stops the build
         1. THEN no browser opens
      3. WHEN the page does not open
         1. THEN the run stops naming the page
