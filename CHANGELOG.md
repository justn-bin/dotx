# Changelog

## v0.4.0

- Add Gemini CLI target support.
- Add GitHub Copilot target support.
- Scaffold Gemini CLI project instructions, settings, commands, and agents.
- Scaffold Copilot custom instructions, instruction files, and agents.

## v0.3.0

- Add OpenCode target support.
- Scaffold `opencode.json`, `.opencode/agents/reviewer.md`, and `.opencode/skills/reviewer/SKILL.md`.
- Show OpenCode target detection in `dotx status`.

## v0.2.0

- Add Claude Code target support.
- Scaffold `CLAUDE.md`, `.claude/settings.json`, `.claude/agents/reviewer.md`, and `.claude/skills/reviewer/SKILL.md`.
- Add JSON merge support for target settings files.
- Show Claude Code target detection in `dotx status`.

## v0.1.0

- Add the first Codex-focused preset workflow.
- Scaffold local presets under `~/.dotx/presets`.
- Preview and apply Codex project files with backups.
- Track active presets in `.dotx/state.json`.
- Restore the latest preset use with `dotx undo`.
