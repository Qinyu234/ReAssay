package bash

type stepKind int

const (
	stepEcho stepKind = iota
	stepCat
	stepLs
	stepGrep
	stepHead
	stepWc
	stepFind
	stepDiff
	stepPwd
	stepTouch
	stepCp
	stepMv
	stepRm
	stepMkdir
	stepRmdir
	stepSed
	stepPipe
	stepCd
)

func (s *step) write() bool {
	switch s.kind {
	case stepTouch, stepCp, stepMv, stepRm, stepMkdir, stepRmdir, stepSed:
		return true
	}
	return s.redirect != ""
}

type wcMode int

const (
	wcAll wcMode = iota
	wcLines
	wcWords
	wcBytes
)

type grepOpts struct {
	lineNumbers bool
	ignoreCase  bool
	invert      bool
}
type step struct {
	kind     stepKind
	path     string
	paths    []string
	src      string
	dst      string
	text     []byte
	tail     bool
	lines    uint64
	parents  bool
	needle   string
	glob     string
	grep     grepOpts
	wc       wcMode
	scripts  []string
	stages   []stage
	redirect string
	appendTo bool
	inner    *step
}
type stage struct {
	verb    string
	grep    grepOpts
	needle  string
	delim   string
	fields  []int
	count   uint64
	tail    bool
	wc      wcMode
	ordered bool
	reverse bool
	counted bool
}

func parseLine(line string) (*step, error) {
	tokens, err := Split(line)
	if err != nil {
		return nil, err
	}
	return parseTokens(tokens)
}
func parseTokens(tokens []Token) (result1 *step, result2 error) {
	__ractx := &_ra51b28c16Ctx{v0: tokens}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra51b28c16RecoverReturn(value)
	}()
	defer func() {
		_ra51b28c16RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
