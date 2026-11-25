package modelserver_test

import "encoding/json"

func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcCond20() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIfInit21() {
	__ractx.v11 = json.Unmarshal(__ractx.v9.Bytes(), &__ractx.v10)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep23() {
	__ractx.v7.Close()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep24() {
	__ractx.v0.Fatalf("trace line is not valid JSON: %v\n%s", __ractx.v11, __ractx.v9.Text())
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcThen22() {
	__ractx._ra4dbc6bfcStep23()
	__ractx._ra4dbc6bfcStep24()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIf19() {
	__ractx._ra4dbc6bfcIfInit21()
	if __ractx._ra4dbc6bfcCond20() {
		__ractx._ra4dbc6bfcThen22()
	}
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep25() {
	__ractx.v5 = append(__ractx.v5, __ractx.v10)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcLoop18() {
	{
		__ractx.v10 = *new(modelTraceSpan)
	}
	__ractx._ra4dbc6bfcIf19()
	__ractx._ra4dbc6bfcStep25()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcFor16() {
	for __ractx._ra4dbc6bfcCond17() {
		if _ra4dbc6bfcRunLoop(2, func() {
			__ractx._ra4dbc6bfcLoop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcCond27() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIfInit28() {
	__ractx.v12 = __ractx.v9.Err()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep30() {
	__ractx.v7.Close()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep31() {
	__ractx.v0.Fatalf("read trace file: %v", __ractx.v12)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcThen29() {
	__ractx._ra4dbc6bfcStep30()
	__ractx._ra4dbc6bfcStep31()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIf26() {
	__ractx._ra4dbc6bfcIfInit28()
	if __ractx._ra4dbc6bfcCond27() {
		__ractx._ra4dbc6bfcThen29()
	}
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep32() {
	__ractx.v7.Close()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcLoop9() {
	__ractx._ra4dbc6bfcStep10()
	__ractx._ra4dbc6bfcIf11()
	__ractx._ra4dbc6bfcStep15()
	__ractx._ra4dbc6bfcFor16()
	__ractx._ra4dbc6bfcIf26()
	__ractx._ra4dbc6bfcStep32()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcRange7() {
	__ractx._ra4dbc6bfcRangeValue8()
	for _, __ractx.v6 = range __ractx.t14 {
		if _ra4dbc6bfcRunLoop(1, func() {
			__ractx._ra4dbc6bfcLoop9()
		}) {
			return
		}
	}
}
