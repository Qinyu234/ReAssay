package bash

import (
	"io/fs"
	"os"
	"path/filepath"
	"reassay/world"
	"sort"
	"strings"
)

func (__ractx *_rabec2f855Ctx) execute() {
	__ractx._rabec2f855Step1()
	__ractx._rabec2f855If2()
	__ractx._rabec2f855If5()
	__ractx._rabec2f855Step8()
	__ractx._rabec2f855If9()
	{
		__ractx.t1 = os.MkdirAll(__ractx.v4, 0o755)
		panic(_rabec2f855Return)
	}
}

var _rabec2f855Return = &struct{}{}

type _rabec2f855Loop struct {
	id        int
	breakLoop bool
}

func _rabec2f855RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabec2f855RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabec2f855Return {
		panic(value)
	}
}
func _rabec2f855RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabec2f855RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabec2f855RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabec2f855Loop)
	if !_rabec2f855LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabec2f855LoopMatches(signal _rabec2f855Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabec2f855All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabec2f855Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanLinks(w *world.World) ([]string, error) {
	var links []string
	err := filepath.WalkDir(w.Root(), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == w.Root() {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			relative, err := filepath.Rel(w.Root(), path)
			if err != nil {
				return err
			}
			links = append(links, filepath.ToSlash(relative))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(links)
	return links, nil
}
