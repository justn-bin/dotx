package codex

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/profile"
	"github.com/bssm-oss/dotx/internal/target"
)

const targetName = "codex"

type Adapter struct{}

func New() target.Target {
	return &Adapter{}
}

func (_ Adapter) Name() string {
	return targetName
}

func (_ Adapter) Detect(projectRoot string) target.Detection {
	projectRoot = strings.TrimSpace(projectRoot)
	if projectRoot == "" {
		return target.Detection{
			Available: false,
			Reason:    "project root is empty",
		}
	}

	candidates := []string{
		"AGENTS.md",
		".codex",
		filepath.Join(".agents", "skills"),
	}

	for _, candidate := range candidates {
		_, err := os.Stat(filepath.Join(projectRoot, candidate))
		if err == nil {
			return target.Detection{
				Available: true,
				Reason:    fmt.Sprintf("detected Codex project marker: %s", candidate),
			}
		}
	}

	return target.Detection{
		Available: false,
		Reason:    "no Codex markers found (AGENTS.md, .codex, .agents/skills); profile can still be applied to bootstrap a Codex setup",
	}
}

func (_ Adapter) Plan(p profile.Profile, opts apply.Options) (apply.Plan, error) {
	plan := apply.Plan{
		ProfileName: p.Name,
		TargetName:  targetName,
		Scope:       opts.Scope,
	}
	if plan.Scope == "" {
		plan.Scope = apply.ProjectScope
	}

	if opts.ProjectRoot == "" {
		return plan, errors.New("project root is required")
	}

	if plan.Scope != apply.ProjectScope {
		return plan, fmt.Errorf("unsupported scope %q for target %q, only project scope is supported", plan.Scope, targetName)
	}

	cfg, ok := p.Targets[targetName]
	if !ok || cfg.Project == nil {
		return plan, fmt.Errorf("profile %q does not define codex project files", p.Name)
	}

	for _, file := range cfg.Project.Files {
		if strings.TrimSpace(file.Source) == "" {
			plan.Diagnostics = append(plan.Diagnostics, apply.Diagnostic{
				Level:   apply.WarningDiagnostic,
				Path:    file.Destination,
				Message: "skipping codex file entry with empty src",
			})
			continue
		}
		if strings.TrimSpace(file.Destination) == "" {
			plan.Diagnostics = append(plan.Diagnostics, apply.Diagnostic{
				Level:   apply.WarningDiagnostic,
				Path:    file.Source,
				Message: "skipping codex file entry with empty dest",
			})
			continue
		}

		switch file.Strategy {
		case "markdown-section":
			kind := apply.CreateOperation
			preview := "create dotx-managed section"
			if existsInProject(opts.ProjectRoot, file.Destination) {
				kind = apply.UpdateOperation
				preview = fmt.Sprintf("replace managed section: profile=%s target=%s", p.Name, targetName)
			}
			plan.Operations = append(plan.Operations, apply.Operation{
				Kind:        kind,
				Source:      file.Source,
				Destination: filepath.Clean(file.Destination),
				Strategy:    file.Strategy,
				Preview:     preview,
			})
		case "toml-merge":
			plan.Operations = append(plan.Operations, apply.Operation{
				Kind:        apply.MergeOperation,
				Source:      file.Source,
				Destination: filepath.Clean(file.Destination),
				Strategy:    file.Strategy,
				Preview:     "merge toml with existing content",
			})
		case "copy-file", "copy-dir":
			if existsInProject(opts.ProjectRoot, file.Destination) {
				plan.Operations = append(plan.Operations, apply.Operation{
					Kind:        apply.SkipOperation,
					Source:      file.Source,
					Destination: filepath.Clean(file.Destination),
					Strategy:    file.Strategy,
					Preview:     "conflict: destination exists and is not dotx-managed",
				})
				continue
			}
			plan.Operations = append(plan.Operations, apply.Operation{
				Kind:        apply.CopyOperation,
				Source:      file.Source,
				Destination: filepath.Clean(file.Destination),
				Strategy:    file.Strategy,
				Preview:     "copy profile source to destination",
			})
		default:
			plan.Diagnostics = append(plan.Diagnostics, apply.Diagnostic{
				Level:   apply.WarningDiagnostic,
				Path:    file.Destination,
				Message: fmt.Sprintf("unsupported strategy %q for %s target; skipping", file.Strategy, targetName),
			})
		}
	}

	return plan, nil
}

func existsInProject(projectRoot, destination string) bool {
	_, err := os.Stat(filepath.Join(projectRoot, filepath.FromSlash(destination)))
	return err == nil
}
