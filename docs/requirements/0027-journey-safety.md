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
