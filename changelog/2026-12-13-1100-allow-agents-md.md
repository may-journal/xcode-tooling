### 2026.12.13.1100

> The repo lists AGENTS.md, which agents read, as an allowed Markdown file.

- Fix: `markdownAllowlist.allow` names `AGENTS.md`, so the whole-repo fitness run passes on main.
- Fix: the allowlist lists exact paths, as fitness 1.85 requires.
- Test: a full fitness run on this branch passes every check.
