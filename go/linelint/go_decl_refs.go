package linelint

import (
	"fmt"
	"go/ast"
	"go/types"
)

func registerDeclaration(source *goSource, decl ast.Decl, info *types.Info, checked *checkedPackage) {
	for _, ident := range declarationNames(decl) {
		object := info.Defs[ident]
		if object == nil {
			continue
		}
		offset := checked.fset.Position(ident.Pos()).Offset
		id := fmt.Sprintf("%s:%d", source.Path, offset)
		node := declaration{id: id, label: objectLabel(object), path: source.Path, pos: ident.Pos()}
		checked.objects[object] = id
		checked.nodes[id] = node
	}
}

func declarationTargets(decl ast.Decl, info *types.Info, checked *checkedPackage) []string {
	targets := make([]string, 0)
	for _, ident := range declarationNames(decl) {
		if id := checked.objects[info.Defs[ident]]; id != "" {
			targets = append(targets, id)
		}
	}
	return targets
}

func referencedObjects(decl ast.Decl, info *types.Info) map[types.Object]bool {
	objects := make(map[types.Object]bool)
	ast.Inspect(decl, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		object := info.Uses[ident]
		if object == nil {
			return true
		}
		objects[object] = true
		return true
	})
	return objects
}

func referenceTargets(objects map[types.Object]bool, checked *checkedPackage) []string {
	targets := make([]string, 0, len(objects))
	for object := range objects {
		if id := checked.objects[object]; id != "" {
			targets = append(targets, id)
		}
	}
	return targets
}

func addEdges(graph map[string][]string, sources, targets []string) {
	for _, source := range sources {
		graph[source] = append(graph[source], targets...)
	}
}

func addDeclaration(decl ast.Decl, info *types.Info, checked *checkedPackage) {
	sources := declarationTargets(decl, info, checked)
	targets := referenceTargets(referencedObjects(decl, info), checked)
	addEdges(checked.graph, sources, targets)
}

func objectLabel(object types.Object) string {
	function, ok := object.(*types.Func)
	if !ok {
		return object.Name()
	}
	return functionLabel(function)
}

func functionLabel(function *types.Func) string {
	signature, ok := function.Type().(*types.Signature)
	if !ok || signature.Recv() == nil {
		return function.Name()
	}
	return receiverLabel(signature.Recv().Type()) + "." + function.Name()
}

func receiverLabel(receiver types.Type) string {
	if pointer, ok := receiver.(*types.Pointer); ok {
		receiver = pointer.Elem()
	}
	if named, ok := receiver.(*types.Named); ok {
		return named.Obj().Name()
	}
	return receiver.String()
}
