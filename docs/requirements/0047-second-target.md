# 0047 Second Target

## Why

An app's owner can show the app next to another one, such as Apple's own. Only a user interface test can drive that other app, and it lives in a target of its own. So a capture takes pictures from both targets.

## Measurement

moments of a second target that have a picture

-

moments of a second target

## Requirements

1. Takes both targets' pictures in one run
   1. GIVEN Owner has a config that names a second target plus its scheme
      1. WHEN Owner runs `capture all`
         1. THEN each test is asked for in its own target alone
         2. THEN one folder with one list holds the pictures of both
2. Takes what a release shows from either target
   1. GIVEN Owner has a release file that shows a moment of the second target
      1. WHEN Owner runs `capture release`
         1. THEN a Mac leaves that moment out as absent
         2. THEN a target with no test in the release does not run
      2. WHEN Owner runs `capture tag` for that release
         1. THEN the pictures of both targets are there
3. Names what either target lacks
   1. GIVEN Owner has two targets with a test of the same path
      1. WHEN the second one lacks its test
         1. THEN the run fails naming that test as never matched
         2. THEN a failed test in the first one costs the second no picture
         3. THEN a failed build of the second one costs the first no picture
4. Stops on a second target it cannot use
   1. GIVEN Owner has a second target without a scheme or a folder in the app
      1. WHEN Owner runs `capture all`
         1. THEN the run stops naming what is wrong before any test runs
