package apply

type Scope string

const (
	ProjectScope Scope = "project"
	GlobalScope  Scope = "global"
)

type OperationKind string

const (
	CreateOperation OperationKind = "create"
	UpdateOperation OperationKind = "update"
	MergeOperation  OperationKind = "merge"
	CopyOperation   OperationKind = "copy"
	SkipOperation   OperationKind = "skip"
)

type Strategy string

const (
	MarkdownSectionStrategy Strategy = "markdown-section"
	TOMLMergeStrategy       Strategy = "toml-merge"
	JSONMergeStrategy       Strategy = "json-merge"
	CopyFileStrategy        Strategy = "copy-file"
	CopyDirStrategy         Strategy = "copy-dir"
)

type Operation struct {
	Kind        OperationKind
	Source      string
	Destination string
	Strategy    string
	Preview     string
}

type DiagnosticLevel string

const (
	InfoDiagnostic    DiagnosticLevel = "info"
	WarningDiagnostic DiagnosticLevel = "warning"
	ErrorDiagnostic   DiagnosticLevel = "error"
)

type Diagnostic struct {
	Level   DiagnosticLevel
	Path    string
	Message string
}

type Plan struct {
	PresetName  string
	TargetName  string
	Scope       Scope
	Operations  []Operation
	Diagnostics []Diagnostic
}

type Options struct {
	ProjectRoot string
	Scope       Scope
	DryRun      bool
	Yes         bool
}
