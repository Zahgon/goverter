package xtype

import (
	"go/types"

	"github.com/jmattheis/goverter/enum"
)

type Enum struct {
	enum.Enum
	OK bool
}

func (t *Type) Enum(cfg *enum.Config) *Enum { _ = "STUB: not implemented"; return nil }

func loadEnum(t *types.Named, cfg *enum.Config) *Enum { _ = "STUB: not implemented"; return nil }

func (e Enum) SortedMembers() []string { _ = "STUB: not implemented"; return nil }

var disabled = &Enum{OK: false}
