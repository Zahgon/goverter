package builder

import (
	"go/types"

	"github.com/dave/jennifer/jen"
	"github.com/jmattheis/goverter/config"
	"github.com/jmattheis/goverter/method"
	"github.com/jmattheis/goverter/namer"
	"github.com/jmattheis/goverter/xtype"
)

// Builder builds converter implementations, and can decide if it can handle the given type.
type Builder interface {
	// Matches returns true, if the builder can create handle the given types.
	Matches(ctx *MethodContext, source, target *xtype.Type) bool

	// Build creates conversion source code for the given source and target type.
	Build(gen Generator,
		ctx *MethodContext,
		sourceID *xtype.JenID,
		source, target *xtype.Type,
		path ErrorPath) ([]jen.Code, *xtype.JenID, *Error)

	// Assign creates conversion source code for the given source and target type and assigns it.
	Assign(gen Generator,
		ctx *MethodContext,
		assignTo *AssignTo,
		sourceID *xtype.JenID,
		source, target *xtype.Type,
		path ErrorPath) ([]jen.Code, *Error)
}

// Generator checks all existing builders if they can create a conversion implementations for the given source and target type
// If no one Builder#Matches then, an error is returned.
type Generator interface {
	Build(
		ctx *MethodContext,
		sourceID *xtype.JenID,
		source, target *xtype.Type,
		path ErrorPath) ([]jen.Code, *xtype.JenID, *Error)

	Assign(ctx *MethodContext,
		assignTo *AssignTo,
		sourceID *xtype.JenID,
		source, target *xtype.Type,
		path ErrorPath) ([]jen.Code, *Error)

	CallMethod(
		ctx *MethodContext,
		method *method.Definition,
		sourceID *xtype.JenID,
		source, target *xtype.Type,
		path ErrorPath) ([]jen.Code, *xtype.JenID, *Error)

	ReturnError(ctx *MethodContext,
		path ErrorPath,
		id *jen.Statement) (jen.Code, bool)
}

// MethodContext exposes information for the current method.
type MethodContext struct {
	*namer.Namer
	Conf              *config.Method
	FieldsTarget      string
	OutputPackagePath string
	UseConstructor    bool
	Signature         xtype.Signature
	TargetType        *xtype.Type
	HasMethod         func(*MethodContext, types.Type, types.Type) bool
	SeenNamed         map[string]struct{}

	IndexID method.IndexID
	Context map[string]*xtype.JenID

	AvailableContext map[string]*xtype.Type

	TargetVar *jen.Statement
}

func (ctx *MethodContext) HasSeen(source *xtype.Type) bool { _ = "STUB: not implemented"; return false }

func (ctx *MethodContext) MarkSeen(source *xtype.Type) { _ = "STUB: not implemented"; return }

func (ctx *MethodContext) SetErrorTargetVar(m *jen.Statement) { _ = "STUB: not implemented"; return }

func (ctx *MethodContext) Field(target *xtype.Type, name string) *config.FieldMapping {
	_ = "STUB: not implemented"
	return nil
}

func (ctx *MethodContext) DefinedFields(target *xtype.Type) map[string]struct{} {
	_ = "STUB: not implemented"
	return nil
}

func (ctx *MethodContext) DefinedEnumFields(target *xtype.Type) map[string]struct{} {
	_ = "STUB: not implemented"
	return nil
}

var (
	emptyMapping *config.FieldMapping = &config.FieldMapping{}
	emptyFields                       = map[string]struct{}{}
)
