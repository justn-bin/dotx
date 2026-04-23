package cli

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/bssm-oss/dotx/internal/status"
	"github.com/bssm-oss/dotx/internal/target/claude"
	"github.com/bssm-oss/dotx/internal/target/codex"
	"github.com/bssm-oss/dotx/internal/target/copilot"
	"github.com/bssm-oss/dotx/internal/target/gemini"
	"github.com/bssm-oss/dotx/internal/target/opencode"
	"github.com/bssm-oss/dotx/internal/ui"
	"github.com/spf13/cobra"
)

func NewStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show detected targets and active preset state",
		Long:  "Display current project scope and the available/active targets.",
		Args:  cobra.NoArgs,
		RunE:  runStatus,
	}
}

func runStatus(cmd *cobra.Command, _ []string) error {
	projectRoot, err := os.Getwd()
	if err != nil {
		return err
	}

	state, err := status.Load(projectRoot)
	if err != nil {
		if !errors.Is(err, status.ErrNoState) {
			return err
		}
		state = status.State{Version: 1}
	}

	project, ok := state.Project(projectRoot)
	if !ok {
		project = status.Project{Root: projectRoot}
	}
	project.Targets = detectTargets(projectRoot)

	return ui.RenderStatus(cmd.OutOrStdout(), ui.StatusView{
		ProjectName: filepath.Base(projectRoot),
		Project:     project,
	})
}

func detectTargets(projectRoot string) []status.Target {
	now := time.Now().UTC().Format(time.RFC3339)
	codexDetection := codex.New().Detect(projectRoot)
	claudeDetection := claude.New().Detect(projectRoot)
	opencodeDetection := opencode.New().Detect(projectRoot)
	geminiDetection := gemini.New().Detect(projectRoot)
	copilotDetection := copilot.New().Detect(projectRoot)
	return []status.Target{
		{
			Name:      "codex",
			Detected:  codexDetection.Available,
			Reason:    codexDetection.Reason,
			UpdatedAt: now,
		},
		{
			Name:      "claude",
			Detected:  claudeDetection.Available,
			Reason:    claudeDetection.Reason,
			UpdatedAt: now,
		},
		{
			Name:      "opencode",
			Detected:  opencodeDetection.Available,
			Reason:    opencodeDetection.Reason,
			UpdatedAt: now,
		},
		{
			Name:      "gemini",
			Detected:  geminiDetection.Available,
			Reason:    geminiDetection.Reason,
			UpdatedAt: now,
		},
		{
			Name:      "copilot",
			Detected:  copilotDetection.Available,
			Reason:    copilotDetection.Reason,
			UpdatedAt: now,
		},
	}
}
