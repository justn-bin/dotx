# Target Adapters

Target adapters translate a profile into a plan for a specific AI coding tool.
They should not write files directly.

## Interface Contract

Each adapter:

- detects whether the target is relevant in the current project
- validates profile entries for that target
- emits file operations
- emits diagnostics for unsupported or risky entries

## v0.1 Codex Adapter

Project scope destinations:

- `AGENTS.md`
- `.codex/config.toml`
- `.codex/agents/*.toml`
- `.agents/skills/*/SKILL.md`

Recommended strategies:

- `AGENTS.md`: `markdown-section`
- `.codex/config.toml`: `toml-merge`
- `.codex/agents/*.toml`: `copy-file`
- `.agents/skills/*`: `copy-dir`

Do not merge hooks or rules in v0.1.

## Future Adapters

Claude Code:

- `CLAUDE.md`
- `.claude/settings.json`
- `.claude/skills/*/SKILL.md`
- `.claude/agents/*.md`

OpenCode:

- `AGENTS.md`
- `opencode.json`
- `.opencode/agents/*.md`
- `.opencode/commands/*.md`
- `.opencode/skills/*/SKILL.md`

Cursor:

- `AGENTS.md`
- `.cursor/rules/*.mdc`
- `.cursorrules` as legacy import only
