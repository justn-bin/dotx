package claude

import (
	"github.com/bssm-oss/dotx/internal/target"
	"github.com/bssm-oss/dotx/internal/target/simple"
)

func New() target.Target {
	return simple.Adapter{
		TargetName: "claude",
		Markers: []string{
			"CLAUDE.md",
			".claude",
			".claude/settings.json",
		},
		BootstrapReason: "no Claude Code markers found (CLAUDE.md, .claude); preset can still be applied to bootstrap a Claude Code setup",
	}
}
