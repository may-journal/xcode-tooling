# 0020 HTML Reader

## Why

A check judges a page as a reader gets it, so it reads HTML the way a browser does. Go templates split one page over many files, and a rule about the page needs them back together.

## Measurement

pages judged whole

-

pages in the repo

## Requirements

1. Reads a page as a browser does
   1. GIVEN Owner has a page whose tags never close
      1. WHEN a check reads the page
         1. THEN it finds the elements a browser finds
2. Reads the actions of a template
   1. GIVEN Owner has a template with actions inside its tags
      1. WHEN a check reads the template
         1. THEN each attribute is known to be there always or only sometimes
         2. THEN an action written with no space reads the same
         3. THEN an action that only sets a variable shows nothing
3. Puts each partial in its place
   1. GIVEN Owner has a layout that several files fill
      1. WHEN a check reads the layout
         1. THEN it judges one whole page for each of those files
4. Keeps two branches apart
   1. GIVEN Owner has a template whose `if` has an `else`
      1. WHEN a check reads the template
         1. THEN what the two hold never counts as one page
         2. THEN what a `range` holds counts as repeated
5. Knows what a screen reader says
   1. GIVEN Owner has a page with form fields
      1. WHEN a check asks for the name of one
         1. THEN it is the name a screen reader would read out
