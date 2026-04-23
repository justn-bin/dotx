package profile

type Profile struct {
	Name        string            `yaml:"name" json:"name"`
	Version     string            `yaml:"version" json:"version"`
	Description string            `yaml:"description" json:"description"`
	Author      string            `yaml:"author,omitempty" json:"author,omitempty"`
	Tags        []string          `yaml:"tags,omitempty" json:"tags,omitempty"`
	Targets     map[string]Target `yaml:"targets" json:"targets"`
}

type Target struct {
	Project *Scope `yaml:"project,omitempty" json:"project,omitempty"`
	Global  *Scope `yaml:"global,omitempty" json:"global,omitempty"`
}

type Scope struct {
	Files []File `yaml:"files" json:"files"`
}

type File struct {
	Source      string `yaml:"src" json:"src"`
	Destination string `yaml:"dest" json:"dest"`
	Strategy    string `yaml:"strategy" json:"strategy"`
	Optional    bool   `yaml:"optional,omitempty" json:"optional,omitempty"`
}
