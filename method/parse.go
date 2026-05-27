package method

import (
	"go/types"
	"regexp"

	"github.com/dave/jennifer/jen"
)

type ParamType int

const (
	ParamsRequired ParamType = iota
	ParamsOptional
	ParamsNone
)

type ParseOpts struct {
	Location          string
	Converter         types.Type
	OutputPackagePath string

	ErrorPrefix       string
	Params            ParamType
	ParamsMultiSource bool
	AllowTypeParams   bool

	ContextMatch *regexp.Regexp

	Generated   bool
	CustomCall  *jen.Statement
	UpdateParam string
}

type LocalOpts struct {
	Context map[string]bool
}

var EmptyLocalOpts = LocalOpts{Context: map[string]bool{}}

// Parse parses an function into a Definition.
func Parse(obj types.Object, opts *ParseOpts, localOpts LocalOpts) (*Definition, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// okay nothing more

func isError(obj *types.Var) bool { _ = "STUB: not implemented"; return false }

func (def *Definition) ArgDebug(indent string) string { _ = "STUB: not implemented"; return "" }
