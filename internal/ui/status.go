package ui

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/bssm-oss/dotx/internal/status"
)

type StatusView struct {
	ProjectName string
	Project     status.Project
}

func RenderStatus(w io.Writer, view StatusView) error {
	projectName := view.ProjectName
	if projectName == "" {
		projectName = filepath.Base(view.Project.Root)
	}
	if projectName == "." || projectName == string(filepath.Separator) {
		projectName = view.Project.Root
	}

	if _, err := fmt.Fprintf(w, "Project: %s\n\n", projectName); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w, "Detected targets:"); err != nil {
		return err
	}
	if len(view.Project.Targets) == 0 {
		if _, err := fmt.Fprintln(w, "  none recorded"); err != nil {
			return err
		}
	} else {
		for _, target := range view.Project.Targets {
			state := "not configured"
			if target.Detected {
				state = "available"
			}
			name := displayName(target.Name)
			if _, err := fmt.Fprintf(w, "  %-9s %s\n", name, state); err != nil {
				return err
			}
		}
	}

	if _, err := fmt.Fprintln(w, "\nActive presets:"); err != nil {
		return err
	}
	if len(view.Project.Presets) == 0 {
		_, err := fmt.Fprintln(w, "  none")
		return err
	}

	for _, preset := range view.Project.Presets {
		if _, err := fmt.Fprintf(w, "  %s -> %s\n", preset.Name, preset.Target); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    files: %d\n", len(preset.Files)); err != nil {
			return err
		}
		backupState := "none"
		if preset.BackupID != "" {
			backupState = "available"
		}
		if _, err := fmt.Fprintf(w, "    backup: %s\n", backupState); err != nil {
			return err
		}
	}
	return nil
}

func displayName(name string) string {
	switch strings.ToLower(name) {
	case "codex":
		return "Codex"
	case "claude":
		return "Claude"
	case "opencode":
		return "OpenCode"
	case "gemini":
		return "Gemini"
	case "copilot":
		return "Copilot"
	default:
		if name == "" {
			return "Unknown"
		}
		return strings.ToUpper(name[:1]) + name[1:]
	}
}
