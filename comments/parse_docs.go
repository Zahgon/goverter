package comments

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/jmattheis/goverter/config"
	"github.com/jmattheis/goverter/config/parse"
)

const (
	converterMarker = parse.Prefix + parse.Delimiter + "converter"
	variablesMarker = parse.Prefix + parse.Delimiter + "variables"
)

// ParseDocsConfig provides input to the ParseDocs method below.
type ParseDocsConfig struct {
	// PackagePatterns are golang package patterns to scan, required.
	PackagePattern []string
	// WorkingDir is a directory to invoke the tool on. If omitted, current directory is used.
	WorkingDir string
	BuildTags  string
}

// Converter defines a converter that was marked with converterMarker.
type Converter struct {
	Name     string
	Comments config.RawLines
	Methods  map[string]config.RawLines
	Scope    *types.Scope
}

// ParseDocs parses the docs for the given pattern.
func ParseDocs(c ParseDocsConfig) ([]config.RawConverter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func parseFunctions(fset *token.FileSet, pkg *types.Package, decl *ast.GenDecl, comments string) ([]config.RawConverter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func parseGenDecl(fset *token.FileSet, pkg *types.Package, decl *ast.GenDecl) ([]config.RawConverter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func parseInterface(fset *token.FileSet, pkg *types.Package, typeSpec *ast.TypeSpec, declDocs string) (config.RawConverter, error) {
	_ = "STUB: not implemented"
	return *new(config.RawConverter), nil
}

func parseInterfaceMethods(location *token.FileSet, inter *ast.InterfaceType) (map[string]config.RawLines, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func parseRawLines(location, comment string) config.RawLines {
	_ = "STUB: not implemented"
	return *new(config.RawLines)
}

func fileWithLine(p token.Position) string { _ = "STUB: not implemented"; return "" }
