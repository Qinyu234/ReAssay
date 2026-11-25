package auth

import "go/ast"

var _rab30de192Return = &struct{}{}

type _rab30de192Loop struct {
	id        int
	breakLoop bool
}

func _rab30de192RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab30de192RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab30de192Return {
		panic(value)
	}
}
func _rab30de192RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab30de192RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab30de192RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab30de192Loop)
	if !_rab30de192LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab30de192LoopMatches(signal _rab30de192Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab30de192All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab30de192Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *apiSurface) collectField(typeName string, field *ast.Field) {
	for _, ident := range field.Names {
		s.recordField(typeName, ident.Name)
	}
}
func (s *apiSurface) recordField(typeName, name string) {
	switch typeName {
	case "Rights":
		s.recordRightsField(name)
	case "Options":
		s.recordOptionsField(name)
	}
}
func (s *apiSurface) recordRightsField(name string) {
	s.rightsFields[name] = true
	if ast.IsExported(name) {
		s.t.Errorf("field %s of Rights must be unexported", name)
	}
}
func (s *apiSurface) recordOptionsField(name string) {
	s.optionsFields[name] = true
	if !ast.IsExported(name) {
		s.t.Errorf("field %s of Options should be exported so users can construct grants", name)
	}
}
func (s *apiSurface) collectValues(value *ast.ValueSpec) {
	for _, ident := range value.Names {
		if ast.IsExported(ident.Name) {
			s.found["value "+ident.Name] = true
		}
	}
}
