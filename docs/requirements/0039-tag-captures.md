# 0039 Tag Captures

## Why

An app's owner can take the pictures of any past release again. The next one then always has a real before to stand beside. Nobody has to keep old captures.

## Measurement

tagged releases whose pictures can be taken again

-

tagged releases

## Requirements

1. Takes a release's pictures from its tag
   1. GIVEN Owner has a tagged release with a release file
   2. GIVEN an app whose tests plus config have changed since
      1. WHEN Owner runs `capture tag` with its version
         1. THEN a folder named for the version has its pictures from the tagged commit
         2. THEN the current captures plus the app's own files stay as they were
         3. THEN no checkout is left
2. Runs the capture test an older release shipped with
   1. GIVEN Owner has a tagged release from before the release file
      1. WHEN Owner runs `capture tag` with its version
         1. THEN only the test its own config names runs in light plus dark
         2. THEN each picture keeps the number that test gave it
         3. THEN a frame that a device's passing test never took is listed as absent
      2. WHEN Owner runs it again
         1. THEN no picture is left that the new run did not take
3. Names a version that has no tag
   1. GIVEN Owner has an app without a tag for some version
      1. WHEN Owner runs `capture tag` with that version
         1. THEN it exits 66 naming the version
         2. THEN it makes no simulator
4. Names what an old release could not take
   1. GIVEN Owner has a tagged release whose tests leave a picture out on one device
      1. WHEN Owner runs `capture tag` with its version
         1. THEN the run fails naming each picture that device lacks
         2. THEN every picture that arrived is kept
