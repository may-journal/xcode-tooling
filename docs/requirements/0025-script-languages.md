# 0025 Script Languages

## Why

Web scripts here are TypeScript, and tools are Swift or Go, so a compiler reads every program first. A page's HTML and styles stay in their own files, where the other checks see them.

## Measurement

scripts that pass every language check

-

scripts in the repo

## Requirements

1. Keeps HTML out of strings
   1. GIVEN Owner has a TypeScript file that sets `innerHTML`
      1. WHEN a commit runs `ts-no-html-strings`
         1. THEN the commit fails at that line
         2. THEN a comment or string that says `innerHTML` passes
2. Keeps styles out of scripts
   1. GIVEN Owner has a TypeScript file that sets `style.color`
      1. WHEN a commit runs `ts-no-inline-styles`
         1. THEN the commit fails at that line
         2. THEN `setProperty` with a custom property passes
3. Keeps web scripts in TypeScript
   1. GIVEN Owner has a repo with a JavaScript file
      1. WHEN a commit runs `typescript-only`
         1. THEN the commit fails naming that file
4. Keeps Python files out
   1. GIVEN Owner has a repo with a Python file
      1. WHEN a commit runs `no-python`
         1. THEN the commit fails naming that file
         2. THEN a file whose first line starts Python fails too
5. Finds Python in a shell script
   1. GIVEN Owner has a shell script that runs `python3`
      1. WHEN a commit runs `no-python`
         1. THEN the commit fails at that line
         2. THEN a script that only prints the word passes
         3. THEN the options before the word hide nothing
6. Finds Python in a workflow
   1. GIVEN Owner has a workflow with a step that runs `python3`
      1. WHEN a commit runs `no-python`
         1. THEN the commit fails at that line
         2. THEN a comment beside a key hides no step
7. Reads TypeScript as code
   1. GIVEN Owner has a script with a quote inside a regular expression
      1. WHEN a commit runs a TypeScript check
         1. THEN the code after that quote is still judged
         2. THEN the code after a division is still judged
         3. THEN the code after an empty call is still judged
8. Reads elements as text
   1. GIVEN Owner has a TSX file with an apostrophe in an element
      1. WHEN a commit runs a TypeScript check
         1. THEN the code after that element is still judged
