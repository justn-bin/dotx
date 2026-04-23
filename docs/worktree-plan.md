# Worktree Plan

Create all implementation worktrees from `codex/v0.1-contract`.

## Branches

- `codex/cli-shell`: Cobra commands, help text, flags.
- `codex/profile-core`: profile schema, validation, profile store.
- `codex/apply-engine`: plan execution, merge strategies, backup.
- `codex/codex-adapter`: Codex target detection and operation planning.
- `codex/status-undo`: status model, undo flow, readable output.

## Ownership Rules

- Workers should edit only their assigned package directories.
- Shared interfaces live in `internal/apply`, `internal/profile`, and
  `internal/target`; update them only with clear coordination.
- No worker should revert user changes or unrelated branch changes.

## Merge Order

1. `codex/profile-core`
2. `codex/cli-shell`
3. `codex/codex-adapter`
4. `codex/apply-engine`
5. `codex/status-undo`

The contract branch should remain small and stable.
