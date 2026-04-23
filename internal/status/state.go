package status

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/bssm-oss/dotx/internal/apply"
)

const (
	DotxDir       = ".dotx"
	StateFilename = "state.json"
)

var ErrNoState = errors.New("dotx state not found")

type State struct {
	Version  int       `json:"version"`
	Updated  time.Time `json:"updated"`
	Projects []Project `json:"projects"`
}

type Project struct {
	Root    string   `json:"root"`
	Targets []Target `json:"targets,omitempty"`
	Presets []Preset `json:"presets,omitempty"`
	Backups []Backup `json:"backups,omitempty"`
}

type Target struct {
	Name      string `json:"name"`
	Detected  bool   `json:"detected"`
	Reason    string `json:"reason,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type Preset struct {
	Name      string   `json:"name"`
	Target    string   `json:"target"`
	Scope     string   `json:"scope"`
	Files     []string `json:"files,omitempty"`
	BackupID  string   `json:"backupId,omitempty"`
	AppliedAt string   `json:"appliedAt"`
}

type Backup struct {
	ID        string   `json:"id"`
	Path      string   `json:"path"`
	Preset    string   `json:"preset,omitempty"`
	Target    string   `json:"target,omitempty"`
	Scope     string   `json:"scope,omitempty"`
	Files     []string `json:"files,omitempty"`
	CreatedAt string   `json:"createdAt"`
}

type UseRecord struct {
	ProjectRoot string
	PresetName  string
	TargetName  string
	Scope       apply.Scope
	Operations  []apply.Operation
	BackupID    string
	BackupPath  string
	AppliedAt   time.Time
}

func StatePath(projectRoot string) string {
	return filepath.Join(projectRoot, DotxDir, StateFilename)
}

func Load(projectRoot string) (State, error) {
	path := StatePath(projectRoot)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return State{}, ErrNoState
		}
		return State{}, err
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("read dotx state: %w", err)
	}
	return state, nil
}

func LoadOrNew(projectRoot string) (State, error) {
	state, err := Load(projectRoot)
	if err == nil {
		return state, nil
	}
	if errors.Is(err, ErrNoState) {
		return State{Version: 1}, nil
	}
	return State{}, err
}

func Save(projectRoot string, state State) error {
	state.Version = 1
	state.Updated = time.Now().UTC()

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode dotx state: %w", err)
	}
	data = append(data, '\n')

	path := StatePath(projectRoot)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func RecordUse(state State, record UseRecord) State {
	root := cleanRoot(record.ProjectRoot)
	appliedAt := record.AppliedAt
	if appliedAt.IsZero() {
		appliedAt = time.Now().UTC()
	}

	project := state.project(root)
	files := operationDestinations(record.Operations)
	scope := string(record.Scope)
	if scope == "" {
		scope = string(apply.ProjectScope)
	}

	project.Presets = upsertPreset(project.Presets, Preset{
		Name:      record.PresetName,
		Target:    record.TargetName,
		Scope:     scope,
		Files:     files,
		BackupID:  record.BackupID,
		AppliedAt: appliedAt.Format(time.RFC3339),
	})

	if record.BackupID != "" {
		project.Backups = append(project.Backups, Backup{
			ID:        record.BackupID,
			Path:      record.BackupPath,
			Preset:    record.PresetName,
			Target:    record.TargetName,
			Scope:     scope,
			Files:     files,
			CreatedAt: appliedAt.Format(time.RFC3339),
		})
		sortBackups(project.Backups)
	}

	state.setProject(project)
	return state
}

func LastBackup(state State, projectRoot string) (Backup, bool) {
	project, ok := state.findProject(cleanRoot(projectRoot))
	if !ok || len(project.Backups) == 0 {
		return Backup{}, false
	}
	return project.Backups[len(project.Backups)-1], true
}

func RecordTargets(state State, projectRoot string, targets []Target) State {
	project := state.project(cleanRoot(projectRoot))
	project.Targets = targets
	state.setProject(project)
	return state
}

func RecordUndo(state State, projectRoot string, backupID string) State {
	project, ok := state.findProject(cleanRoot(projectRoot))
	if !ok {
		return state
	}

	var removed Backup
	backups := project.Backups[:0]
	for _, backup := range project.Backups {
		if backup.ID != backupID {
			backups = append(backups, backup)
			continue
		}
		removed = backup
	}
	project.Backups = backups

	presets := project.Presets[:0]
	for _, preset := range project.Presets {
		if preset.BackupID != backupID {
			presets = append(presets, preset)
		}
	}
	project.Presets = presets
	if removed.ID != "" {
		for i := len(project.Backups) - 1; i >= 0; i-- {
			backup := project.Backups[i]
			if backup.Preset == removed.Preset && backup.Target == removed.Target && backup.Scope == removed.Scope {
				project.Presets = upsertPreset(project.Presets, Preset{
					Name:      backup.Preset,
					Target:    backup.Target,
					Scope:     backup.Scope,
					Files:     backup.Files,
					BackupID:  backup.ID,
					AppliedAt: backup.CreatedAt,
				})
				break
			}
		}
	}

	state.setProject(project)
	return state
}

func (s State) Project(projectRoot string) (Project, bool) {
	return s.findProject(cleanRoot(projectRoot))
}

func (s State) project(projectRoot string) Project {
	project, ok := s.findProject(projectRoot)
	if ok {
		return project
	}
	return Project{Root: projectRoot}
}

func (s State) findProject(projectRoot string) (Project, bool) {
	for _, project := range s.Projects {
		if cleanRoot(project.Root) == projectRoot {
			return project, true
		}
	}
	return Project{}, false
}

func (s *State) setProject(project Project) {
	project.Root = cleanRoot(project.Root)
	for i := range s.Projects {
		if cleanRoot(s.Projects[i].Root) == project.Root {
			s.Projects[i] = project
			return
		}
	}
	s.Projects = append(s.Projects, project)
	sort.Slice(s.Projects, func(i, j int) bool {
		return s.Projects[i].Root < s.Projects[j].Root
	})
}

func cleanRoot(projectRoot string) string {
	if projectRoot == "" {
		return "."
	}
	abs, err := filepath.Abs(projectRoot)
	if err != nil {
		return filepath.Clean(projectRoot)
	}
	return abs
}

func operationDestinations(operations []apply.Operation) []string {
	seen := map[string]bool{}
	var files []string
	for _, op := range operations {
		if op.Destination == "" || op.Kind == apply.SkipOperation {
			continue
		}
		if seen[op.Destination] {
			continue
		}
		seen[op.Destination] = true
		files = append(files, op.Destination)
	}
	sort.Strings(files)
	return files
}

func upsertPreset(presets []Preset, next Preset) []Preset {
	for i := range presets {
		if presets[i].Name == next.Name && presets[i].Target == next.Target && presets[i].Scope == next.Scope {
			presets[i] = next
			sortPresets(presets)
			return presets
		}
	}
	presets = append(presets, next)
	sortPresets(presets)
	return presets
}

func sortPresets(presets []Preset) {
	sort.Slice(presets, func(i, j int) bool {
		if presets[i].Target != presets[j].Target {
			return presets[i].Target < presets[j].Target
		}
		return presets[i].Name < presets[j].Name
	})
}

func sortBackups(backups []Backup) {
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt < backups[j].CreatedAt
	})
}
