# 0037 Journey Devices

## Why

The map has the devices that the tests ran on, so no app lists them a second time.

## Measurement

devices on the map

-

devices with a picture

## Requirements

1. Takes its devices from the capture config
   1. GIVEN Owner has a capture config with the sizes of the store
      1. WHEN the app runs `journey build`
         1. THEN each size has its own frame on the map
         2. THEN a size with no width is as wide as its pictures
      2. WHEN the brand has a keyword color
         1. THEN the map's line has that color
      3. WHEN a size is always dark
         1. THEN the map shows its dark pictures
2. Leaves out a device with no picture
   1. GIVEN Owner has a capture config with several sizes
      1. WHEN one of them has no picture
         1. THEN the map leaves it out
         2. THEN the build names it
      2. WHEN none of them has one
         1. THEN the run stops naming what to run first
