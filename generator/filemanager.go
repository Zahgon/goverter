package generator

import (
	"github.com/dave/jennifer/jen"
	"github.com/jmattheis/goverter/config"
	"github.com/jmattheis/goverter/namer"
)

type fileManager struct {
	Files map[string]*managedFile
}

type managedFile struct {
	PackageID string
	Initial   *config.Converter
	Content   *jen.File
	Namer     *namer.Namer
}

func (m *fileManager) Get(conv *config.Converter, cfg Config) (*jen.File, *namer.Namer, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (m *fileManager) renderFiles() (map[string][]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getOutputDir(c *config.Converter) string { _ = "STUB: not implemented"; return "" }
