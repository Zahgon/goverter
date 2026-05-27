package generator

import (
	"go/types"

	"github.com/dave/jennifer/jen"
	"github.com/jmattheis/goverter/builder"
	"github.com/jmattheis/goverter/config"
	"github.com/jmattheis/goverter/method"
	"github.com/jmattheis/goverter/namer"
	"github.com/jmattheis/goverter/xtype"
)

type generatedMethod struct {
	*config.Method

	Explicit bool
	Dirty    bool

	OriginPath []method.IndexID
	Jen        jen.Code

	IndexID method.IndexID
}

type generator struct {
	namer  *namer.Namer
	conf   *config.Converter
	lookup *method.Index[generatedMethod]
	extend *method.Index[method.Definition]
}

func (g *generator) getGenMethods() []*generatedMethod { _ = "STUB: not implemented"; return nil }

func (g *generator) buildMethods(f *jen.File) error { _ = "STUB: not implemented"; return nil }

func (g *generator) buildDirtyMethods() error { _ = "STUB: not implemented"; return nil }

func (g *generator) anyDirty() bool { _ = "STUB: not implemented"; return false }

func (g *generator) appendGenerated(f *jen.File) { _ = "STUB: not implemented"; return }

func (g *generator) buildMethod(genMethod *generatedMethod, context map[string]*xtype.Type) *builder.Error {
	_ = "STUB: not implemented"
	return nil
}

func (g *generator) buildNoLookup(ctx *builder.MethodContext, sourceID *xtype.JenID, source, target *xtype.Type, errPath builder.ErrorPath) ([]jen.Code, *xtype.JenID, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (g *generator) assignNoLookup(ctx *builder.MethodContext, assignTo *builder.AssignTo, sourceID *xtype.JenID, source, target *xtype.Type, errPath builder.ErrorPath) ([]jen.Code, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (g *generator) convertTo(ctx *builder.MethodContext, assignTo *builder.AssignTo, sourceID *xtype.JenID, source, target *xtype.Type, errPath builder.ErrorPath) ([]jen.Code, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (g *generator) CallMethod(
	ctx *builder.MethodContext,
	definition *method.Definition,
	sourceID *xtype.JenID,
	source, target *xtype.Type,
	errPath builder.ErrorPath,
) ([]jen.Code, *xtype.JenID, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (g *generator) ReturnError(ctx *builder.MethodContext, errPath builder.ErrorPath, id *jen.Statement) (jen.Code, bool) {
	_ = "STUB: not implemented"
	return *new(jen.Code), false
}

func (g *generator) requireContext(ctx *builder.MethodContext, need *xtype.Type) bool {
	_ = "STUB: not implemented"
	return false
}

func (g *generator) delegateMethod(
	ctx *builder.MethodContext,
	delegateTo *method.Definition,
	sourceID *xtype.JenID,
) (*jen.Statement, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// wrap invokes the error wrapper if feature is enabled.
func (g *generator) wrap(ctx *builder.MethodContext, errPath builder.ErrorPath, errStmt *jen.Statement) *jen.Statement {
	_ = "STUB: not implemented"
	return nil
}

// Build builds an implementation for the given source and target type, or uses an existing method for it.
func (g *generator) Build(
	ctx *builder.MethodContext,
	sourceID *xtype.JenID,
	source, target *xtype.Type,
	errPath builder.ErrorPath,
) ([]jen.Code, *xtype.JenID, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Assign builds an implementation for the given source and target type, or uses an existing method for it.
func (g *generator) Assign(
	ctx *builder.MethodContext,
	assignTo *builder.AssignTo,
	sourceID *xtype.JenID,
	source, target *xtype.Type,
	errPath builder.ErrorPath,
) ([]jen.Code, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (g generator) callExisting(
	ctx *builder.MethodContext,
	sourceID *xtype.JenID,
	source, target *xtype.Type,
	errPath builder.ErrorPath,
) ([]jen.Code, *xtype.JenID, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (g *generator) shouldCreateSubMethod(ctx *builder.MethodContext, source, target *xtype.Type) bool {
	_ = "STUB: not implemented"
	return false
}

// This checks if we are currently inside the generation of one of the following combinations.
// *Source -> Target
//  Source -> *Target
// *Source -> *Target

func (g *generator) createSubMethod(ctx *builder.MethodContext, sourceID *xtype.JenID, source, target *xtype.Type, errPAth builder.ErrorPath) ([]jen.Code, *xtype.JenID, *builder.Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (g *generator) hasMethod(ctx *builder.MethodContext, source, target types.Type) bool {
	_ = "STUB: not implemented"
	return false
}

func (g *generator) getOverlappingStructDefinition(ctx *builder.MethodContext, source, target *xtype.Type) *builder.Error {
	_ = "STUB: not implemented"
	return nil
}

func typeMismatch(source, target *xtype.Type) *builder.Error { _ = "STUB: not implemented"; return nil }

func (g *generator) qualMethod(m *method.Definition) *jen.Statement {
	_ = "STUB: not implemented"
	return nil
}
