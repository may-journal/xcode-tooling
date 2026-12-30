# 0034 Moment Tests

## Why

An app's owner can write a test that names a moment in any way Swift has. A test that a capture passes over in silence would leave a picture out with no word of it.

## Measurement

tests that name a moment and run in a capture

-

tests that name a moment

## Requirements

1. Finds a test in every form
   1. GIVEN Owner has tests that reach a moment through a property or a closure or a type
   2. GIVEN a test with words after its number
      1. WHEN Owner runs `capture all`
         1. THEN each of them runs
         2. THEN a test whose own function has the name of a helper does not
2. Runs a target with a space in its name
   1. GIVEN Owner has tests in such a target
      1. WHEN Owner runs `capture all`
         1. THEN every moment has its picture
      2. WHEN Owner runs `screenshots.sh` over numbered frames
         1. THEN the test is asked for by its whole name
3. Fails for a picture named twice
   1. GIVEN Owner has a test that names one picture twice
      1. WHEN Owner runs `capture all`
         1. THEN the run fails with every picture in place
