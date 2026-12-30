# 0019 Local Checks

## Why

This repo writes its own rules as checks, and each one answers the same way. A check that breaks fails the commit, since a silent one would let a mistake through.

## Measurement

checks in this repo's folder that a commit runs

-

checks in this repo's folder

## Requirements

1. Judges the files git tracks
   1. GIVEN Owner has a repo with a tracked file that breaks a rule
      1. WHEN a commit runs the check
         1. THEN it names the line that breaks the rule
         2. THEN it says what to do instead
         3. THEN a file git does not track is left out
         4. THEN a link to a folder is left out
2. Shows its settings
   1. GIVEN Owner has a check with settings
      1. WHEN Fitness asks the check about itself
         1. THEN each setting has its type
         2. THEN each setting has its default
3. Reads its settings from the repo's config
   1. GIVEN Owner has a repo whose config sets one
      1. WHEN a commit runs the check
         1. THEN the config wins over the default
         2. THEN a misspelled setting fails the check
4. Fails when it breaks
   1. GIVEN Owner has a check that stops halfway
      1. WHEN a commit runs the check
         1. THEN the commit fails naming what broke
