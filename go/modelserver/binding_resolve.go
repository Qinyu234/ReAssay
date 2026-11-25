package modelserver

import (
	"errors"
	"fmt"
	"net/http"
	"reassay/configuration"
)

func (s *Server) resolveConfiguration(ref *ConfigurationRef) (configuration.Revision, *ConfigurationBinding, error) {
	if err := validateConfigurationRef(ref); err != nil {
		return configuration.Revision{}, nil, err
	}
	revision, err := s.loadConfigurationRevision(ref)
	if err != nil {
		return configuration.Revision{}, nil, err
	}
	return bindConfigurationRevision(ref, revision)
}
func validateConfigurationRef(ref *ConfigurationRef) error {
	if ref == nil {
		return fail(errInvalid, "missing configuration")
	}
	if ref.ID == "" {
		return fail(errInvalid, "configuration.id must not be empty")
	}
	return nil
}
func (s *Server) loadConfigurationRevision(ref *ConfigurationRef) (configuration.Revision, error) {
	if err := s.configurations.Reload(); err != nil {
		return configuration.Revision{}, wrapFail(errInternal, err, "failed to reload configuration store")
	}
	revision, err := readConfigurationRevision(s.configurations, ref)
	if err != nil {
		return configuration.Revision{}, configurationReadError(ref, err)
	}
	return revision, nil
}
func readConfigurationRevision(store *configuration.Store, ref *ConfigurationRef) (configuration.Revision, error) {
	if ref.Revision > 0 {
		return store.Revision(ref.ID, ref.Revision)
	}
	_, revision, err := store.Get(ref.ID)
	return revision, err
}
func configurationReadError(ref *ConfigurationRef, err error) error {
	if errors.Is(err, configuration.ErrNotFound) {
		return fail(errNotFound, "configuration %s not found", ref.ID)
	}
	return wrapFail(errInternal, err, fmt.Sprintf("failed to read configuration %s", ref.ID))
}
func writeBindingError(w http.ResponseWriter, err error) {
	writeServiceError(w, err)
}
func bindConfigurationRevision(ref *ConfigurationRef,
	revision configuration.Revision) (result1 configuration.Revision, result2 *ConfigurationBinding, result3 error) {
	__ractx := &_ra7d01ecf5Ctx{v0: ref, v1: revision}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra7d01ecf5RecoverReturn(value)
	}()
	defer func() {
		_ra7d01ecf5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7d01ecf5Ctx struct {
	v0     *ConfigurationRef
	v1     configuration.Revision
	t2     configuration.Revision
	t3     *ConfigurationBinding
	t4     error
	v5     string
	v6     error
	v7     *ConfigurationBinding
	defers []func()
}

func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5Step1() {
	__ractx.v5, __ractx.v6 = configuration.Digest(__ractx.v1)
}
func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5Cond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5Then4() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = configuration.Revision{},
			nil, wrapFail(errInternal, __ractx.v6, "failed to compute configuration digest")
		panic(_ra7d01ecf5Return)
	}
}
func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5If2() {
	if __ractx._ra7d01ecf5Cond3() {
		__ractx._ra7d01ecf5Then4()
	}
}
func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5Cond6() bool {
	return __ractx.v0.Digest != "" && __ractx.v0.Digest != __ractx.v5
}
