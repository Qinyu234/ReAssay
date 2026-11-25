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

func bindConfigurationRevision(ref *ConfigurationRef, revision configuration.Revision) (configuration.Revision, *ConfigurationBinding, error) {
	digest, err := configuration.Digest(revision)
	if err != nil {
		return configuration.Revision{}, nil, wrapFail(errInternal, err, "failed to compute configuration digest")
	}
	if ref.Digest != "" && ref.Digest != digest {
		return configuration.Revision{}, nil, fail(errConflict, "configuration digest mismatch")
	}
	binding := &ConfigurationBinding{ID: ref.ID, Revision: revision.Revision, Digest: digest}
	return revision, binding, nil
}
