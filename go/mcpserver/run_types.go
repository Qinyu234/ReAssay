package mcpserver

type runResult struct {
	Text          string
	Steps         int
	Stopped       string
	Executions    []execution
	Reads         int
	Usage         sendUsage
	TTFT          int
	Ms            int
	Children      []string
	ContextDigest string
}

type runFailure struct {
	Status  int
	Err     error
	Message string
}
