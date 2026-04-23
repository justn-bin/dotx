package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/backup"
	"github.com/bssm-oss/dotx/internal/status"
	"github.com/bssm-oss/dotx/internal/store"
	"github.com/bssm-oss/dotx/internal/target"
	"github.com/bssm-oss/dotx/internal/target/claude"
	"github.com/bssm-oss/dotx/internal/target/codex"
	"github.com/bssm-oss/dotx/internal/target/copilot"
	"github.com/bssm-oss/dotx/internal/target/gemini"
	"github.com/bssm-oss/dotx/internal/target/opencode"
	"github.com/spf13/cobra"
)

func NewUseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "use <preset>",
		Short: "Use a preset with a target",
		Long: `Use activates the selected preset for a target and prints a planned set of changes.

The CLI is intentionally reversible and confirms before writing unless --yes is set.`,
		Args: cobra.ExactArgs(1),
		RunE: runUse,
	}

	cmd.Flags().String("to", "", "Target to use (required, e.g. --to codex)")
	cmd.Flags().Bool("dry-run", false, "Show the planned changes without writing files")
	cmd.Flags().Bool("yes", false, "Skip confirmation before writing")
	_ = cmd.MarkFlagRequired("to")

	return cmd
}

func runUse(cmd *cobra.Command, args []string) error {
	presetName := args[0]

	to, _ := cmd.Flags().GetString("to")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	yes, _ := cmd.Flags().GetBool("yes")

	s, err := store.New("")
	if err != nil {
		return err
	}
	p, err := s.Load(presetName)
	if err != nil {
		return err
	}
	presetDir, err := s.PresetDir(presetName)
	if err != nil {
		return err
	}
	projectRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	t, err := targetFor(to)
	if err != nil {
		return err
	}

	plan, err := t.Plan(p, apply.Options{
		ProjectRoot: projectRoot,
		Scope:       apply.ProjectScope,
		DryRun:      dryRun,
		Yes:         yes,
	})
	if err != nil {
		return err
	}

	fmt.Fprintln(cmd.OutOrStdout(), "Use preset:", presetName)
	fmt.Fprintln(cmd.OutOrStdout(), "Target:", to)
	fmt.Fprintln(cmd.OutOrStdout(), "Scope: project")
	fmt.Fprintln(cmd.OutOrStdout(), "")
	printPlan(cmd, plan)
	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "Backup:")

	if dryRun {
		fmt.Fprintln(cmd.OutOrStdout(), "  .dotx/backups/<timestamp> (not created)")
		fmt.Fprintln(cmd.OutOrStdout(), "")
		fmt.Fprintln(cmd.OutOrStdout(), "Dry run only: no files will be written.")
		return nil
	}

	if hasPlanConflict(plan) {
		return fmt.Errorf("plan has conflicts; resolve them or rerun with --dry-run to inspect")
	}

	if !yes {
		fmt.Fprintln(cmd.OutOrStdout(), "  .dotx/backups/<timestamp>")
		fmt.Fprintln(cmd.OutOrStdout(), "")
		fmt.Fprintln(cmd.OutOrStdout(), "Use this preset? [y/N]")
		confirmed, err := confirm(cmd)
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Fprintln(cmd.OutOrStdout(), "Canceled.")
			return nil
		}
	}

	backupManager := backup.NewManager(projectRoot, filepath.Join(projectRoot, ".dotx", "backups"))
	snapshot, err := backupManager.Snapshot(backup.SnapshotOptions{Files: planDestinations(plan)})
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", relativeToProject(projectRoot, snapshot.Path))

	operations, err := apply.ExecutePlan(plan, apply.ExecuteOptions{
		ProjectRoot: projectRoot,
		SourceRoot:  presetDir,
	})
	if err != nil {
		return err
	}

	state, err := status.LoadOrNew(projectRoot)
	if err != nil {
		return err
	}
	state = status.RecordUse(state, status.UseRecord{
		ProjectRoot: projectRoot,
		PresetName:  presetName,
		TargetName:  to,
		Scope:       apply.ProjectScope,
		Operations:  operations,
		BackupID:    snapshot.ID,
		BackupPath:  snapshot.Path,
	})
	if err := status.Save(projectRoot, state); err != nil {
		return err
	}

	fmt.Fprintln(cmd.OutOrStdout(), "")
	if yes {
		fmt.Fprintln(cmd.OutOrStdout(), "Auto-affirmed by --yes.")
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Preset used successfully.")

	return nil
}

func targetFor(name string) (target.Target, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "codex":
		return codex.New(), nil
	case "claude":
		return claude.New(), nil
	case "opencode":
		return opencode.New(), nil
	case "gemini":
		return gemini.New(), nil
	case "copilot":
		return copilot.New(), nil
	default:
		return nil, fmt.Errorf("unsupported target %q (supported: codex, claude, opencode, gemini, copilot)", name)
	}
}

func printPlan(cmd *cobra.Command, plan apply.Plan) {
	fmt.Fprintln(cmd.OutOrStdout(), "Plan:")
	if len(plan.Operations) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "  no changes")
	} else {
		for _, op := range plan.Operations {
			fmt.Fprintf(cmd.OutOrStdout(), "  %-7s %s\n", op.Kind, op.Destination)
			if op.Preview != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "          %s\n", op.Preview)
			}
		}
	}
	if len(plan.Diagnostics) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "")
		fmt.Fprintln(cmd.OutOrStdout(), "Diagnostics:")
		for _, diagnostic := range plan.Diagnostics {
			if diagnostic.Path == "" {
				fmt.Fprintf(cmd.OutOrStdout(), "  %s: %s\n", diagnostic.Level, diagnostic.Message)
				continue
			}
			fmt.Fprintf(cmd.OutOrStdout(), "  %s %s: %s\n", diagnostic.Level, diagnostic.Path, diagnostic.Message)
		}
	}
}

func hasPlanConflict(plan apply.Plan) bool {
	for _, op := range plan.Operations {
		if op.Kind == apply.SkipOperation && strings.Contains(strings.ToLower(op.Preview), "conflict") {
			return true
		}
	}
	return false
}

func planDestinations(plan apply.Plan) []string {
	seen := map[string]struct{}{}
	var destinations []string
	for _, op := range plan.Operations {
		if op.Kind == apply.SkipOperation || op.Destination == "" {
			continue
		}
		if _, ok := seen[op.Destination]; ok {
			continue
		}
		seen[op.Destination] = struct{}{}
		destinations = append(destinations, op.Destination)
	}
	return destinations
}

func confirm(cmd *cobra.Command) (bool, error) {
	reader := bufio.NewReader(cmd.InOrStdin())
	answer, err := reader.ReadString('\n')
	if err != nil && len(answer) == 0 {
		return false, err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}

func relativeToProject(projectRoot, path string) string {
	rel, err := filepath.Rel(projectRoot, path)
	if err != nil {
		return path
	}
	if strings.HasPrefix(rel, "..") {
		return path
	}
	return rel
}
