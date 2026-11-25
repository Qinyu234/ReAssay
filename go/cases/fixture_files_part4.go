package cases

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

func _rabd03f902RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabd03f902RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabd03f902Return {
		panic(value)
	}
}
func _rabd03f902RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabd03f902RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabd03f902RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabd03f902Loop)
	if !_rabd03f902LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabd03f902LoopMatches(signal _rabd03f902Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabd03f902All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabd03f902Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func checkObsoletePlans(dir, id string) error {
	var found bool
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if _raAll(func() bool {
			return entry.IsDir()
		}, func() bool {
			return path != dir
		}, func() bool {
			return excludedDirectory(entry.Name())
		}) {
			return filepath.SkipDir
		}
		found = found || (!entry.IsDir() && entry.Name() == "plan.json")
		return nil
	})
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("%s: obsolete plan.json fixture found", id)
	}
	return nil
}
