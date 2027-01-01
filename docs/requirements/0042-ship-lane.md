# 0042 Ship Lane

## Why

An app's owner approves the pull request of a release file, and one lane sends that release to App Review. A lane that stopped can start again, so nobody works out which steps are left.

## Measurement

releases submitted to App Review by one lane with no step by hand

-

releases submitted to App Review

## Requirements

1. Sends a release to App Review
   1. GIVEN Owner has a release file on main with a build of its commit
      1. WHEN Owner runs `ship`
         1. THEN each platform's version holds main's listing plus the build
         2. THEN it is in review to go live once Apple approves
         3. THEN no tag exists yet
      2. WHEN Owner runs it again
         1. THEN each step says already done
         2. THEN it sends nothing
2. Prints each step in a dry run
   1. GIVEN Owner has a release that no run has shipped
      1. WHEN Owner runs `ship` with `dry_run:true`
         1. THEN it prints each step
         2. THEN it sends nothing
3. Waits for the build of the commit
   1. GIVEN Owner has a release with an unfinished build
      1. WHEN the run is not over in time
         1. THEN it stops before review
      2. WHEN the run failed
         1. THEN it names the run
      3. WHEN the build arrives after an outage at Apple
         1. THEN a new run submits it without resending numbered pictures
4. Stops in Apple's own words
   1. GIVEN Owner has a release that Apple does not take
      1. WHEN Apple refuses the submission
         1. THEN it fails with Apple's reason plus the owner's step
      2. WHEN Owner runs it again
         1. THEN it goes on with the submission it left
      3. WHEN App Review rejected the version
         1. THEN it changes nothing
5. Checks the app's version first
   1. GIVEN Owner has an app that still builds as an earlier version
      1. WHEN Owner runs `ship`
         1. THEN it fails before it sends anything
6. Sends the words that changed
   1. GIVEN Owner has a release whose words changed
      1. WHEN only a subcategory differs
         1. THEN it sends the new one
         2. THEN a dry run prints a new language
      2. WHEN another platform is in review with the shared words
         1. THEN it sends the version's own words
      3. WHEN the release has no words folder
         1. THEN it fails before it sends anything
