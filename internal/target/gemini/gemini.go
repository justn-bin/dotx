package gemini

import (
	"github.com/bssm-oss/dotx/internal/target"
	"github.com/bssm-oss/dotx/internal/target/simple"
)

func New() target.Target {
	return simple.Adapter{
		TargetName: "gemini",
		Markers: []string{
			"GEMINI.md",
			".gemini",
			".gemini/settings.json",
			".gemini/commands",
			".gemini/agents",
		},
		BootstrapReason: "no Gemini CLI markers found (GEMINI.md, .gemini); preset can still be applied to bootstrap a Gemini CLI setup",
	}
}
