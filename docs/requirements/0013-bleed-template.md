# 0013 Bleed Template

## Why

A store set reads as one brand in a search row. Its frames take turns with their colors, mark one word of each headline and end on a caret. A wide device runs off the bottom edge, and the headline stays readable at the 120 px a search result shows.

## Measurement

bleed frames whose capitals pass the thumbnail floor

-

bleed frames composed

## Requirements

1. Bleeds the device
   1. GIVEN Owner has a brand with the bleed layout
   2. GIVEN a bezel
      1. WHEN the bleed frame is composed
         1. THEN the headline sits at the left margin above the device
         2. THEN the bezel spans about 84% of the width
         3. THEN the bezel runs off the bottom edge
2. Takes turns with colors
   1. GIVEN Owner has a rhythm of two backgrounds
   2. GIVEN three frames
      1. WHEN the set is composed
         1. THEN the odd frames take the first background
         2. THEN the even frame takes the second
         3. THEN a turn with its own ink draws the name
3. Marks a keyword
   1. GIVEN Owner has a keyword color
   2. GIVEN a keyword for one frame
      1. WHEN its headline holds the keyword
         1. THEN the keyword shows after the ink
      2. WHEN its headline lacks the keyword
         1. THEN the tool fails naming the keyword
      3. WHEN the keyword names no frame
         1. THEN the tool fails naming it
4. Ends on a caret
   1. GIVEN Owner has a caret color
      1. WHEN the headline is drawn
         1. THEN a block of that color follows the last word
5. Heads the first frame
   1. GIVEN Owner has a slugline
   2. GIVEN a name
   3. GIVEN two frames
      1. WHEN the set is composed
         1. THEN the first frame shows the slugline above
         2. THEN the second shows only its headline
         3. THEN every word is drawn as written
6. Reads as a thumbnail
   1. GIVEN Owner has a bleed size
      1. WHEN the frame is shrunk to 120 px wide
         1. THEN its capitals stay 2.5% of its height
      2. WHEN a headline needs smaller type than that
         1. THEN the tool fails naming the headline
7. Takes three lines only when needed
   1. GIVEN Owner has a keyword for each frame
   2. GIVEN one headline that fits two lines
   3. GIVEN another that needs three
      1. WHEN the set is composed
         1. THEN each takes the fewest lines that fit
         2. THEN no keyword breaks across lines
