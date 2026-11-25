package executor

import (
	"reassay/agent"
	"strings"
)

func deniedResult(op Operation) agent.Result {
	reason := op.Reason
	if strings.TrimSpace(reason) == "" {
		reason = "operation denied"
	}
	return agent.Result{Output: "permission denied: " + reason, ExitCode: -1}
}
func FormatResult(res agent.Result) string {
	return agent.FormatForModel(res)
}
