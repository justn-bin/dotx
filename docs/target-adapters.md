# Target Adapters

Target adapters translate a preset into a plan for a specific AI coding tool.
They should not write files directly.

## Interface Contract

Each adapter:

- detects whether the target is relevant in the current project
- validates preset entries for that target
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

## v0.2 Claude Code

Claude Code project scope destinations:

- `CLAUDE.md`
- `.claude/settings.json`
- `.claude/agents/reviewer.md`
- `.claude/skills/reviewer/SKILL.md`

## v0.3 OpenCode

OpenCode project scope destinations:

- `AGENTS.md`
- `opencode.json`
- `.opencode/agents/*.md`
- `.opencode/commands/*.md`
- `.opencode/skills/*/SKILL.md`

## v0.4 Gemini CLI

Gemini CLI project scope destinations:

- `GEMINI.md`
- `.gemini/settings.json`
- `.gemini/commands/*.toml`
- `.gemini/extensions/*/gemini-extension.json`

## v0.4 GitHub Copilot CLI

GitHub Copilot project scope destinations:

- `AGENTS.md`
- `.github/copilot-instructions.md`
- `.github/instructions/*.instructions.md`
- `.github/agents/*.agent.md`
- `.github/skills/*/SKILL.md`
- `.agents/skills/*/SKILL.md`

## v0.5 Merge And Layering

v0.5 introduces multi-preset composition. Until then, target adapters should
plan one preset at a time and report conflicts instead of resolving
cross-preset ordering.
