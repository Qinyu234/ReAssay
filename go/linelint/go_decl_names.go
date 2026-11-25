package linelint

import (
	"go/ast"
	"go/types"
)

func registerDeclarations(pkg *goPackage, info *types.Info, checked *checkedPackage) {
	for _, source := range pkg.sources {
		for _, decl := range source.File.Decls {
			registerDeclaration(source, decl, info, checked)
		}
	}
}

func addPackageEdges(pkg *goPackage, info *types.Info, checked *checkedPackage) {
	for _, source := range pkg.sources {
		for _, decl := range source.File.Decls {
			addDeclaration(decl, info, checked)
		}
	}
}

func declarationNames(decl ast.Decl) []*ast.Ident {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		return []*ast.Ident{decl.Name}
	case *ast.GenDecl:
		return genDeclNames(decl)
	default:
		return nil
	}
}

func genDeclNames(decl *ast.GenDecl) []*ast.Ident {
	names := make([]*ast.Ident, 0)
	for _, spec := range decl.Specs {
		names = append(names, specNames(spec)...)
	}
	return names
}

func specNames(spec ast.Spec) []*ast.Ident {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		return []*ast.Ident{spec.Name}
	case *ast.ValueSpec:
		return spec.Names
	default:
		return nil
	}
}
