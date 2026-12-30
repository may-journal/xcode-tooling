# 0031 Map Devices

## Why

An app's map can show a device the App Store has no pictures of, such as a phone that folds shut. One list in the config holds every device.

## Measurement

map devices the config's one list names

-

devices on a map

## Requirements

1. Takes a device the store lacks
   1. GIVEN Owner has a config where one size has `store` set to false
      1. WHEN Owner runs `capture all`
         1. THEN that device has a folder like any other
      2. WHEN Owner runs `capture release` over a release file
         1. THEN the release has no picture of that device
      3. WHEN Owner runs `screenshots.sh` over numbered frames
         1. THEN no simulator is made for that device
2. Takes a device in a look of its own
   1. GIVEN Owner has a config where one size has `look` set to dark
      1. WHEN Owner runs `capture all`
         1. THEN that device alone is dark
      2. WHEN Owner runs `capture release` over a release file
         1. THEN its framed picture is the dark one
3. Names a look that no device has
   1. GIVEN Owner has a config where one size has a look that is not light or dark
      1. WHEN Owner runs `capture all`
         1. THEN the run exits 78 naming that look
