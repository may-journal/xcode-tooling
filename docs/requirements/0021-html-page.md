# 0021 HTML Page

## Why

A page must say what it is, and how it is laid out, to more than the eye. A commit that leaves one of these out fails before anyone reviews it.

## Measurement

pages whose outline passes every check

-

pages in the repo

## Requirements

1. Holds a page to a whole head
   1. GIVEN Owner has a page whose head lacks a part
      1. WHEN a commit runs `html-head`
         1. THEN the commit fails naming that part
         2. THEN a partial with no head passes
2. Keeps headings in order
   1. GIVEN Owner has a page that skips a heading level
      1. WHEN a commit runs `html-headings`
         1. THEN the commit fails at that heading
         2. THEN a page without exactly one `h1` fails too
3. Keeps landmarks clear
   1. GIVEN Owner has a page with two `main` elements
      1. WHEN a commit runs `html-landmarks`
         1. THEN the commit fails at the second one
         2. THEN a `nav` with no name of its own fails too
4. Keeps references alive
   1. GIVEN Owner has a page with an ID used twice
      1. WHEN a commit runs `html-ids`
         1. THEN the commit fails at the second use
         2. THEN a reference to a missing ID fails too
