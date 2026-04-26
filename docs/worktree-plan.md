# Historical Worktree Plan

This document is an archive of the initial v0.1 implementation split. It is
kept for project history, not as the current delivery plan.

Create all implementation worktrees from `codex/v0.1-contract`.

## Branches

- `codex/cli-shell`: Cobra commands, help text, flags.
- `codex/preset-core`: preset schema, validation, preset store.
- `codex/use-engine`: plan execution, merge strategies, backup.
- `codex/codex-adapter`: Codex target detection and operation planning.
- `codex/status-undo`: status model, undo flow, readable output.

## Ownership Rules

- Workers should edit only their assigned package directories.
- Shared interfaces live in `internal/apply`, `internal/preset`, and
  `internal/target`; update them only with clear coordination.
- No worker should revert user changes or unrelated branch changes.

## Merge Order

1. `codex/preset-core`
2. `codex/cli-shell`
3. `codex/codex-adapter`
4. `codex/use-engine`
5. `codex/status-undo`

The contract branch should remain small and stable.
