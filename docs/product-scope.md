# dotx Product Scope

## Positioning

dotx manages reusable profiles for AI coding agents such as Codex, Claude Code,
OpenCode, Cursor, Windsurf, and Cline.

The product should feel less like a file copier and more like a safe profile
manager:

- show a plan before writing
- default to project-local changes
- back up before applying
- make re-apply idempotent
- provide a clear undo path

## Core Terms

- Profile: a reusable bundle of agent instructions, config, skills, agents, and
  commands.
- Target: a tool-specific projection such as `codex`, `claude`, or `opencode`.
- Scope: where the target receives the profile, initially `project`; `global`
  must be explicit.
- Operation: one planned file-system change.
- Backup: a restorable snapshot captured before write operations.

## v0.1

v0.1 focuses on Codex project profiles.

Commands:

- `dotx init`
- `dotx profile new <name>`
- `dotx profile list`
- `dotx profile show <name>`
- `dotx apply <name> --to codex`
- `dotx apply <name> --to codex --dry-run`
- `dotx status`
- `dotx undo`

Supported Codex project files:

- `AGENTS.md`
- `.codex/config.toml`
- `.codex/agents/*.toml`
- `.agents/skills/*/SKILL.md`

Out of scope for v0.1:

- community registry
- global profile application
- Claude Code and OpenCode writes
- automatic hook/rule merge
- executable plugin installation

## v0.2+

- v0.2: Claude Code target, including `AGENTS.md` to `CLAUDE.md` bridge.
- v0.3: OpenCode target, reusing `AGENTS.md` and `.agents/skills` when possible.
- v0.4: Cursor, Windsurf, Cline, Aider, Gemini CLI adapters.
- v1.0: registry, install/search/publish, signed or checksum-verified packs.
