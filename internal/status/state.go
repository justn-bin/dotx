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
	Root     string    `json:"root"`
	Targets  []Target  `json:"targets,omitempty"`
	Profiles []Profile `json:"profiles,omitempty"`
	Backups  []Backup  `json:"backups,omitempty"`
}

type Target struct {
	Name      string `json:"name"`
	Detected  bool   `json:"detected"`
	Reason    string `json:"reason,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type Profile struct {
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
	Profile   string   `json:"profile,omitempty"`
	Target    string   `json:"target,omitempty"`
	Scope     string   `json:"scope,omitempty"`
	Files     []string `json:"files,omitempty"`
	CreatedAt string   `json:"createdAt"`
}

type ApplyRecord struct {
	ProjectRoot string
	ProfileName string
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

func RecordApply(state State, record ApplyRecord) State {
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

	project.Profiles = upsertProfile(project.Profiles, Profile{
		Name:      record.ProfileName,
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
			Profile:   record.ProfileName,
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

func upsertProfile(profiles []Profile, next Profile) []Profile {
	for i := range profiles {
		if profiles[i].Name == next.Name && profiles[i].Target == next.Target && profiles[i].Scope == next.Scope {
			profiles[i] = next
			sortProfiles(profiles)
			return profiles
		}
	}
	profiles = append(profiles, next)
	sortProfiles(profiles)
	return profiles
}

func sortProfiles(profiles []Profile) {
	sort.Slice(profiles, func(i, j int) bool {
		if profiles[i].Target != profiles[j].Target {
			return profiles[i].Target < profiles[j].Target
		}
		return profiles[i].Name < profiles[j].Name
	})
}

func sortBackups(backups []Backup) {
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt < backups[j].CreatedAt
	})
}
