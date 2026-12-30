# 0027 Journey Safety

## Why

A mistake in a journey should stop the run with its name. It should never reach a reader as a lost page or a broken picture.

## Measurement

mistakes a run names

-

mistakes a reader finds

## Requirements

1. Names each name that leads nowhere
   1. GIVEN Owner has an app whose config has a wrong name or key
      1. WHEN the app runs `journey.sh`
         1. THEN the run stops naming it
         2. THEN the pages stay as they were
2. Draws only the branches a screen lists
   1. GIVEN Owner has a screen whose branches another screen replaces
      1. WHEN the map is built for that device
         1. THEN the screen has no branch
3. Writes the same pages from any path to the config
   1. GIVEN Owner has an app with its pages
      1. WHEN `JOURNEY_CONFIG` is a whole path
         1. THEN every page stays the same
4. Stops on captures that are not there
   1. GIVEN Owner has an app with its pictures
      1. WHEN `JOURNEY_CAPTURES` names a folder with no device in it
         1. THEN the run stops naming the folder
5. Stops without the tools it needs
   1. GIVEN Owner has a Mac whose Go or Node is too old
      1. WHEN the app runs `journey.sh`
         1. THEN the run stops naming the version it needs
6. Ends its browser whatever happens
   1. GIVEN Owner has a map that never answers
      1. WHEN `journey-check.sh` runs out of time or is stopped
         1. THEN its browser ends
         2. THEN the browser's folder is gone
