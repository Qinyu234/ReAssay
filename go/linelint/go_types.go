package linelint

import (
	"go/ast"
	"go/token"
)

type goImport struct {
	path string
	pos  token.Pos
}

type goSource struct {
	Path string
	Dir  string
	File *ast.File
	Fset *token.FileSet
}

type goPackage struct {
	id      string
	path    string
	name    string
	dir     string
	imports []goImport
	sources []*goSource
}

type goScan struct {
	fset      *token.FileSet
	modules   []moduleInfo
	packages  map[string]*goPackage
	byImport  map[string]*goPackage
	locations map[string]token.Position
}
