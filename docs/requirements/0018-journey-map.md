# 0018 Journey Map

## Why

Anyone can click through an app's real screens and see what to tap for the next one. Each app keeps only its pictures and its words, so one design serves them all.

## Measurement

screens on an app's map

-

screens the app has

## Requirements

1. Writes a page for each screen
   1. GIVEN Owner has an app whose config names what to tap on each screen
      1. WHEN the app runs `journey build` for its pages
         1. THEN a screen's page has every way on from it
         2. THEN that page links the requirement its screen shows
2. Builds a map any site can serve
   1. GIVEN Owner has an app on two devices
      1. WHEN the app runs `journey build` for its map
         1. THEN each device shows its screens in its own words
         2. THEN every address is relative
         3. THEN each screen opens without script
         4. THEN its style holds every component
      2. WHEN Owner names a file for one page
         1. THEN that file holds the whole map
3. Names every fault in the config
   1. GIVEN Owner has an app with its pages
      1. WHEN its config leads to a screen that does not exist
         1. THEN the run fails naming that screen
         2. THEN the pages stay as they were
      2. WHEN its config has several faults
         1. THEN one run names each of them
4. Leaves a site's own files alone
   1. GIVEN Owner has a site with pictures of its own
      1. WHEN the map is built into the site's folder
         1. THEN the site's pictures are still there
      2. WHEN that folder has a file the map would write
         1. THEN the run stops naming it
5. Opens every screen before a reader does
   1. GIVEN Owner has an app whose map is ready
      1. WHEN Owner runs `journey check`
         1. THEN it opens every screen at each window size
      2. WHEN the Mac has no browser for it
         1. THEN the run stops naming what to install
      3. WHEN its Node is too old
         1. THEN that run names the Node it needs
6. Builds a whole map after one that stopped
   1. GIVEN Owner has an app whose build stopped partway
      1. WHEN the app runs `journey build` again
         1. THEN the map is whole
