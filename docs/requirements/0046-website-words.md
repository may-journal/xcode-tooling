# 0046 Website Words

## Why

A release file can hold words that only the website shows. An app's owner can fix one of them at any time. The App Store shows nothing new then, so it gets nothing.

## Measurement

merges of website words alone that send nothing with a run that passes

-

merges of website words alone

## Requirements

1. Ships nothing for website words
   1. GIVEN Owner has a release with new words for the website
      1. WHEN Owner merges them at any stage of App Review
         1. THEN the run passes
         2. THEN it sends nothing
         3. THEN it names the state of a version that is not out
      2. WHEN Owner runs `ship` by hand to finish an open version
         1. THEN the newest store words go to review with their own build
2. Stops for what the App Store shows
   1. GIVEN Owner has a release in review with new words for the website
      1. WHEN a feature or its headline or its picture changes with them
         1. THEN the run fails with the commit that changed it
3. Ships nothing for an older release
   1. GIVEN Owner has a newer release that no run has sent
      1. WHEN Owner merges a change of the older one's file
         1. THEN App Store Connect gets nothing
