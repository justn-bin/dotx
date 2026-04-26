# Target Adapters

Target adapters translate a preset into a plan for a specific AI coding tool.
They should not write files directly.

## Interface Contract

Each adapter:

- detects whether the target is relevant in the current project
- validates preset entries for that target
- emits file operations
- emits diagnostics for unsupported or risky entries

## Shipped Adapters

The sections below describe the target adapters shipped through v0.4.

## Codex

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

Do not merge hooks or rules yet.

## Claude Code

Claude Code project scope destinations:

- `CLAUDE.md`
- `.claude/settings.json`
- `.claude/agents/reviewer.md`
- `.claude/skills/reviewer/SKILL.md`

## OpenCode

OpenCode project scope destinations:

- `AGENTS.md`
- `opencode.json`
- `.opencode/agents/*.md`
- `.opencode/skills/*/SKILL.md`

## Gemini CLI

Gemini CLI project scope destinations:

- `GEMINI.md`
- `.gemini/settings.json`
- `.gemini/commands/review.toml`
- `.gemini/agents/reviewer.md`

## GitHub Copilot

GitHub Copilot project scope destinations:

- `AGENTS.md`
- `.github/copilot-instructions.md`
- `.github/instructions/review.instructions.md`
- `.github/agents/reviewer.agent.md`

## v0.5 Merge And Layering

v0.5 introduces multi-preset composition. Until then, target adapters should
plan one preset at a time and report conflicts instead of resolving
cross-preset ordering.
