package simple

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
	"github.com/bssm-oss/dotx/internal/target"
)

type Adapter struct {
	TargetName      string
	Markers         []string
	BootstrapReason string
}

func (a Adapter) Name() string {
	return a.TargetName
}

func (a Adapter) Detect(projectRoot string) target.Detection {
	projectRoot = strings.TrimSpace(projectRoot)
	if projectRoot == "" {
		return target.Detection{Available: false, Reason: "project root is empty"}
	}

	for _, marker := range a.Markers {
		_, err := os.Stat(filepath.Join(projectRoot, filepath.FromSlash(marker)))
		if err == nil {
			return target.Detection{
				Available: true,
				Reason:    fmt.Sprintf("detected %s project marker: %s", displayTarget(a.TargetName), marker),
			}
		}
	}

	reason := a.BootstrapReason
	if reason == "" {
		reason = fmt.Sprintf("no %s markers found; preset can still be applied to bootstrap setup", a.TargetName)
	}
	return target.Detection{Available: false, Reason: reason}
}

func (a Adapter) Plan(p preset.Preset, opts apply.Options) (apply.Plan, error) {
	plan := apply.Plan{
		PresetName: p.Name,
		TargetName: a.TargetName,
		Scope:      opts.Scope,
	}
	if plan.Scope == "" {
		plan.Scope = apply.ProjectScope
	}

	if opts.ProjectRoot == "" {
		return plan, errors.New("project root is required")
	}
	if plan.Scope != apply.ProjectScope {
		return plan, fmt.Errorf("unsupported scope %q for target %q, only project scope is supported", plan.Scope, a.TargetName)
	}

	cfg, ok := p.Targets[a.TargetName]
	if !ok || cfg.Project == nil {
		return plan, fmt.Errorf("preset %q does not define %s project files", p.Name, a.TargetName)
	}

	for _, file := range cfg.Project.Files {
		appendFileOperation(&plan, opts.ProjectRoot, p.Name, a.TargetName, file)
	}
	return plan, nil
}

func appendFileOperation(plan *apply.Plan, projectRoot, presetName, targetName string, file preset.File) {
	if strings.TrimSpace(file.Source) == "" {
		plan.Diagnostics = append(plan.Diagnostics, apply.Diagnostic{
			Level:   apply.WarningDiagnostic,
			Path:    file.Destination,
			Message: fmt.Sprintf("skipping %s file entry with empty src", targetName),
		})
		return
	}
	if strings.TrimSpace(file.Destination) == "" {
		plan.Diagnostics = append(plan.Diagnostics, apply.Diagnostic{
			Level:   apply.WarningDiagnostic,
			Path:    file.Source,
			Message: fmt.Sprintf("skipping %s file entry with empty dest", targetName),
		})
		return
	}

	switch file.Strategy {
	case preset.StrategyMarkdownSection:
		kind := apply.CreateOperation
		preview := "create dotx-managed section"
		if existsInProject(projectRoot, file.Destination) {
			kind = apply.UpdateOperation
			preview = fmt.Sprintf("replace managed section: preset=%s target=%s", presetName, targetName)
		}
		plan.Operations = append(plan.Operations, apply.Operation{
			Kind:        kind,
			Source:      file.Source,
			Destination: filepath.Clean(file.Destination),
			Strategy:    file.Strategy,
			Preview:     preview,
		})
	case preset.StrategyTomlMerge:
		plan.Operations = append(plan.Operations, mergeOperation(file, apply.MergeOperation, "merge toml with existing content"))
	case preset.StrategyJSONMerge:
		plan.Operations = append(plan.Operations, mergeOperation(file, apply.MergeOperation, "merge json with existing content"))
	case preset.StrategyCopyFile, preset.StrategyCopyDir:
		preview := "copy preset source to destination"
		if existsInProject(projectRoot, file.Destination) {
			preview = "copy preset source to destination if safe"
		}
		plan.Operations = append(plan.Operations, apply.Operation{
			Kind:        apply.CopyOperation,
			Source:      file.Source,
			Destination: filepath.Clean(file.Destination),
			Strategy:    file.Strategy,
			Preview:     preview,
		})
	default:
		plan.Diagnostics = append(plan.Diagnostics, apply.Diagnostic{
			Level:   apply.WarningDiagnostic,
			Path:    file.Destination,
			Message: fmt.Sprintf("unsupported strategy %q for %s target; skipping", file.Strategy, targetName),
		})
	}
}

func mergeOperation(file preset.File, kind apply.OperationKind, preview string) apply.Operation {
	return apply.Operation{
		Kind:        kind,
		Source:      file.Source,
		Destination: filepath.Clean(file.Destination),
		Strategy:    file.Strategy,
		Preview:     preview,
	}
}

func existsInProject(projectRoot, destination string) bool {
	_, err := os.Stat(filepath.Join(projectRoot, filepath.FromSlash(destination)))
	return err == nil
}

func displayTarget(targetName string) string {
	switch targetName {
	case "claude":
		return "Claude Code"
	case "opencode":
		return "OpenCode"
	case "gemini":
		return "Gemini CLI"
	case "copilot":
		return "GitHub Copilot"
	default:
		return targetName
	}
}
