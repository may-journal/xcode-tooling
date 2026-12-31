# 0036 Journey Pictures

## Why

The map shows what the app looks like today, so every screen on it is a real picture. What nobody has pictured yet is one closed list, out of the reader's way.

## Measurement

pictures in git that no test or screen changed

-

pictures in git

## Requirements

1. Lists what has no picture once
   1. GIVEN Owner has a requirement that no test took a picture of
      1. WHEN Owner opens the map
         1. THEN one closed list at its end names that requirement
         2. THEN every screen on the map has its picture
      2. WHEN every requirement has a picture
         1. THEN the map has no such list
2. Stops on a config that is checked in
   1. GIVEN Owner has an app in git
      1. WHEN git holds a config for the map
         1. THEN the run stops naming that file
      2. WHEN the app runs `journey build` twice
         1. THEN git sees no change
3. Replaces a picture only when its screen changed
   1. GIVEN Owner has an app with the pictures of an earlier build
      1. WHEN a few pixels of a capture differ
         1. THEN the picture keeps its bytes
      2. WHEN a word of the screen differs
         1. THEN the picture is the new one
      3. WHEN a moment is gone from the tests
         1. THEN its picture is gone too
      4. WHEN there is no capture run
         1. THEN the map shows the pictures the app has
4. Tells a right gap from a wrong one
   1. GIVEN Owner has earlier pictures of a moment that the last capture run did not take
      1. WHEN the run lists the moment as absent from that device
         1. THEN its picture there is gone without a word
      2. WHEN the run lists it as missing or its test as never matched
         1. THEN its picture stays
         2. THEN the build names what the run lacks
      3. WHEN the run took nothing on that device
         1. THEN the device keeps its pictures
