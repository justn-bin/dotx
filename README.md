# dotx

Universal preset manager for AI coding tools.

v0.4 supports Codex, Claude Code, OpenCode, Gemini CLI, and GitHub Copilot
project presets. It can scaffold a local preset, preview target file plans,
apply presets with backups, show project status, and undo the latest preset
use.

## Commands

```bash
dotx init
dotx --version
dotx new senior-reviewer
dotx list
dotx show senior-reviewer
dotx use senior-reviewer --to codex --dry-run
dotx use senior-reviewer --to codex --yes
dotx use senior-reviewer --to claude --yes
dotx use senior-reviewer --to opencode --yes
dotx use senior-reviewer --to gemini --yes
dotx use senior-reviewer --to copilot --yes
dotx status
dotx undo
```

## Supported Files

Generated presets can manage Codex files:

- `AGENTS.md`
- `.codex/config.toml`
- `.codex/agents/reviewer.toml`
- `.agents/skills/reviewer/SKILL.md`

And Claude Code files:

- `CLAUDE.md`
- `.claude/settings.json`
- `.claude/agents/reviewer.md`
- `.claude/skills/reviewer/SKILL.md`

And OpenCode files:

- `AGENTS.md`
- `opencode.json`
- `.opencode/agents/reviewer.md`
- `.opencode/skills/reviewer/SKILL.md`

And Gemini CLI files:

- `GEMINI.md`
- `.gemini/settings.json`
- `.gemini/commands/review.toml`
- `.gemini/agents/reviewer.md`

And GitHub Copilot files:

- `AGENTS.md`
- `.github/copilot-instructions.md`
- `.github/instructions/review.instructions.md`
- `.github/agents/reviewer.agent.md`

dotx stores presets under `~/.dotx/presets` and writes project state/backups
under `.dotx/`.
