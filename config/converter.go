package config

import (
	"go/types"

	"github.com/jmattheis/goverter/enum"
	"github.com/jmattheis/goverter/method"
)

const (
	configExtend     = "extend"
	configOutputFile = "output:file"
)

type Format string

const (
	FormatStruct   Format = "struct"
	FormatVariable Format = "assign-variable"
	FormatFunction Format = "function"
)

var DefaultCommon = Common{
	Enum: enum.Config{Enabled: true},
}

var DefaultConfigInterface = ConverterConfig{
	OutputFile:   "./generated/generated.go",
	Common:       DefaultCommon,
	OutputFormat: FormatStruct,
}

var DefaultConfigVariables = ConverterConfig{
	OutputFormat: FormatVariable,
	Common:       DefaultCommon,
}

type Converter struct {
	ConverterConfig
	Package  string
	FileName string
	typ      types.Type
	Methods  []*Method
	Location string

	packageConfigured bool
}

func (c *Converter) inferOutputPackage(ctx *context) { _ = "STUB: not implemented"; return }

func (c *Converter) typeForMethod() types.Type { _ = "STUB: not implemented"; return *new(types.Type) }

func (c *Converter) requireStruct() error { _ = "STUB: not implemented"; return nil }

func (c *Converter) IDString() string { _ = "STUB: not implemented"; return "" }

type ConverterConfig struct {
	Common
	Name              string
	OutputRaw         []string
	OutputFile        string
	OutputPackagePath string
	OutputPackageName string
	OutputFormat      Format
	Extend            []*method.Definition
	Comments          []string
}

func (conf *ConverterConfig) PackageID() string { _ = "STUB: not implemented"; return "" }

func defaultOutputFile(name string) string { _ = "STUB: not implemented"; return "" }

func parseConverter(ctx *context, rawConverter *RawConverter, global RawLines) (*Converter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func initConverter(ctx *context, rawConverter *RawConverter) (*Converter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func parseConverterLines(ctx *context, c *Converter, source string, raw RawLines) error {
	_ = "STUB: not implemented"
	return nil
}

func parseConverterLine(ctx *context, c *Converter, value string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// only a marker interface
