# 0023 CSS Structure

## Why

Rules that win by weight or by accident are hard to change. A commit fails where a rule breaks the order that a person can read.

## Measurement

stylesheets whose rules pass every check

-

stylesheets in the repo

## Requirements

1. Reads values as a browser does
   1. GIVEN Owner has a stylesheet with comments beside template actions
      1. WHEN a check reads the stylesheet
         1. THEN it finds the declarations a browser finds
2. Reads nested rules
   1. GIVEN Owner has a rule nested in another
      1. WHEN a check asks for its selectors
         1. THEN each one is spelled out in full
         2. THEN each one has the weight a browser gives it
         3. THEN `:is()` stands for each selector it holds
3. Knows the line
   1. GIVEN Owner has a stylesheet with values over several lines
      1. WHEN a check reads the stylesheet
         1. THEN each declaration has the line it starts on
4. Refuses a broken block
   1. GIVEN Owner has a stylesheet with a block that never closes
      1. WHEN a check reads the stylesheet
         1. THEN the check fails at the line that opens the block
5. Keeps `!important` out
   1. GIVEN Owner has a stylesheet with an `!important` value
      1. WHEN a commit runs `css-no-important`
         1. THEN the commit fails at that line
6. Keeps IDs out of selectors
   1. GIVEN Owner has a stylesheet with a selector that uses an ID
      1. WHEN a commit runs `css-no-id-selectors`
         1. THEN the commit fails at that line
7. Puts every rule in an ordered layer
   1. GIVEN Owner has a stylesheet with a rule outside every `@layer`
      1. WHEN a commit runs `css-cascade-layers`
         1. THEN the commit fails at the first such rule
         2. THEN layers without one declared order fail too
         3. THEN a page in a folder of its own keeps its own order
8. Keeps files short
   1. GIVEN Owner has a stylesheet of over 200 lines
      1. WHEN a commit runs `css-short-files`
         1. THEN the commit fails with the number of lines
         2. THEN a second component in one file fails too
         3. THEN a state of the page is no component
