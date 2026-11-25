package linelint

import (
	"go/importer"
	"go/types"
	pathpkg "path"
)

type packageImporter struct {
	scan *goScan
}

func (i packageImporter) Import(importPath string) (*types.Package, error) {
	if pkg := i.scan.byImport[importPath]; pkg != nil {
		return completePackage(importPath, pkg.name), nil
	}
	pkg, err := i.defaultImporter().Import(importPath)
	if err == nil {
		return pkg, nil
	}
	return completePackage(importPath, pathpkg.Base(importPath)), nil
}

func (i packageImporter) defaultImporter() types.Importer {
	return importer.Default()
}

func completePackage(importPath, name string) *types.Package {
	pkg := types.NewPackage(importPath, name)
	pkg.MarkComplete()
	return pkg
}
