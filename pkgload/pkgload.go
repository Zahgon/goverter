package pkgload

import (
	"go/types"

	"github.com/jmattheis/goverter/method"
	"golang.org/x/tools/go/packages"
)

func New(workDir, buildTags string, paths []string) (*PackageLoader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type PackageLoader struct {
	lookup map[string]*packages.Package
	locals map[string]map[string]method.LocalOpts
}

func (g *PackageLoader) GetMatching(cwd, fullMethod string, opts *method.ParseOpts) ([]*method.Definition, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// not a regex

// this is regexp, scan thru the package methods to find funcs that match the pattern

// we want full match only: e.g. CopyAbc.* won't match OtherCopyAbc

func (g *PackageLoader) GetUncheckedPkg(pkgName string) *packages.Package {
	_ = "STUB: not implemented"
	return nil
}

func (g *PackageLoader) getPkg(pkgName string) (*packages.Package, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (g *PackageLoader) localConfig(pkg *packages.Package, name string) method.LocalOpts {
	_ = "STUB: not implemented"
	return *new(method.LocalOpts)
}

func (g *PackageLoader) GetOneRaw(pkgName, name string) (*packages.Package, types.Object, error) {
	_ = "STUB: not implemented"
	return nil, *new(types.Object), nil
}

func (g *PackageLoader) GetOne(sourcePackage, fullMethod string, opts *method.ParseOpts) (*method.Definition, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (g *PackageLoader) getOneParsed(pkgName, name string, opts *method.ParseOpts) (*method.Definition, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// loadPackages is used to load extend packages, with caching support.
func (g *PackageLoader) load(workDir, buildTags string, paths []string) error {
	_ = "STUB: not implemented"
	return nil
}

// This happens rare, and only if somebody uses advanced package pattern query in a wrong way.
// The cause (err) usually has enough details to troubleshoot this issue.
