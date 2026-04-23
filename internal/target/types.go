package target

import (
	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/preset"
)

type Detection struct {
	Available bool
	Reason    string
}

type Target interface {
	Name() string
	Detect(projectRoot string) Detection
	Plan(p preset.Preset, opts apply.Options) (apply.Plan, error)
}
