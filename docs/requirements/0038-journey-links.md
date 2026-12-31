# 0038 Journey Links

## Why

Anyone can build the map of any release, not only where the tests ran. So each kept picture has a note of its links, and nobody keeps a list of them.

## Measurement

links on a map from a fresh clone

-

links on the map where the tests ran

## Requirements

1. Keeps the links of a screen in its picture
   1. GIVEN Owner has an app with the pictures of an earlier build
      1. WHEN a fresh clone of the app runs `journey build`
         1. THEN its map is the one built where the tests ran
      2. WHEN only the links of a screen differ
         1. THEN its picture keeps its pixels under a new note
      3. WHEN a picture has no links or old ones
         1. THEN the map still shows it
         2. THEN the build names it
