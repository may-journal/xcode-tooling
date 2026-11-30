# 0011 Frame Layout

## Why

An app's store frames read as one set. Their colors and type come from the brand's own tokens. Every frame of a size puts its headline and its device in the same place.

## Measurement

sizes whose frames share one device position

-

sizes composed with a brand

## Requirements

1. Reads a token color
   1. GIVEN Owner has colors that name tokens
      1. WHEN the frame is composed
         1. THEN the background is the token's light value
         2. THEN the glow is the token's dark value
2. Names a missing token
   1. GIVEN Owner has a color whose token is missing
      1. WHEN the frame is composed
         1. THEN it fails naming the token
3. Sets the icon on a tile
   1. GIVEN Owner has an icon on a tile color
      1. WHEN the frame is composed
         1. THEN the icon shows
         2. THEN the tile color shows around it
4. Frames the screen in a bezel
   1. GIVEN Owner has a brand with a bezel color
      1. WHEN the frame is composed
         1. THEN the bezel starts under the headline
         2. THEN the bezel ends one margin above the bottom
5. Lines up a set
   1. GIVEN Owner has two frames of one size
   2. GIVEN one headline is short
   3. GIVEN the other headline needs two lines
      1. WHEN the frame is composed
         1. THEN both devices start at the same row
         2. THEN the long headline ends a line lower
6. Stops at a headline too long
   1. GIVEN Owner has a headline that two lines can't hold
      1. WHEN the frame is composed
         1. THEN it fails naming the headline
         2. THEN it names the size
7. Draws only the words it is given
   1. GIVEN Owner has a brand with a name
   2. GIVEN a headline that needs two lines
      1. WHEN the frame is composed
         1. THEN it draws the name as written
         2. THEN it draws the headline as written
         3. THEN it draws no other word
8. Sets type from a step
   1. GIVEN Owner has a brand whose headline names a type step
   2. GIVEN the frame is composed from it
      1. WHEN the tokens hold that step
         1. THEN the headline is set in the step's font file
      2. WHEN the tokens lack that step
         1. THEN the tool fails naming the step
