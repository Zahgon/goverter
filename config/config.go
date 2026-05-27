package config

import (
	"github.com/jmattheis/goverter/enum"
	"github.com/jmattheis/goverter/pkgload"
)

type RawLines struct {
	Location string
	Lines    []string
}

type RawConverter struct {
	PackagePath   string
	PackageName   string
	InterfaceName string
	Converter     RawLines
	Methods       map[string]RawLines
	FileName      string
}

type Raw struct {
	Converters []RawConverter
	Global     RawLines

	WorkDir              string
	BuildTags            string
	OuputBuildConstraint string

	EnumTransformers map[string]enum.Transformer
}

type context struct {
	Loader           *pkgload.PackageLoader
	WorkDir          string
	EnumTransformers map[string]enum.Transformer
}

func Parse(raw *Raw) ([]*Converter, error) { _ = "STUB: not implemented"; return nil, nil }

func formatLineError(lines RawLines, t, value string, err error) error {
	_ = "STUB: not implemented"
	return nil
}
