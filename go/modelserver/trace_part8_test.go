package modelserver_test

func (__ractx *_raafe7ace6Ctx) _raafe7ace6If76() {
	__ractx._raafe7ace6IfInit78()
	if __ractx._raafe7ace6Cond77() {
		__ractx._raafe7ace6Then79()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond82() bool {
	return __ractx.v17 != "sess-trace"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit83() {
	__ractx.v17 = __ractx.v12.Attributes["session.id"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step85() {
	__ractx.v0.Errorf("modelserver.http session.id = %q, want sess-trace", __ractx.v17)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then84() {
	__ractx._raafe7ace6Step85()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If81() {
	__ractx._raafe7ace6IfInit83()
	if __ractx._raafe7ace6Cond82() {
		__ractx._raafe7ace6Then84()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond87() bool {
	return __ractx.v18 != "sess-trace"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit88() {
	__ractx.v18 = __ractx.v12.Attributes["langfuse.session.id"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step90() {
	__ractx.v0.Errorf("modelserver.http langfuse.session.id = %q, want sess-trace", __ractx.v18)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then89() {
	__ractx._raafe7ace6Step90()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If86() {
	__ractx._raafe7ace6IfInit88()
	if __ractx._raafe7ace6Cond87() {
		__ractx._raafe7ace6Then89()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond92() bool {
	return __ractx.v19 != "sess-trace"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit93() {
	__ractx.v19 = __ractx.v11.Attributes["session.id"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step95() {
	__ractx.v0.Errorf("model.chat session.id = %q, want sess-trace", __ractx.v19)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then94() {
	__ractx._raafe7ace6Step95()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If91() {
	__ractx._raafe7ace6IfInit93()
	if __ractx._raafe7ace6Cond92() {
		__ractx._raafe7ace6Then94()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond97() bool {
	return __ractx.v20 != "sess-trace"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit98() {
	__ractx.v20 = __ractx.v11.Attributes["langfuse.session.id"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step100() {
	__ractx.v0.Errorf("model.chat langfuse.session.id = %q, want sess-trace", __ractx.v20)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then99() {
	__ractx._raafe7ace6Step100()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If96() {
	__ractx._raafe7ace6IfInit98()
	if __ractx._raafe7ace6Cond97() {
		__ractx._raafe7ace6Then99()
	}
}
