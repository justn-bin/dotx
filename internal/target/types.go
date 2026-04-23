package target

import (
	"github.com/bssm-oss/dotx/internal/apply"
	"github.com/bssm-oss/dotx/internal/profile"
)

type Detection struct {
	Available bool
	Reason    string
}

type Target interface {
	Name() string
	Detect(projectRoot string) Detection
	Plan(p profile.Profile, opts apply.Options) (apply.Plan, error)
}
