# 0012 Fill Layout

## Why

A wide store frame gives its device nearly all the room, so the app reads large on a store card. The lockup and headline share one slim row above it.

## Measurement

fill frames whose device spans most of the width

-

fill frames composed

## Requirements

1. Fills a wide frame
   1. GIVEN Owner has a wide size with the fill layout
   2. GIVEN a brand with a name
   3. GIVEN a bezel
      1. WHEN the wide frame is composed
         1. THEN the name sits on the headline's row
         2. THEN the row starts at the bezel's left edge
         3. THEN the bezel ends one margin above the bottom
         4. THEN the bezel spans most of the width
