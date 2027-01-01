# 0032 Capture Safety

## Why

An app's owner can run a capture at any time and lose nothing by it. One failure costs one device its new pictures, and no file of the app is touched.

## Measurement

failed captures that leave every other picture as good as before

-

failed captures

## Requirements

1. Goes on past a failed device
   1. GIVEN Owner has an app with a device that never boots before a phone plus two Macs
      1. WHEN Owner runs `capture all`
         1. THEN every other device has its pictures
         2. THEN the run fails naming what the device lacks
      2. WHEN a test on the phone fails
         1. THEN both Macs have their pictures
      3. WHEN a test on the first Mac fails
         1. THEN the second one has its pictures
2. Keeps the last pictures of a device with no new one
   1. GIVEN Owner has the pictures of an earlier run
      1. WHEN the app no longer builds
         1. THEN the run fails with the folder as it was
      2. WHEN only its Mac build fails
         1. THEN the list holds new phone pictures with the Mac's earlier ones
3. Takes a folder of its own
   1. GIVEN Owner has a folder with a file that no capture wrote
      1. WHEN Owner gives it to `capture all`
         1. THEN the run exits 64 naming that file
         2. THEN nothing in the folder changes
4. Runs once at a time in an app
   1. GIVEN Owner has a capture that is taking pictures
      1. WHEN a second capture starts in that app
         1. THEN the second exits 75
         2. THEN the first takes every picture it would alone
5. Stops numbered frames at the first failure
   1. GIVEN Owner has a config with frames for a phone plus a Mac
      1. WHEN a test on the phone fails
         1. THEN the Mac is never built
6. Finds the sandbox of a Mac app
   1. GIVEN Owner has a Mac that named the app's sandbox by a UUID
      1. WHEN Owner runs `capture all`
         1. THEN every picture arrives
         2. THEN no folder is made in the app's name
