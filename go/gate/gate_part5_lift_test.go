package gate

import (
	"fmt"
	"os"
	"path/filepath"

	"strings"
	"testing"
)

type reassayLitd4d6e6fdCapture struct {
	v0 *testing.T
	v1 string
	v2 string
	v3 string
}

func (c *reassayLitd4d6e6fdCapture) reassayLitd4d6e6fd(path string) {
	if strings.HasPrefix(c.v3, c.v2) {
		return
	}
	if !textExts[strings.ToLower(filepath.Ext(c.v3))] {
		return
	}
	data, err := os.ReadFile(c.v3)
	if err != nil {
		gateFail(gateFailArgs{t: c.v0, file: relPath(c.v0, c.v1,
			c.v3), line: 0, expected: "file is readable", actual: err.Error(),
			fix: "check file permissions or whether it is in the scan scope"})
		return
	}
	eachLine(string(data), func(lineNo int, line string) {
		hit := staleNameRE.FindString(line)
		if hit == "" {
			return
		}
		gateFail(gateFailArgs{t: c.v0, file: relPath(c.v0, c.v1,
			c.v3), line: lineNo, expected: "the standalone words modeld / contextd / hostd no longer appear",
			actual: fmt.Sprintf("found %q: %s", hit, strings.TrimSpace(line)),
			fix:    "use the current service names modelserver and projectserver/mcpserver"})
	})
}
