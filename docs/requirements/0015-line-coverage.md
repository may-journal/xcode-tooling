# 0015 Line Coverage

## Why

An app's owner reads the app's line coverage, total and per file, from one test run. A sandboxed app's own merged profile is never needed, so a run on a Mac still prints it.

## Measurement

coverage runs that print a total

-

coverage runs

## Requirements

1. Prints coverage from the scope's profiles
   1. GIVEN Owner has a result bundle where the coverage scope attached profiles beside other files
      1. WHEN Owner runs `line-coverage.sh` over the bundle plus the binary plus the sources
         1. THEN it merges only the scope's profiles
         2. THEN it prints the report for the sources
2. Leaves out what the pattern names
   1. GIVEN Owner has a result bundle where the coverage scope attached profiles
      1. WHEN Owner runs `line-coverage.sh` with an ignore pattern
         1. THEN the report leaves out the paths that pattern names
3. Names a bundle with no profiles
   1. GIVEN Owner has a result bundle from a run without the coverage scope
      1. WHEN Owner runs `line-coverage.sh` over it
         1. THEN it exits 65 naming the bundle
         2. THEN it merges nothing
4. Names an export it cannot read
   1. GIVEN Owner has a result bundle whose export holds no readable manifest
      1. WHEN Owner runs `line-coverage.sh` over it
         1. THEN it exits 70 naming the bundle
         2. THEN it merges nothing
