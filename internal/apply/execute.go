package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bssm-oss/dotx/internal/merge"
)

type ExecuteOptions struct {
	ProjectRoot string
	SourceRoot  string
}

func ExecutePlan(plan Plan, opts ExecuteOptions) ([]Operation, error) {
	if strings.TrimSpace(opts.ProjectRoot) == "" {
		return nil, fmt.Errorf("project root is required")
	}
	if strings.TrimSpace(opts.SourceRoot) == "" {
		return nil, fmt.Errorf("source root is required")
	}

	for _, op := range plan.Operations {
		if op.Kind == SkipOperation && strings.Contains(strings.ToLower(op.Preview), "conflict") {
			return nil, fmt.Errorf("plan has unresolved conflict at %s: %s", op.Destination, op.Preview)
		}
	}

	results := make([]Operation, 0, len(plan.Operations))
	for _, op := range plan.Operations {
		result, err := executeOperation(plan, opts, op)
		if err != nil {
			return results, err
		}
		results = append(results, result...)
	}
	return results, nil
}

func executeOperation(plan Plan, opts ExecuteOptions, op Operation) ([]Operation, error) {
	if op.Kind == SkipOperation {
		return []Operation{op}, nil
	}

	sourcePath, err := joinInside(opts.SourceRoot, op.Source)
	if err != nil {
		return nil, err
	}
	destinationPath, err := joinInside(opts.ProjectRoot, op.Destination)
	if err != nil {
		return nil, err
	}

	switch Strategy(op.Strategy) {
	case MarkdownSectionStrategy:
		result, err := executeMarkdownSection(plan, sourcePath, destinationPath, op)
		if err != nil {
			return nil, err
		}
		return []Operation{result}, nil
	case TOMLMergeStrategy:
		result, err := executeTOMLMerge(sourcePath, destinationPath, op)
		if err != nil {
			return nil, err
		}
		return []Operation{result}, nil
	case JSONMergeStrategy:
		result, err := executeJSONMerge(sourcePath, destinationPath, op)
		if err != nil {
			return nil, err
		}
		return []Operation{result}, nil
	case CopyFileStrategy:
		result, err := CopyFile(sourcePath, destinationPath, false)
		result.Source = op.Source
		result.Destination = op.Destination
		result.Strategy = op.Strategy
		if result.Kind == SkipOperation && result.Preview == "" {
			result.Kind = op.Kind
			result.Preview = "already up to date"
		}
		if err != nil {
			return []Operation{result}, err
		}
		return []Operation{result}, nil
	case CopyDirStrategy:
		results, err := CopyDirectory(sourcePath, destinationPath, false)
		if err != nil {
			return nil, err
		}
		for _, result := range results {
			if result.Kind == SkipOperation && strings.Contains(strings.ToLower(result.Preview), "conflict") {
				return results, fmt.Errorf("copy-dir conflict under %s: %s", op.Destination, result.Preview)
			}
		}
		return []Operation{op}, nil
	default:
		return nil, fmt.Errorf("unsupported strategy %q", op.Strategy)
	}
}

func executeMarkdownSection(plan Plan, sourcePath, destinationPath string, op Operation) (Operation, error) {
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return Operation{}, err
	}
	destination, err := readExisting(destinationPath)
	if err != nil {
		return Operation{}, err
	}

	merged, changed, err := merge.MergeMarkdownSection(destination, source, plan.PresetName, plan.TargetName)
	if err != nil {
		return Operation{}, err
	}
	if !changed {
		op.Preview = "already up to date"
		return op, nil
	}
	if err := writeFile(destinationPath, merged); err != nil {
		return Operation{}, err
	}
	return op, nil
}

func executeTOMLMerge(sourcePath, destinationPath string, op Operation) (Operation, error) {
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return Operation{}, err
	}
	destination, err := readExisting(destinationPath)
	if err != nil {
		return Operation{}, err
	}

	merged, changed, err := merge.MergeTOML(destination, source)
	if err != nil {
		return Operation{}, err
	}
	if !changed {
		op.Preview = "already up to date"
		return op, nil
	}
	if err := writeFile(destinationPath, merged); err != nil {
		return Operation{}, err
	}
	return op, nil
}

func executeJSONMerge(sourcePath, destinationPath string, op Operation) (Operation, error) {
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return Operation{}, err
	}
	destination, err := readExisting(destinationPath)
	if err != nil {
		return Operation{}, err
	}

	merged, changed, err := merge.MergeJSON(destination, source)
	if err != nil {
		return Operation{}, err
	}
	if !changed {
		op.Preview = "already up to date"
		return op, nil
	}
	if err := writeFile(destinationPath, merged); err != nil {
		return Operation{}, err
	}
	return op, nil
}

func readExisting(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return data, nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func joinInside(root, relative string) (string, error) {
	if strings.TrimSpace(relative) == "" {
		return "", fmt.Errorf("relative path is required")
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == "." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || clean == ".." {
		return "", fmt.Errorf("path must stay inside root: %s", relative)
	}
	return filepath.Join(root, clean), nil
}
