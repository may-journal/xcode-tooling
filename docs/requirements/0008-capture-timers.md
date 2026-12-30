# 0008 Capture Timers

## Why

A Mac that runs a capture is left clean when the capture ends. Each bounded step stops its own timer, so no process outlives the run.

## Measurement

capture runs that leave no timer behind

-

capture runs that start

## Requirements

1. Leaves no timer behind
   1. GIVEN Owner has a capture whose clone finishes well inside its bound
      1. WHEN the capture ends
         1. THEN no timer of that capture still runs
2. Ends with a timer that missed its stop
   1. GIVEN Owner has a capture whose clone finishes well inside its bound
   2. GIVEN a timer that hears no plain stop
      1. WHEN the capture runs
         1. THEN it ends without waiting for that timer
