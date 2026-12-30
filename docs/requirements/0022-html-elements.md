# 0022 HTML Elements

## Why

A page works for each reader when its elements are the native ones, and its styles and scripts stay in their own files. A commit that breaks this fails before anyone reviews it.

## Measurement

pages whose elements pass every check

-

pages in the repo

## Requirements

1. Keeps styles out of the page
   1. GIVEN Owner has a page with a `style` attribute or a `<style>` element
      1. WHEN a commit runs `html-no-inline-style`
         1. THEN the commit fails at that line
2. Keeps scripts out of attributes
   1. GIVEN Owner has a page with an `onclick` attribute
      1. WHEN a commit runs `html-no-inline-handlers`
         1. THEN the commit fails at that attribute
         2. THEN a `javascript:` link fails too
3. Keeps a page whole without its scripts
   1. GIVEN Owner has a page whose content comes from a script
      1. WHEN a commit runs `html-no-script-needed`
         1. THEN the commit fails at a `<main>` that shows nothing
         2. THEN a script that blocks the page fails too
         3. THEN a link that leads nowhere fails too
         4. THEN a script with `defer` or `async` passes
4. Keeps controls native
   1. GIVEN Owner has a page with a `div` for a button
      1. WHEN a commit runs `html-native-elements`
         1. THEN the commit fails naming the element to use
         2. THEN a `div` with a click handler fails too
         3. THEN a `div` that only a script moves focus to passes
5. Describes each image
   1. GIVEN Owner has a page with an image that lacks its `alt` or its size
      1. WHEN a commit runs `html-images`
         1. THEN the commit fails naming what is missing
6. Names each control
   1. GIVEN Owner has a page with a button that holds only an icon
      1. WHEN a commit runs `html-names`
         1. THEN the commit fails at that button
