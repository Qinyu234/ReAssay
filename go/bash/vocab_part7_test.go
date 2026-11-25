package bash

import "testing"

func _raf17cbb9cLoopMatches(signal _raf17cbb9cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf17cbb9cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf17cbb9cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPipeVerbsParse(t *testing.T) {
	args := map[string]string{"grep": " x", "cut": " -f 1"}
	for _, verb := range PipeVerbs() {
		script := "cat a.txt | " + verb + args[verb]
		if _, err := ParseScript(script); err != nil {
			t.Errorf("pipe verb %s failed to parse: %v", verb, err)
		}
	}
}
func TestDeniedStaysDenied(t *testing.T) {
	denied := []string{"a & b", "echo $(date)", "echo ${HOME}",
		"echo `date`", "echo hi 2> a.txt", "printf hi", "echo hi | tee a.txt"}
	for _, script := range denied {
		if _, err := ParseScript(script); err == nil {
			t.Errorf("%q should be rejected but parsed successfully", script)
		}
	}
}
