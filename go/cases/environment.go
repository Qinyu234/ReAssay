package cases

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func commandEnv(command Command, dir string) []string {
	values := make(map[string]string)
	for _, item := range os.Environ() {
		key, value, ok := strings.Cut(item, "=")
		if ok {
			values[key] = value
		}
	}
	offline := map[string]string{
		"CARGO_NET_OFFLINE": "true", "GOTOOLCHAIN": "local",
		"GOPROXY": "off", "GOSUMDB": "off", "CGO_ENABLED": "1",
		"PYTHONDONTWRITEBYTECODE": "1", "PYTHONHASHSEED": "0", "TZ": "UTC",
	}
	for key, value := range offline {
		setEnv(values, key, value)
	}
	if dir != "" {
		setEnv(values, "CARGO_TARGET_DIR", filepath.Join(dir, ".reassay-build", "cargo-target"))
	}
	for key, value := range command.Env {
		setEnv(values, key, value)
	}
	return sortedEnv(values)
}

func setEnv(values map[string]string, key, value string) {
	match := func(existing string) bool {
		return runtime.GOOS == "windows" && strings.EqualFold(existing, key)
	}
	for existing := range values {
		if existing == key || match(existing) {
			delete(values, existing)
		}
	}
	values[key] = value
}

func sortedEnv(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, key := range keys {
		env = append(env, key+"="+values[key])
	}
	return env
}
