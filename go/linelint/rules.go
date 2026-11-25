package linelint

const (
	MaxLines        = 120
	MaxLineRunes    = 120
	MaxParams       = 5
	MaxResults      = 5
	MaxLoopDepth    = 3
	MaxComplexity   = 3
	MaxCRAP         = 12
	RuleFileLines   = "file-lines"
	RuleLineLength  = "line-length"
	RuleParameters  = "parameters"
	RuleResults     = "results"
	RuleLoopDepth   = "loop-depth"
	RuleComplexity  = "complexity"
	RuleImport      = "import-cycle"
	RuleDeclaration = "declaration-cycle"
)

type Finding struct {
	Path    string
	Lines   int
	Rule    string
	Line    int
	Column  int
	Message string
}
