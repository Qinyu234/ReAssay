package modelserver

import "reassay/configuration"

type ConfigurationRef struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest,omitempty"`
}
type ConfigurationBinding struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest"`
}

func (s *Server) bindChat(req *ChatRequest) (result1 error) {
	__ractx := &_ra84777952Ctx{v0: s, v1: req}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra84777952RecoverReturn(value)
	}()
	defer func() {
		_ra84777952RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra84777952Ctx struct {
	v0     *Server
	v1     *ChatRequest
	t2     error
	v3     configuration.Revision
	v4     *ConfigurationBinding
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_ra84777952Ctx) _ra84777952Cond2() bool {
	return __ractx.v1.Configuration == nil
}
func (__ractx *_ra84777952Ctx) _ra84777952Then3() {
	{
		__ractx.t2 = nil
		panic(_ra84777952Return)
	}
}
func (__ractx *_ra84777952Ctx) _ra84777952If1() {
	if __ractx._ra84777952Cond2() {
		__ractx._ra84777952Then3()
	}
}
func (__ractx *_ra84777952Ctx) _ra84777952Step4() {
	__ractx.v3, __ractx.v4, __ractx.v5 = __ractx.v0.resolveConfiguration(__ractx.v1.Configuration)
}
func (__ractx *_ra84777952Ctx) _ra84777952Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra84777952Ctx) _ra84777952Then7() {
	{
		__ractx.t2 = __ractx.v5
		panic(_ra84777952Return)
	}
}
func (__ractx *_ra84777952Ctx) _ra84777952If5() {
	if __ractx._ra84777952Cond6() {
		__ractx._ra84777952Then7()
	}
}
func (__ractx *_ra84777952Ctx) _ra84777952Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra84777952Ctx) _ra84777952IfInit10() {
	__ractx.v6 = validateBindingIdentity(__ractx.v1, __ractx.v3)
}
func (__ractx *_ra84777952Ctx) _ra84777952Then11() {
	{
		__ractx.t2 = __ractx.v6
		panic(_ra84777952Return)
	}
}
func (__ractx *_ra84777952Ctx) _ra84777952If8() {
	__ractx._ra84777952IfInit10()
	if __ractx._ra84777952Cond9() {
		__ractx._ra84777952Then11()
	}
}
func (__ractx *_ra84777952Ctx) _ra84777952Step12() {
	applyBindingIdentity(__ractx.v1, __ractx.v3)
	applyBindingParams(__ractx.v1, __ractx.v3)
	__ractx.v1.Tools = selectTools(__ractx.v1.Tools, __ractx.v3)
	__ractx.v1.binding = __ractx.v4
}
