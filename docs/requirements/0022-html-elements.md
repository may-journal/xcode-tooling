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
