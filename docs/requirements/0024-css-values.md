# 0024 CSS Values

## Why

A page suits each reader when its values follow a token, the text or the reader's own settings. A commit that types one in place fails before anyone reviews it.

## Measurement

stylesheets whose values pass every check

-

stylesheets in the repo

## Requirements

1. Takes colors from tokens
   1. GIVEN Owner has a stylesheet with a color typed in a rule
      1. WHEN a commit runs `css-color-tokens`
         1. THEN the commit fails at that line
2. Takes levels from tokens
   1. GIVEN Owner has a stylesheet with a `z-index` of 9999
      1. WHEN a commit runs `css-layer-tokens`
         1. THEN the commit fails at that line
3. Lets text grow
   1. GIVEN Owner has a stylesheet with a font size in `px`
      1. WHEN a commit runs `css-type-units`
         1. THEN the commit fails at that line
4. Keeps focus in sight
   1. GIVEN Owner has a stylesheet that removes the outline from a button
      1. WHEN a commit runs `css-focus-outline`
         1. THEN the commit fails unless a focus rule that wins draws something visible
         2. THEN a focus rule for a list in `:is()` counts for each selector in it
         3. THEN a parent that shows the focus of a field counts too
         4. THEN a ring that only some screens draw does not count
5. Stops motion on request
   1. GIVEN Owner has a stylesheet with motion that nothing turns off
      1. WHEN a commit runs `css-motion`
         1. THEN the commit fails at that line
         2. THEN a broader reduce rule that wins lets it pass
         3. THEN a transition of a fade alone passes
6. Follows the direction of the text
   1. GIVEN Owner has a stylesheet with a left margin
      1. WHEN a commit runs `css-logical-properties`
         1. THEN the commit fails with the logical name to use
         2. THEN a `text-align` of left fails too
