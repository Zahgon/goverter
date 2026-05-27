package builder

import "github.com/dave/jennifer/jen"

type ErrorPath []ErrorElement

func (e ErrorPath) WrapErrors(errStmt *jen.Statement) *jen.Statement {
	_ = "STUB: not implemented"
	return nil
}

func (e ErrorPath) WrapErrorsUsing(pkg string, errStmt *jen.Statement) *jen.Statement {
	_ = "STUB: not implemented"
	return nil
}

func (e ErrorPath) Index(code *jen.Statement) ErrorPath {
	_ = "STUB: not implemented"
	return *new(ErrorPath)
}
func (e ErrorPath) Key(code *jen.Statement) ErrorPath {
	_ = "STUB: not implemented"
	return *new(ErrorPath)
}
func (e ErrorPath) Field(name string) ErrorPath { _ = "STUB: not implemented"; return *new(ErrorPath) }

type ErrorElement interface{ _elm() }

type (
	errElmIndex struct{ stmt *jen.Statement }
	errElmKey   struct{ stmt *jen.Statement }
	errElmField string
)

func (errElmKey) _elm()   { _ = "STUB: not implemented"; return }
func (errElmIndex) _elm() { _ = "STUB: not implemented"; return }
func (errElmField) _elm() { _ = "STUB: not implemented"; return }
