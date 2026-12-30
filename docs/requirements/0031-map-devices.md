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
