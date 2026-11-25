package bash

type reassayLite67da4f9Capture struct {
	v0 *_ra4317608bCtx
}

func (__liftctx *reassayLite67da4f9Capture) reassayLite67da4f9(i int) bool {
	if i > 0 && !boundary(__liftctx.v0.v8[i-1]) {
		return false
	}
	if i+1 < len(__liftctx.v0.v8) && !boundary(__liftctx.v0.v8[i+1]) {
		return false
	}
	return true
}
