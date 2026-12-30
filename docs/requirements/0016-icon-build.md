# 0016 Icon Build

## Why

An app's owner builds the app icon with one released command, so no app keeps its own icon script. The layer files set the stacking order and the groups, and a bad layer names itself.

## Measurement

icon builds whose manifest matches the layer files

-

icon builds an app runs

## Requirements

1. Stacks layers by file number
   1. GIVEN Owner has an icon bundle with SVG layers `2-back.svg` plus `10-front.svg`
      1. WHEN the app runs `icon.sh` on the bundle
         1. THEN `icon.json` lists the top layer first
         2. THEN the layers stack back to front by file number
2. Groups layers and names a bad one
   1. GIVEN Owner runs `icon.sh` on an icon bundle with two SVG layers
      1. WHEN both layers name one `group:`
         1. THEN both layers share one group
      2. WHEN one layer is broken
         1. THEN the run fails naming that layer's file
3. Repeats its recorded results
   1. GIVEN Owner has icon bundles with a recorded result each
      1. WHEN Owner runs `build_icon.sh` on every bundle
         1. THEN each run leaves the recorded files
         2. THEN each run gives the recorded messages
