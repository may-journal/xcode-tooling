# 0030 Release Captures

## Why

An app's owner picks what a release shows in one file, and each picture comes from the test that proves it. Nothing goes to the App Store that no test reached.

## Measurement

store pictures taken from the test of the requirement they show

-

store pictures of a release

## Requirements

1. Runs the tests a release names
   1. GIVEN Owner has a release file that shows some of the app's requirements on the website
      1. WHEN Owner runs `capture release` over it
         1. THEN only those tests run
         2. THEN light plus dark have a folder each with every device in it
         3. THEN the list holds the moments the file names alone
2. Frames the store's pictures
   1. GIVEN Owner has a release file with one feature for the store plus one for the website
      1. WHEN Owner runs `capture release` over it
         1. THEN a JPG for each device is beside the file with the store's feature under its headline
         2. THEN no captured screen is a file that git would add
3. Changes only what changed
   1. GIVEN Owner has the framed pictures of an earlier run
   2. GIVEN a release file that has since lost a feature
      1. WHEN Owner runs `capture release` over it
         1. THEN a picture that shows the same keeps its bytes
         2. THEN the dropped feature's picture is gone
         3. THEN no picture is left of a device the config lost
4. Stops when a picture never arrives
   1. GIVEN Owner has a feature whose test leaves no picture
      1. WHEN Owner runs `capture release` over it
         1. THEN it fails naming the requirement with its device
         2. THEN it frames nothing
5. Names every fault first
   1. GIVEN Owner has a release file with a requirement no test proves or a feature with a part missing
      1. WHEN Owner runs `capture release` over it
         1. THEN it exits 78 naming each fault
         2. THEN it makes no simulator
6. Trusts a white screen that a test named
   1. GIVEN Owner has a screen that is almost all white
      1. WHEN its frame is composed
         1. THEN a picture named by its requirement is framed
         2. THEN a picture named by a number is refused as blank
