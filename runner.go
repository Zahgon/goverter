package goverter

import (
	"github.com/jmattheis/goverter/config"
	"github.com/jmattheis/goverter/enum"
)

// GenerateConfig the config for generating a converter.
type GenerateConfig struct {
	// PackagePatterns are golang package patterns to scan, required.
	PackagePatterns []string
	// WorkingDir is the working directory (usually the location of go.mod file), can be empty.
	WorkingDir string
	// Global are the global config commands that will be applied to all converters
	Global config.RawLines
	// BuildTags is a comma separated list passed to -tags when scanning for conversion interfaces.
	BuildTags string
	// OutputBuildConstraint will be added as go:build constraints to all files.
	OutputBuildConstraint string
	// EnumTransformers describes additional enum transformers usable in the enum:transform setting.
	EnumTransformers map[string]enum.Transformer
}

// GenerateConverters generates converters.
func GenerateConverters(c *GenerateConfig) error { _ = "STUB: not implemented"; return nil }

func generateConvertersRaw(c *GenerateConfig) (map[string][]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func writeFiles(files map[string][]byte) error { _ = "STUB: not implemented"; return nil }
