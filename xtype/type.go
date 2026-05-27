package xtype

import (
	"go/types"

	"github.com/dave/jennifer/jen"
)

// ThisVar is used as name for the reference to the converter interface.
const ThisVar = "c"

// Signature represents a signature for conversion.
type Signature struct {
	Source types.Type
	Target types.Type
}

func (s *Signature) Identical(other Signature) bool { _ = "STUB: not implemented"; return false }

func SignatureOf(source, target *Type) Signature { _ = "STUB: not implemented"; return *new(Signature) }

// Type is a helper wrapper for types.Type.
type Type struct {
	String        string
	T             types.Type
	Interface     bool
	InterfaceType *types.Interface
	Struct        bool
	StructType    *types.Struct
	Named         bool
	NamedType     *types.Named
	Pointer       bool
	PointerType   *types.Pointer
	PointerInner  *Type
	List          bool
	ListFixed     bool
	ListLen       int64
	ListInner     *Type
	Map           bool
	MapType       *types.Map
	MapKey        *Type
	MapValue      *Type
	Basic         bool
	BasicType     *types.Basic
	Signature     bool
	SignatureType *types.Signature
	Func          bool
	FuncType      *types.Func
	Chan          bool
	ChanType      *types.Chan

	enum *Enum
}

func (t *Type) AssignableTo(other *Type) bool { _ = "STUB: not implemented"; return false }

func (t *Type) AsPointer() *Type { _ = "STUB: not implemented"; return nil }

func (t *Type) AsPointerType() *types.Pointer { _ = "STUB: not implemented"; return nil }

func (t *Type) inStruct(source *Type, field string) *Type { _ = "STUB: not implemented"; return nil }

// StructField holds the type of a struct field and its name.
type StructField struct {
	Path []string
	Type *Type
}

type SimpleStructField struct {
	Name string
	Type *Type
}

// StructField returns the type of a struct field and its name upon successful match or
// an error if it is not found. This method will also return a detailed error if matchIgnoreCase
// is enabled and there are multiple non-exact matches.
func (t Type) findAllFields(path []string, name string, ignoreCase bool) (*StructField, []*StructField) {
	_ = "STUB: not implemented"
	return nil, nil
}

// exact match takes precedence over case-insensitive match

type FieldSources struct {
	Path []string
	Type *Type
}

func FindExactField(source *Type, name string) (*SimpleStructField, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type NoMatchError struct{ Field string }

func (err *NoMatchError) Error() string { _ = "STUB: not implemented"; return "" }

func FindField(name string, ignoreCase bool, source *Type, additionalFieldSources []FieldSources) (*StructField, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// JenID a jennifer code wrapper with extra infos.
type JenID struct {
	ParentPointer *JenID
	Code          *jen.Statement
	Variable      bool
}

func (j *JenID) Pointer(t *Type, namer func(string) string) ([]jen.Code, *JenID) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (j *JenID) Deref(source *Type) *JenID { _ = "STUB: not implemented"; return nil }

// VariableID is used, when the ID can be referenced. F.ex it is not a function call.
func VariableID(code *jen.Statement) *JenID { _ = "STUB: not implemented"; return nil }

// OtherID is used, when the ID isn't a variable id.
func OtherID(code *jen.Statement) *JenID { _ = "STUB: not implemented"; return nil }

// TypeOf creates a Type.
func TypeOf(t types.Type) *Type { _ = "STUB: not implemented"; return nil }

func applyTo(rt *Type, t types.Type) { _ = "STUB: not implemented"; return }

// ignore

// ID returns a deteministically generated id that may be used as variable.
func (t *Type) ID() string { _ = "STUB: not implemented"; return "" }

// UnescapedID returns a deteministically generated id that may be used as variable
// reserved keywords aren't escaped.
func (t *Type) UnescapedID() string { _ = "STUB: not implemented"; return "" }

func (t *Type) asID(seeNamed, escapeReserved bool) string { _ = "STUB: not implemented"; return "" }

// TypeAsJen returns a jen representation of the type.
func (t Type) TypeAsJen() *jen.Statement { _ = "STUB: not implemented"; return nil }

func ambiguousMatchError(name string, ambNames []string) error {
	_ = "STUB: not implemented"
	return nil
}
