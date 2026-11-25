package configuration_test

import (
	"os"
	"path/filepath"
	"reassay/configuration"
	"strings"
	"testing"
)

func TestCorruptFileRejected(t *testing.T) {
	valid := "{\"id\":\"configuration_a\",\"name\":\"A\",\"latestRevision\":1,\"creat" +
		"edAt\":1,\"updatedAt\":1,\"revisions\":[{\"revision\":1,\"createdAt\"" +
		":1,\"provider\":\"\",\"model\":\"\",\"persona\":\"\",\"instructions\":[],\"" +
		"components\":[],\"budget\":{\"contextTokens\":0,\"maxSteps\":0,\"con" +
		"currency\":0},\"params\":{\"temperature\":0,\"maxOutput\":0,\"thinki" + "ng\":\"\"}}]}"
	wrapped := `{"configurations":[` + valid + `]}`
	cases := []struct {
		name string
		data string
	}{{"malformed", `{"configurations":[`}, {"null", `null`},
		{"array", `[]`}, {"empty id", `{"configurations":[{"id":""}]}`},
		{"duplicate id", `{"configurations":[` + valid + `,` + valid + `]}`},
		{"revision mismatch", strings.Replace(wrapped, `"latestRevision":1`,
			`"latestRevision":2`, 1)}, {"bad revision sequence",
			strings.Replace(wrapped, `"revision":1`, `"revision":2`, 1)},
		{"empty name", strings.Replace(wrapped, `"name":"A"`, `"name":""`, 1)}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "configurations.json")
			if err := os.WriteFile(path, []byte(tc.data), 0o600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			store, err := configuration.Open(path)
			if err == nil {
				store.Close()
				t.Fatalf("Open accepted corrupt file: %s", tc.data)
			}
		})
	}
}
func TestReloadSeesRevisionPublishedByAnotherStore(t *testing.T) {
	__ractx := &_ra7917ec1bCtx{v0: t}
	defer func() {
		value := recover()
		_ra7917ec1bRecoverReturn(value)
	}()
	defer func() {
		_ra7917ec1bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7917ec1bCtx struct {
	v0     *testing.T
	v1     string
	v2     *configuration.Store
	v3     configuration.Configuration
	v4     error
	v5     *configuration.Store
	v6     configuration.Revision
	v7     error
	v8     error
	v9     error
	v10    configuration.Revision
	v11    configuration.Configuration
	v12    configuration.Revision
	defers []func()
}

func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "configurations.json")
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep2() {
	__ractx.v2 = openStore(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep3() {
	__ractx.v3, _, __ractx.v4 = __ractx.v2.Create("Draft", fullRevision())
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep7() {
	__ractx.v0.Fatalf("Create: %v", __ractx.v4)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen6() {
	__ractx._ra7917ec1bStep7()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf4() {
	if __ractx._ra7917ec1bCond5() {
		__ractx._ra7917ec1bThen6()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep8() {
	__ractx.v5, __ractx.v4 = configuration.Open(__ractx.v1)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond10() bool {
	return __ractx.v4 != nil
}
