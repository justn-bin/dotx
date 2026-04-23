# CLI UX

dotx should be explicit, calm, and reversible.

## Defaults

- Applying a profile targets the current project by default.
- Global writes require an explicit `--global` flag.
- Without `--yes`, write operations ask for confirmation.
- `--dry-run` never writes files.
- All write operations create a backup first.

## Apply Output

```txt
Apply profile: senior-reviewer
Target: codex
Scope: project

Plan:
  create  AGENTS.md
  merge   .codex/config.toml
  copy    .codex/agents/reviewer.toml
  copy    .agents/skills/reviewer/SKILL.md

Backup:
  .dotx/backups/2026-04-23T23-18-04

Apply changes? [y/N]
```

## Conflict Output

```txt
Plan:
  update  AGENTS.md
          replace managed section: dotx:senior-reviewer
  skip    .agents/skills/reviewer/SKILL.md
          conflict: destination exists and is not dotx-managed

1 conflict requires action.
```

## Status Output

```txt
Project: dotx

Detected targets:
  Codex     available
  Claude    not configured
  OpenCode  not configured

Applied profiles:
  senior-reviewer -> codex
    files: 4
    backup: available
```

## Command Shape

Primary commands:

```bash
dotx init
dotx profile new senior-reviewer
dotx profile list
dotx profile show senior-reviewer
dotx apply senior-reviewer --to codex --dry-run
dotx apply senior-reviewer --to codex
dotx status
dotx undo
```

Aliases may exist later, but docs should prefer `apply` over `use` because it
honestly describes file changes.
