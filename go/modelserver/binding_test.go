package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reassay/configuration"
	"reassay/llm"
	"reassay/modelserver"
	"strings"
	"testing"
)

func openConfigurations(t *testing.T) (string, *configuration.Store) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "configurations.json")
	store, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("open config store: %v", err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	return path, store
}
func createConfiguration(t *testing.T, store *configuration.Store,
	revision configuration.Revision) (string, configuration.Revision, string) {
	t.Helper()
	created, published, err := store.Create("test configuration", revision)
	if err != nil {
		t.Fatalf("create configuration: %v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("compute digest: %v", err)
	}
	return created.ID, published, digest
}
func newBindingServer(t *testing.T, vendor *fakeVendor,
	configurationsPath string) (*modelserver.Server, *httptest.Server) {
	t.Helper()
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{Root: root,
		ConfigurationsPath: configurationsPath,
		Client: &llm.Client{HTTP: vendor.srv.Client(), Key: func(string) (string, error) {
			return "test-key", nil
		}}, Seats: 2})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	t.Cleanup(func() {
		_ = server.Close()
	})
	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)
	return server, front
}
func postJSON(t *testing.T, front *httptest.Server, token,
	path string, payload any) (result1 *http.Response, result2 []byte) {
	__ractx := &_ra252d6ad5Ctx{v0: t, v1: front, v2: token, v3: path, v4: payload}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra252d6ad5RecoverReturn(value)
	}()
	defer func() {
		_ra252d6ad5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra252d6ad5Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     string
	v3     string
	v4     any
	t5     *http.Response
	t6     []byte
	v7     []byte
	v8     error
	v9     *http.Request
	v10    *http.Response
	v11    []byte
	defers []func()
}

func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step2() {
	__ractx.v7, __ractx.v8 = json.Marshal(__ractx.v4)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Cond4() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step6() {
	__ractx.v0.Fatalf("encode request: %v", __ractx.v8)
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Then5() {
	__ractx._ra252d6ad5Step6()
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5If3() {
	if __ractx._ra252d6ad5Cond4() {
		__ractx._ra252d6ad5Then5()
	}
}
func (__ractx *_ra252d6ad5Ctx) _ra252d6ad5Step7() {
	__ractx.v9, __ractx.v8 = http.NewRequest(http.MethodPost,
		__ractx.v1.URL+__ractx.v3, strings.NewReader(string(__ractx.v7)))
}
