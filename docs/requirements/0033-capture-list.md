# 0033 Capture List

## Why

A map reads the list of pictures, and shows a gap wherever one is missing. So the list says which gaps are right, and which app each picture shows.

## Measurement

gaps in a list that say why they are there

-

gaps in a list

## Requirements

1. Tells a changed app from its commit
   1. GIVEN Owner has an app with every file committed
      1. WHEN Owner runs `capture all` twice
         1. THEN both lists name the commit alone
      2. WHEN Owner adds a file that git has not seen
         1. THEN the next list marks the commit as dirty
      3. WHEN the pictures of a release are the one thing that is new
         1. THEN the list names the commit alone
2. Knows a screen that a device does not have
   1. GIVEN Owner has a test that cancels itself on a phone
      1. WHEN Owner runs `capture all`
         1. THEN the run passes with that moment listed as absent
         2. THEN it is not among the missing ones
      2. WHEN the test cancels itself on every device
         1. THEN the run passes too
      3. WHEN another test fails
         1. THEN the run fails
      4. WHEN a release shows it in the store
         1. THEN every other device has its framed picture
3. Fails for a test that was turned off
   1. GIVEN Owner has a disabled test that names a moment
      1. WHEN Owner runs `capture all`
         1. THEN the run fails naming the test
