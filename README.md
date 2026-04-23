# dotx

Universal preset manager for AI coding tools.

v0.1 focuses on Codex project presets. It can scaffold a local preset, preview
the Codex file plan, apply the preset with backups, show project status, and
undo the latest preset use.

## Commands

```bash
dotx init
dotx --version
dotx new senior-reviewer
dotx list
dotx show senior-reviewer
dotx use senior-reviewer --to codex --dry-run
dotx use senior-reviewer --to codex --yes
dotx status
dotx undo
```

## v0.1 Codex Files

Generated Codex presets can manage:

- `AGENTS.md`
- `.codex/config.toml`
- `.codex/agents/reviewer.toml`
- `.agents/skills/reviewer/SKILL.md`

dotx stores presets under `~/.dotx/presets` and writes project state/backups
under `.dotx/`.
