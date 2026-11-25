package linelint

import (
	"go/token"
	"strconv"
)

func newGoScan(fset *token.FileSet, modules []moduleInfo) *goScan {
	return &goScan{
		fset:      fset,
		modules:   modules,
		packages:  make(map[string]*goPackage),
		byImport:  make(map[string]*goPackage),
		locations: make(map[string]token.Position),
	}
}

func (s *goScan) add(source *goSource) {
	key := source.Dir + "\x00" + source.File.Name.Name
	pkg := s.packages[key]
	if pkg == nil {
		pkg = &goPackage{name: source.File.Name.Name, dir: source.Dir}
		s.packages[key] = pkg
	}
	pkg.sources = append(pkg.sources, source)
	pkg.imports = append(pkg.imports, sourceImports(source)...)
}

func (s *goSource) fset() *token.FileSet {
	return s.Fset
}

func sourceImports(source *goSource) []goImport {
	imports := make([]goImport, 0, len(source.File.Imports))
	for _, spec := range source.File.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err == nil {
			imports = append(imports, goImport{path: path, pos: spec.Pos()})
		}
	}
	return imports
}
