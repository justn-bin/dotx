package codex

import (
	"github.com/bssm-oss/dotx/internal/target"
	"github.com/bssm-oss/dotx/internal/target/simple"
)

func New() target.Target {
	return simple.Adapter{
		TargetName: "codex",
		Markers: []string{
			"AGENTS.md",
			".codex",
			".agents/skills",
		},
		BootstrapReason: "no Codex markers found (AGENTS.md, .codex, .agents/skills); preset can still be applied to bootstrap a Codex setup",
	}
}
