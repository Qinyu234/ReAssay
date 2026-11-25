package modelserver

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reassay/configuration"
	"reassay/llm"
	"reassay/store"
	"reassay/telemetry"
	"time"
)

type Config struct {
	Root                string
	SessionDB           string
	Client              *llm.Client
	Seats               int
	Now                 func() time.Time
	ConfigurationsPath  string
	ProviderEndpoints   []string
	ProviderCredentials map[string]string
}
type Server struct {
	root           string
	client         *llm.Client
	seats          int
	now            func() time.Time
	token          string
	mux            *http.ServeMux
	configurations *configuration.Store
	sessions       *store.Store
	recorder       *telemetry.Recorder
	endpoints      *endpointPolicy
	locks          *sessionLocks
	flights        *flightRegistry
	usage          *ledger
	closers        []io.Closer
}
type infrastructure struct {
	configurations *configuration.Store
	sessions       *store.Store
	recorder       *telemetry.Recorder
	token          string
}

func DefaultRoot() string {
	if home := os.Getenv("REASSAY_HOME"); home != "" {
		return filepath.Join(home, "modelserver")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "reassay", "modelserver")
	}
	return filepath.Join(home, ".reassay", "modelserver")
}
func New(cfg Config) (result1 *Server, result2 error) {
	__ractx := &_ra6ba246feCtx{v0: cfg}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra6ba246feRecoverReturn(value)
	}()
	defer func() {
		_ra6ba246feRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6ba246feCtx struct {
	v0     Config
	t1     *Server
	t2     error
	v3     string
	v4     error
	v5     infrastructure
	v6     *endpointPolicy
	v7     *Server
	defers []func()
}

func (__ractx *_ra6ba246feCtx) _ra6ba246feStep1() {
	__ractx.v3, __ractx.v4 = stateRoot(__ractx.v0.Root)
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra6ba246feReturn)
	}
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feIf2() {
	if __ractx._ra6ba246feCond3() {
		__ractx._ra6ba246feThen4()
	}
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feStep5() {
	__ractx.v5, __ractx.v4 = openInfrastructure(__ractx.v0, __ractx.v3)
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feThen8() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra6ba246feReturn)
	}
}
