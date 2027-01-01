# 0043 Release Tag

## Why

A release tag tells an app's visitors what is out, since the website reads it. So the tag waits until Apple has released the version, which can be days after the lane submitted it.

## Measurement

tags that name the commit of a version in the App Store

-

release tags

## Requirements

1. Waits for Apple's release
   1. GIVEN Owner has a release that Apple has not released
      1. WHEN Owner runs `ship` with `only_tag:true`
         1. THEN it makes no tag
         2. THEN it says what each platform waits for
2. Tags what Apple released
   1. GIVEN Owner has a release in the App Store with a later merge on main
      1. WHEN Owner runs `ship` with `dry_run:true`
         1. THEN it prints the tag plus the pull request
         2. THEN it makes neither
      2. WHEN a push that leaves the release as it is starts the shared workflow
         1. THEN the tag names the commit of the released build
         2. THEN a pull request raises the app to the next version
      3. WHEN Owner runs it again
         1. THEN both steps say already done
3. Tags a release that the next one overtook
   1. GIVEN Owner has a release in the App Store with the next release's file on main
      1. WHEN a push to main starts the shared workflow
         1. THEN the released version gets its tag
      2. WHEN GitHub refuses its pull request
         1. THEN the run fails with GitHub's reason
4. Opens one issue for each version
   1. GIVEN Owner has a repo where GitHub refuses the pull request
      1. WHEN Owner runs `ship`
         1. THEN it fails with GitHub's reason
      2. WHEN Owner runs it again once GitHub allows it
         1. THEN the pull request closes the issue of the first run
5. Reads each form of a tag
   1. GIVEN Owner has a release of 1.3 with a tag named v1.3.0
      1. WHEN Owner runs `ship`
         1. THEN it says already done
         2. THEN it makes no second tag
6. Passes before the first release
   1. GIVEN Owner has an app with no release file
      1. WHEN a push to main starts the shared workflow
         1. THEN the run passes with a plain message
