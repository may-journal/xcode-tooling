# 0027 Journey Safety

## Why

A mistake in a journey should stop the run with its name. It should never reach a reader as a lost page or a broken picture.

## Measurement

mistakes a run names

-

mistakes a reader finds

## Requirements

1. Names each name that leads nowhere
   1. GIVEN Owner has an app whose docs or captures have a wrong name
      1. WHEN the app runs `journey build`
         1. THEN the run stops naming it
         2. THEN it writes no map
2. Removed in 2026.12.30.1900: no config lists branches.
3. Removed in 2026.12.30.1900: there is no config to name.
4. Stops on captures that are not there
   1. GIVEN Owner has an app with its pictures
      1. WHEN `-captures` names a folder with no capture run in it
         1. THEN the run stops naming the folder
5. Stops without the Node it needs
   1. GIVEN Owner has a Mac whose Node is too old
      1. WHEN the app runs `journey build`
         1. THEN the run stops naming the version it needs
6. Ends its browser whatever happens
   1. GIVEN Owner has a map that never answers
      1. WHEN the check runs out of time or is stopped
         1. THEN its browser ends
         2. THEN the browser's folder is gone
      2. WHEN its browser crashes as it starts or later
         1. THEN the check stops at once
         2. THEN the folder of that browser is gone
7. Stops without the files it reads
   1. GIVEN Owner has an app that lacks its docs or its capture config
      1. WHEN the app runs `journey build`
         1. THEN the run stops naming what is missing
