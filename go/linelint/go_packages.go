package linelint

import "strings"

func (s *goScan) finalize() {
	for _, pkg := range s.packages {
		setPackagePath(pkg, s.modules)
	}
	for _, pkg := range s.packages {
		s.addImportTarget(pkg)
	}
	s.recordLocations()
}

func setPackagePath(pkg *goPackage, modules []moduleInfo) {
	pkg.path = packageImportPath(pkg.dir, modules)
	if pkg.path == "." {
		pkg.path = pkg.name
	}
	pkg.id = packageID(pkg)
}

func packageID(pkg *goPackage) string {
	if isTestPackage(pkg.name) {
		return pkg.path + "#" + pkg.name
	}
	return pkg.path
}

func isTestPackage(name string) bool {
	return strings.HasSuffix(name, "_test")
}

func (s *goScan) addImportTarget(pkg *goPackage) {
	current := s.byImport[pkg.path]
	if current == nil {
		s.byImport[pkg.path] = pkg
		return
	}
	if preferPackage(pkg, current) {
		s.byImport[pkg.path] = pkg
	}
}

func preferPackage(candidate, current *goPackage) bool {
	if isTestPackage(candidate.name) {
		return false
	}
	return isTestPackage(current.name)
}

func (s *goScan) recordLocations() {
	for _, pkg := range s.packages {
		source := pkg.sources[0]
		s.locations[pkg.id] = s.fset.Position(source.File.Package)
	}
}
