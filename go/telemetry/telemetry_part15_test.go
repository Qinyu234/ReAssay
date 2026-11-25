package telemetry

import (
	"net/http"
	"net/http/httptest"

	"go.opentelemetry.io/otel/trace"
)

func (__ractx *_ra4cba08beCtx) _ra4cba08beIf2() {
	if __ractx._ra4cba08beCond3() {
		__ractx._ra4cba08beThen4()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep6() {
	__ractx.v3, __ractx.v2 = Open(__ractx.v0.TempDir())
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep10() {
	__ractx.v0.Fatalf("Open B: %v", __ractx.v2)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen9() {
	__ractx._ra4cba08beStep10()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf7() {
	if __ractx._ra4cba08beCond8() {
		__ractx._ra4cba08beThen9()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep11() {
	__ractx.v4 = httptest.NewServer(__ractx.v3.Middleware("b",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})))
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep12() {
	__ractx.v5 = make(chan struct{})
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep13() {
	__ractx.v6 = httptest.NewServer(__ractx.v1.Middleware("a",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, clientSpan := __ractx.v1.Start(r.Context(), "call-b", trace.SpanKindClient)
			defer func() {
				clientSpan.End()
				close(__ractx.v5)
			}()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, __ractx.v4.URL+"/hello", nil)
			if err != nil {
				__ractx.v0.Errorf("build request: %v", err)
				return
			}
			__ractx.v1.Inject(ctx, req.Header)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				__ractx.v0.Errorf("request B: %v", err)
				return
			}
			if err := resp.Body.Close(); err != nil {
				__ractx.v0.Errorf("close response body: %v", err)
			}
			w.WriteHeader(http.StatusOK)
		})))
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep14() {
	__ractx.v7, __ractx.v2 = http.Get(__ractx.v6.URL + "/")
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond16() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep18() {
	__ractx.v0.Fatalf("request A: %v", __ractx.v2)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen17() {
	__ractx._ra4cba08beStep18()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf15() {
	if __ractx._ra4cba08beCond16() {
		__ractx._ra4cba08beThen17()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond20() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIfInit21() {
	__ractx.v8 = __ractx.v7.Body.Close()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep23() {
	__ractx.v0.Fatalf("close response body: %v", __ractx.v8)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen22() {
	__ractx._ra4cba08beStep23()
}
