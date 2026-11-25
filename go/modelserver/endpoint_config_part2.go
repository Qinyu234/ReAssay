package modelserver

func (__ractx *_ra6de41792Ctx) _ra6de41792Step12() {
	__ractx.v3[__ractx.v6.raw] = __ractx.v5
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Loop4() {
	__ractx._ra6de41792Step5()
	__ractx._ra6de41792If6()
	__ractx._ra6de41792If9()
	__ractx._ra6de41792Step12()
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Range2() {
	__ractx._ra6de41792RangeValue3()
	for __ractx.v4, __ractx.v5 = range __ractx.t9 {
		if _ra6de41792RunLoop(1, func() {
			__ractx._ra6de41792Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra6de41792Ctx) execute() {
	__ractx._ra6de41792Step1()
	__ractx._ra6de41792Range2()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra6de41792Return)
	}
}

var _ra6de41792Return = &struct{}{}

type _ra6de41792Loop struct {
	id        int
	breakLoop bool
}

func _ra6de41792RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6de41792RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6de41792Return {
		panic(value)
	}
}
func _ra6de41792RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6de41792RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6de41792RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6de41792Loop)
	if !_ra6de41792LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6de41792LoopMatches(signal _ra6de41792Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6de41792All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6de41792Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseEndpointRule(value string) (endpointRule, error) {
	endpoint, err := canonicalEndpoint(value)
	if err != nil {
		return endpointRule{}, err
	}
	return endpointRule{raw: endpoint.String(), loopback: isLoopbackURL(endpoint)}, nil
}
