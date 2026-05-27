package cli

import "github.com/jmattheis/goverter"

type Command interface {
	_c()
}

type Generate struct {
	Config *goverter.GenerateConfig
}

type Help struct {
	Usage string
}

type Version struct{}

func (*Help) _c()     { _ = "STUB: not implemented"; return }
func (*Generate) _c() { _ = "STUB: not implemented"; return }
func (*Version) _c()  { _ = "STUB: not implemented"; return }
