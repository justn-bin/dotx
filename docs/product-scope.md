# dotx Product Scope

## Positioning

dotx manages reusable presets for AI coding agents such as Codex, Claude Code,
OpenCode, Gemini CLI, GitHub Copilot, and later editor-native tools.

The product should feel less like a file copier and more like a safe preset
manager:

- show a plan before writing
- default to project-local changes
- back up before using
- make repeated use idempotent
- provide a clear undo path

## Core Terms

- Preset: a reusable bundle of agent instructions, config, skills, agents, and
  commands.
- Target: a tool-specific projection such as `codex`, `claude`, or `opencode`.
- Scope: where the target receives the preset, initially `project`; `global`
  must be explicit.
- Operation: one planned file-system change.
- Backup: a restorable snapshot captured before write operations.

## Current Shipped Scope

Current releases support Codex, Claude Code, OpenCode, Gemini CLI, and GitHub
Copilot project presets.

Commands:

- `dotx init`
- `dotx new <name>`
- `dotx list`
- `dotx show <name>`
- `dotx use <name> --to codex`
- `dotx use <name> --to codex --dry-run`
- `dotx use <name> --to claude`
- `dotx use <name> --to opencode`
- `dotx use <name> --to gemini`
- `dotx use <name> --to copilot`
- `dotx status`
- `dotx undo`

Supported Codex project files:

- `AGENTS.md`
- `.codex/config.toml`
- `.codex/agents/reviewer.toml`
- `.agents/skills/reviewer/SKILL.md`

Supported Claude Code project files:

- `CLAUDE.md`
- `.claude/settings.json`
- `.claude/agents/reviewer.md`
- `.claude/skills/reviewer/SKILL.md`

Supported OpenCode project files:

- `AGENTS.md`
- `opencode.json`
- `.opencode/agents/reviewer.md`
- `.opencode/skills/reviewer/SKILL.md`

Supported Gemini CLI project files:

- `GEMINI.md`
- `.gemini/settings.json`
- `.gemini/commands/review.toml`
- `.gemini/agents/reviewer.md`

Supported GitHub Copilot project files:

- `AGENTS.md`
- `.github/copilot-instructions.md`
- `.github/instructions/review.instructions.md`
- `.github/agents/reviewer.agent.md`

Still out of scope:

- community registry
- global preset application
- automatic hook/rule merge
- executable plugin installation

## v0.5+

- v0.5: merge and layering workflows for composing multiple presets.
- Later: Cursor, Windsurf, Cline, Aider, and editor-native adapters.
- v1.0: registry, install/search/publish, signed or checksum-verified packs.
