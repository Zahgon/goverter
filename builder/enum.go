package builder

import (
	"github.com/dave/jennifer/jen"
	"github.com/jmattheis/goverter/config"
	"github.com/jmattheis/goverter/xtype"
)

// Basic handles basic data types.
type Enum struct{}

// Matches returns true, if the builder can create handle the given types.
func (*Enum) Matches(ctx *MethodContext, source, target *xtype.Type) bool {
	_ = "STUB: not implemented"
	return false
}

func isEnum(ctx *MethodContext, source, target *xtype.Type) bool {
	_ = "STUB: not implemented"
	return false
}

// Build creates conversion source code for the given source and target type.
func (*Enum) Build(gen Generator, ctx *MethodContext, sourceID *xtype.JenID, source, target *xtype.Type, path ErrorPath) ([]jen.Code, *xtype.JenID, *Error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (s *Enum) Assign(gen Generator, ctx *MethodContext, assignTo *AssignTo, sourceID *xtype.JenID, source, target *xtype.Type, path ErrorPath) ([]jen.Code, *Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func caseAction(gen Generator, ctx *MethodContext, nameVar *jen.Statement, target *xtype.Type, targetEnum *xtype.Enum, targetName string, sourceID *xtype.JenID, errPath ErrorPath) (jen.Code, *Error) {
	_ = "STUB: not implemented"
	return *new(jen.Code), nil
}

func executeTransformers(transformers []config.ConfiguredTransformer, source, target *xtype.Type, sourceEnum, targetEnum *xtype.Enum) (map[string]string, *Error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func enumTargetMismatches(previous enumMapping, targetEnum *xtype.Enum, targetName string) bool {
	_ = "STUB: not implemented"
	return false
}

func enumTargetMismatchError(targetEnum *xtype.Enum, sourceName, targetName string, previous enumMapping, sourceValue interface{}) *Error {
	_ = "STUB: not implemented"
	return nil
}

func fmtEnumValue(targetEnum *xtype.Enum, targetName string) string {
	_ = "STUB: not implemented"
	return ""
}

type enumMapping struct {
	Target string
	Source string
}
