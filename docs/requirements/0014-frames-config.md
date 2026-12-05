# 0014 Frames Config

## Why

An app's owner keeps the store frames and headlines in the app's screenshots config. No requirement doc has to exist for them, and the capture reads the same lines either way.

## Measurement

apps that name their frames in their config

-

apps that capture screenshots

## Requirements

1. Reads frames from the config
   1. GIVEN Owner has an app whose config lists frames that carry a number plus a name plus a headline
      1. WHEN Owner reads the frames with `screenshots-frames.sh` over the config
         1. THEN each line holds the number plus the `NN-name` plus the headline
2. Prefers the config
   1. GIVEN Owner has an app whose config lists frames
   2. GIVEN a requirement doc the config names with other headlines
      1. WHEN Owner reads the frames with `screenshots-frames.sh` over the config
         1. THEN the config's headlines win
3. Falls back to the doc
   1. GIVEN Owner has an app whose config lists no frames
   2. GIVEN a requirement doc the config names
      1. WHEN Owner reads the frames with `screenshots-frames.sh` over the config
         1. THEN it prints the frames the doc names
4. Stops at a bad frame
   1. GIVEN Owner has an app whose config lists a frame that has a bad number or a bad name or a bad headline
      1. WHEN Owner reads the frames with `screenshots-frames.sh` over the config
         1. THEN it exits 78 naming the config
5. Captures with no doc
   1. GIVEN Owner has an app whose config lists frames with no requirement doc
      1. WHEN Owner runs a capture without a doc
         1. THEN each frame reaches the compose tool by the config's headline
