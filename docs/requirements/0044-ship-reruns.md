# 0044 Ship Reruns

## Why

An app's owner can start the lane again at any time. App Review then only ever gets what this release holds, and a version that is out stays as it is.

## Measurement

reruns that send App Review nothing but the release on main

-

reruns of the lane

## Requirements

1. Goes on with a submission that nobody sent
   1. GIVEN Owner has a version waiting in such a submission
      1. WHEN Owner runs `ship` for the same release
         1. THEN it submits the version
      2. WHEN the release has changed since
         1. THEN it stops before an older build goes to review
2. Leaves a released version alone
   1. GIVEN Owner has a release in the App Store with an app that builds as the next version
      1. WHEN a change of its release file starts the shared workflow
         1. THEN each step says already done
         2. THEN it leaves the tag to the workflow's other run
3. Stops when a release changed in review
   1. GIVEN Owner has a release in review
      1. WHEN its build has a later commit of the same release
         1. THEN each step says already done
      2. WHEN Owner merges a change of its file
         1. THEN the run fails with the commit that is in review
