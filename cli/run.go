package cli

import (
	"github.com/jmattheis/goverter/enum"
)

type RunOpts struct {
	EnumTransformers map[string]enum.Transformer
}

// Run runs the goverter cli with the given args and customizations.
func Run(args []string, opts RunOpts) { _ = "STUB: not implemented"; return }
