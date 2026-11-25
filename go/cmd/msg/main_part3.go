package main

import "flag"

func (__ractx *_ra88dd2ea2Ctx) execute() {
	__ractx._ra88dd2ea2Step1()
	__ractx._ra88dd2ea2Step2()
	__ractx._ra88dd2ea2If3()
	__ractx._ra88dd2ea2Step7()
	__ractx._ra88dd2ea2If8()
	__ractx._ra88dd2ea2Step12()
	__ractx._ra88dd2ea2If13()
	__ractx._ra88dd2ea2Step17()
	__ractx._ra88dd2ea2If18()
	__ractx._ra88dd2ea2Step22()
	__ractx._ra88dd2ea2If23()
	{
		deferFn := __ractx.v4.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra88dd2ea2Step27()
	__ractx._ra88dd2ea2If28()
	__ractx._ra88dd2ea2If32()
}

var _ra88dd2ea2Return = &struct{}{}

type _ra88dd2ea2Loop struct {
	id        int
	breakLoop bool
}

func _ra88dd2ea2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra88dd2ea2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra88dd2ea2Return {
		panic(value)
	}
}
func _ra88dd2ea2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra88dd2ea2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra88dd2ea2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra88dd2ea2Loop)
	if !_ra88dd2ea2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra88dd2ea2LoopMatches(signal _ra88dd2ea2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra88dd2ea2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra88dd2ea2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseOptions() msgOptions {
	provider := flag.String("provider", "",
		"provider name, or an http(s) address (sent in OpenAI shape);"+" defaults to openai")
	model := flag.String("model", "", "model name, passed to the provider verbatim; LLM_MODEL in .env also works")
	system := flag.String("system", "", "system prompt, applies to this call only and is not written to the log")
	maxTokens := flag.Int("max", 0, "max output tokens; 0 = use the provider default")
	temperature := flag.Float64("temp", -1, "sampling temperature; negative = do not send")
	stream := flag.Bool("stream", true,
		"stream the response (only the OpenAI shape supports it; disa"+"ble to wait for the whole reply)")
	raw := flag.Bool("raw", false, "print the provider's raw response to stderr (non-streaming only)")
	tools := flag.Bool("tools", false,
		"register tools: reversible bash + read/write/edit/todo (back"+"ed by the FS manager)")
	owner := flag.String("owner", "", "registration name under the virtual root; defaults to the current OS user name")
	project := flag.String("project", "", "project name of the mount point; defaults to the base name of the project root")
	db := flag.String("db", "", "database file path; defaults to REASSAY_DB, then ~/.reassay/reassay.db")
	flag.Parse()
	return msgOptions{provider: *provider, model: *model,
		system: *system, maxTokens: *maxTokens, temperature: *temperature,
		stream: *stream, raw: *raw, tools: *tools, owner: *owner, project: *project, db: *db}
}
