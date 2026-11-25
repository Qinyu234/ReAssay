package modelserver

import (
	"reassay/configuration"
	"reassay/store"
	"reassay/telemetry"
)

func closeStore(value *store.Store) error {
	if value == nil {
		return nil
	}
	return value.Close()
}

func closeConfigurations(value *configuration.Store) error {
	if value == nil {
		return nil
	}
	return value.Close()
}

func closeRecorder(value *telemetry.Recorder) error {
	if value == nil {
		return nil
	}
	return value.Close()
}
