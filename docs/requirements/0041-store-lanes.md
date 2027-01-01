# 0041 Store Lanes

## Why

An app's owner keeps the App Store listing in the app's repo, and one shared lane sends each part of it. No app keeps a copy of these lanes, and none of them submits.

## Measurement

parts of a listing that App Store Connect holds as the repo states them

-

parts of a listing the repo states

## Requirements

1. Joins the lanes an app has
   1. GIVEN Owner has an app with a lane of the same name as a shared one
      1. WHEN Owner runs that lane
         1. THEN the app's own runs
      2. WHEN Owner runs `store_status`
         1. THEN it prints what App Store Connect holds
         2. THEN it writes nothing
2. Sends a part once
   1. GIVEN Owner has a version open to edit
      1. WHEN Owner runs the lane for the name or another single answer
         1. THEN App Store Connect holds what the repo states
      2. WHEN Owner runs it again
         1. THEN it says already done
         2. THEN it sends nothing
3. Attaches a build of the same version
   1. GIVEN Owner has valid builds of this version for one platform alone
      1. WHEN Owner runs `store_attach_build` for each platform
         1. THEN the newest one is attached
         2. THEN the platform without one fails
4. Uploads the words and pictures
   1. GIVEN Owner has a listing with pictures for iPhone plus Mac
      1. WHEN Owner uploads the text plus the pictures
         1. THEN each platform's version holds them
         2. THEN no build is sent or submitted
5. Stops in Apple's own words
   1. GIVEN Owner has a listing that Apple refuses
      1. WHEN Owner runs a store lane
         1. THEN it fails with Apple's reason
         2. THEN it names a step only the owner can do
6. Sends the words that Apple lets change
   1. GIVEN Owner has a version with a file attached for App Review
      1. WHEN Owner uploads the text in a new language
         1. THEN the shared words have that language
         2. THEN the attached file stays
      2. WHEN another platform is in review
         1. THEN an upload changes the version's own words alone
      3. WHEN the app has no words folder
         1. THEN an upload fails with the name of that folder
