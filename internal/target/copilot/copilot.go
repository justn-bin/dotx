package copilot

import (
	"github.com/bssm-oss/dotx/internal/target"
	"github.com/bssm-oss/dotx/internal/target/simple"
)

func New() target.Target {
	return simple.Adapter{
		TargetName: "copilot",
		Markers: []string{
			"AGENTS.md",
			".github/copilot-instructions.md",
			".github/instructions",
			".github/agents",
		},
		BootstrapReason: "no GitHub Copilot markers found (AGENTS.md, .github/copilot-instructions.md); preset can still be applied to bootstrap a Copilot setup",
	}
}
