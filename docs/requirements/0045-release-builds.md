# 0045 Release Builds

## Why

Xcode Cloud builds every merge, and a newer merge cancels the build before it. An app's owner needs the release to ship from whichever build holds it, or to hear at once that none can.

## Measurement

release files that ship with no run started by hand

-

release files merged

## Requirements

1. Takes the first build that holds the release
   1. GIVEN Owner has a release on main
      1. WHEN a newer merge cancels its build
         1. THEN the build of that merge ships
      2. WHEN a later merge changes the release too
         1. THEN a run for the old commit stops at once
      3. WHEN a merge changes its words alone
         1. THEN those words ship with their own build
      4. WHEN TestFlight still waits for Apple's testers' review
         1. THEN the finished build ships
      5. WHEN Apple cannot take the build of an earlier run
         1. THEN a later run's build ships
      6. WHEN GitHub stops answering during the wait
         1. THEN the finished build ships too
2. Stops before it sends anything
   1. GIVEN Owner has a release that Apple cannot take
      1. WHEN its build is for internal testing alone
         1. THEN the run names that build or the workflow
      2. WHEN an earlier version is in review on one platform
         1. THEN the run names that version
      3. WHEN its file is no JSON
         1. THEN the run names that file
3. Counts the pictures of a set
   1. GIVEN Owner has two sizes that Apple keeps in one set
      1. WHEN the set has ten pictures or fewer
         1. THEN they keep the order of the config
         2. THEN a new run sends none again
      2. WHEN it has more
         1. THEN the run stops before it sends anything
