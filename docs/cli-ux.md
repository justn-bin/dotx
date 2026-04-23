# CLI UX

dotx should be explicit, calm, and reversible.

## Defaults

- Using a preset targets the current project by default.
- Global writes require an explicit `--global` flag.
- Without `--yes`, write operations ask for confirmation.
- `--dry-run` never writes files.
- All write operations create a backup first.

## Use Output

```txt
Use preset: senior-reviewer
Target: codex
Scope: project

Plan:
  create  AGENTS.md
  merge   .codex/config.toml
  copy    .codex/agents/reviewer.toml
  copy    .agents/skills/reviewer/SKILL.md

Backup:
  .dotx/backups/2026-04-23T23-18-04

Use this preset? [y/N]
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

Active presets:
  senior-reviewer -> codex
    files: 4
    backup: available
```

## Command Shape

Primary commands:

```bash
dotx init
dotx new senior-reviewer
dotx list
dotx show senior-reviewer
dotx use senior-reviewer --to codex --dry-run
dotx use senior-reviewer --to codex --yes
dotx status
dotx undo
```

Aliases may exist later, but docs should prefer `use` because the product
language is "select and activate a preset." The implementation can still show
the underlying file plan before anything is written.
