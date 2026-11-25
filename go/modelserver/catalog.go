package modelserver

import (
	"io"
	"net/http"
	"reassay/configuration"
	"reassay/localtoken"
)

type catalogRequest struct {
	Configuration *ConfigurationRef `json:"configuration"`
	Tools         []Tool            `json:"tools"`
}
type catalogResponse struct {
	Configuration *ConfigurationBinding `json:"configuration"`
	Tools         []Tool                `json:"tools"`
	Unavailable   []string              `json:"unavailable"`
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra2a53b042Ctx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra2a53b042RecoverReturn(value)
	}()
	defer func() {
		_ra2a53b042RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2a53b042Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     []byte
	v4     error
	v5     catalogRequest
	v6     error
	v7     configuration.Revision
	v8     *ConfigurationBinding
	defers []func()
}

func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond2() bool {
	return __ractx.v2.Method != http.MethodPost
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step4() {
	writeError(__ractx.v1, http.StatusMethodNotAllowed, "/v1/catalog accepts POST only")
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then3() {
	__ractx._ra2a53b042Step4()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If1() {
	if __ractx._ra2a53b042Cond2() {
		__ractx._ra2a53b042Then3()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond6() bool {
	return !localtoken.Check(__ractx.v2, __ractx.v0.token)
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step8() {
	writeError(__ractx.v1, http.StatusUnauthorized,
		"Authorization: Bearer <token> is required; the token is in t"+"he token file in the state directory")
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then7() {
	__ractx._ra2a53b042Step8()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If5() {
	if __ractx._ra2a53b042Cond6() {
		__ractx._ra2a53b042Then7()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step9() {
	__ractx.v3, __ractx.v4 = io.ReadAll(io.LimitReader(__ractx.v2.Body, maxBody+1))
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step13() {
	writeError(__ractx.v1, http.StatusBadRequest, "failed to read request body: "+__ractx.v4.Error())
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then12() {
	__ractx._ra2a53b042Step13()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If10() {
	if __ractx._ra2a53b042Cond11() {
		__ractx._ra2a53b042Then12()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond15() bool {
	return len(__ractx.v3) > maxBody
}
