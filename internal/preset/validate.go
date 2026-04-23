package preset

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var validPresetName = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9._-]{0,62}[A-Za-z0-9])?$`)

var supportedStrategies = map[string]struct{}{
	StrategyMarkdownSection: {},
	StrategyTomlMerge:       {},
	StrategyJSONMerge:       {},
	StrategyCopyFile:        {},
	StrategyCopyDir:         {},
}

// ValidationError represents one invalid preset field.
type ValidationError struct {
	Path    string
	Message string
}

func (e ValidationError) Error() string {
	return e.Path + ": " + e.Message
}

// ValidationErrors represents multiple validation problems discovered in a preset.
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	msgs := make([]string, 0, len(e))
	for _, err := range e {
		msgs = append(msgs, err.Error())
	}
	return "preset validation failed: " + strings.Join(msgs, "; ")
}

func IsSupportedStrategy(strategy string) bool {
	_, ok := supportedStrategies[strategy]
	return ok
}

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ValidationError{Path: "name", Message: "must not be empty"}
	}
	if !validPresetName.MatchString(name) {
		return ValidationError{Path: "name", Message: "must match [A-Za-z0-9._-] pattern"}
	}
	return nil
}

func Validate(p Preset) error {
	errors := make(ValidationErrors, 0)

	if err := ValidateName(p.Name); err != nil {
		if verr, ok := err.(ValidationError); ok {
			errors = append(errors, verr)
		}
	}
	if strings.TrimSpace(p.Version) == "" {
		errors = append(errors, ValidationError{Path: "version", Message: "must not be empty"})
	}
	if len(p.Targets) == 0 {
		errors = append(errors, ValidationError{Path: "targets", Message: "at least one target is required"})
	}

	for targetName, target := range p.Targets {
		if strings.TrimSpace(targetName) == "" {
			errors = append(errors, ValidationError{Path: "targets", Message: "target name must not be empty"})
		}

		if target.Project == nil && target.Global == nil {
			errors = append(errors, ValidationError{Path: fmt.Sprintf("targets.%s", targetName), Message: "project or global scope is required"})
		}

		if target.Project != nil {
			for _, err := range validateScope("targets."+targetName+".project", target.Project) {
				errors = append(errors, err)
			}
		}

		if target.Global != nil {
			for _, err := range validateScope("targets."+targetName+".global", target.Global) {
				errors = append(errors, err)
			}
		}
	}

	if len(errors) > 0 {
		return errors
	}

	return nil
}

func validateScope(prefix string, scope *Scope) ValidationErrors {
	errors := make(ValidationErrors, 0)
	if scope == nil {
		errors = append(errors, ValidationError{Path: prefix, Message: "scope must not be nil"})
		return errors
	}

	if len(scope.Files) == 0 {
		errors = append(errors, ValidationError{Path: prefix, Message: "at least one file entry is required"})
		return errors
	}

	for i, file := range scope.Files {
		entryPath := fmt.Sprintf("%s.files[%d]", prefix, i)
		if strings.TrimSpace(file.Source) == "" {
			errors = append(errors, ValidationError{Path: entryPath + ".src", Message: "source is required"})
		} else if normalized, err := validateRelativePath(file.Source); err != nil {
			errors = append(errors, ValidationError{Path: entryPath + ".src", Message: err.Error()})
		} else if normalized == "" {
			errors = append(errors, ValidationError{Path: entryPath + ".src", Message: "source is required"})
		}

		if strings.TrimSpace(file.Destination) == "" {
			errors = append(errors, ValidationError{Path: entryPath + ".dest", Message: "destination is required"})
		} else if normalized, err := validateRelativePath(file.Destination); err != nil {
			errors = append(errors, ValidationError{Path: entryPath + ".dest", Message: err.Error()})
		} else if normalized == "" {
			errors = append(errors, ValidationError{Path: entryPath + ".dest", Message: "destination is required"})
		}

		if strings.TrimSpace(file.Strategy) == "" {
			errors = append(errors, ValidationError{Path: entryPath + ".strategy", Message: "strategy is required"})
		} else if _, ok := supportedStrategies[file.Strategy]; !ok {
			errors = append(errors, ValidationError{Path: entryPath + ".strategy", Message: "unsupported strategy: " + file.Strategy})
		}
	}

	return errors
}

func validateRelativePath(raw string) (string, error) {
	candidate := strings.TrimSpace(raw)
	if candidate == "" {
		return "", fmt.Errorf("path is required")
	}

	candidate = filepath.ToSlash(candidate)
	candidate = strings.TrimSuffix(candidate, "/")
	if candidate == "" {
		return "", fmt.Errorf("path is required")
	}
	if strings.Contains(candidate, ":") {
		return "", fmt.Errorf("path must be relative")
	}

	segments := strings.Split(candidate, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return "", fmt.Errorf("path contains invalid segment")
		}
	}

	if strings.HasPrefix(candidate, "/") {
		return "", fmt.Errorf("path must be relative")
	}

	if strings.Contains(candidate, "//") {
		return "", fmt.Errorf("path contains invalid segment")
	}

	return candidate, nil
}

func SupportedStrategies() []string {
	result := make([]string, 0, len(supportedStrategies))
	for strategy := range supportedStrategies {
		result = append(result, strategy)
	}
	sort.Strings(result)
	return result
}
