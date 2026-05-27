package builder

import (
	"github.com/dave/jennifer/jen"
	"github.com/jmattheis/goverter/xtype"
)

type AssignTo struct {
	Stmt   *jen.Statement
	Must   bool
	Update bool
}

func AssignOf(s *jen.Statement) *AssignTo { _ = "STUB: not implemented"; return nil }

func (a *AssignTo) WithIndex(s *jen.Statement) *AssignTo { _ = "STUB: not implemented"; return nil }

func (a *AssignTo) MustAssign() *AssignTo { _ = "STUB: not implemented"; return nil }

func (a *AssignTo) WithStmt(s *jen.Statement) *AssignTo { _ = "STUB: not implemented"; return nil }

func (a *AssignTo) WithUpdate(update bool) *AssignTo { _ = "STUB: not implemented"; return nil }

func ToAssignable(assignTo *AssignTo) func(stmt []jen.Code, nextID *xtype.JenID, err *Error) ([]jen.Code, *Error) {
	_ = "STUB: not implemented"
	return nil
}

func AssignByBuild(b Builder, gen Generator, ctx *MethodContext, assignTo *AssignTo, sourceID *xtype.JenID, source, target *xtype.Type, errPath ErrorPath) ([]jen.Code, *Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func BuildByAssign(b Builder, gen Generator, ctx *MethodContext, sourceID *xtype.JenID, source, target *xtype.Type, path ErrorPath) ([]jen.Code, *xtype.JenID, *Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}
