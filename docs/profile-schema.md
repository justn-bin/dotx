# Profile Schema

Profiles live under the dotx store:

```txt
~/.dotx/profiles/<name>/
  profile.yaml
  ...
```

The schema is target-oriented so a single profile can project differently into
Codex, Claude Code, OpenCode, and other tools.

```yaml
name: senior-reviewer
version: 0.1.0
description: Senior review setup for AI coding agents
author: justn
tags:
  - review
  - codex

targets:
  codex:
    project:
      files:
        - src: instructions/AGENTS.md
          dest: AGENTS.md
          strategy: markdown-section
        - src: codex/config.toml
          dest: .codex/config.toml
          strategy: toml-merge
        - src: codex/agents/reviewer.toml
          dest: .codex/agents/reviewer.toml
          strategy: copy-file
        - src: skills/reviewer/
          dest: .agents/skills/reviewer/
          strategy: copy-dir
```

## File Entry

- `src`: path inside the profile directory.
- `dest`: project-relative destination path.
- `strategy`: merge/copy strategy.
- `optional`: if true, missing `src` is skipped instead of failing.

## v0.1 Strategies

- `markdown-section`: replace or append a dotx-managed Markdown section.
- `toml-merge`: deep merge TOML tables; preserve existing keys by default.
- `copy-file`: copy if missing, replace only when dotx owns the destination.
- `copy-dir`: copy a directory; conflict if unmanaged destination files exist.

## Markdown Ownership

Managed Markdown content uses markers:

```md
<!-- dotx:start profile=senior-reviewer target=codex -->
...
<!-- dotx:end -->
```

Re-applying the same profile updates only the matching managed section.
