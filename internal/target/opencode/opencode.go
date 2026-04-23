package opencode

import (
	"github.com/bssm-oss/dotx/internal/target"
	"github.com/bssm-oss/dotx/internal/target/simple"
)

func New() target.Target {
	return simple.Adapter{
		TargetName: "opencode",
		Markers: []string{
			"AGENTS.md",
			"opencode.json",
			".opencode",
			".opencode/skills",
		},
		BootstrapReason: "no OpenCode markers found (AGENTS.md, opencode.json, .opencode); preset can still be applied to bootstrap an OpenCode setup",
	}
}
