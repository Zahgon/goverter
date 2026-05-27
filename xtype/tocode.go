package xtype

import (
	"go/types"

	"github.com/dave/jennifer/jen"
)

func toCode(t types.Type) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toChan(t *types.Chan) *jen.Statement { _ = "STUB: not implemented"; return nil }

// chan (<-chan T) requires parentheses

func toCodeInterface(t *types.Interface) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toCodeFunc(t *types.Func) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toCodeSignature(t *types.Signature) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toCodeNamed(t *types.Named) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toCodeObj(obj types.Object) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toCodeStruct(t *types.Struct) *jen.Statement { _ = "STUB: not implemented"; return nil }

func toCodeBasic(t types.BasicKind) *jen.Statement { _ = "STUB: not implemented"; return nil }
