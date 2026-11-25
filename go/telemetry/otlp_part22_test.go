package telemetry

import (
	"encoding/base64"
	"testing"
)

type _raa29253c4Ctx struct {
	v0 *testing.T
	v1 string
	v2 []struct {
		name     string
		env      map[string]string
		endpoint string
		disabled string
		headers  map[string]string
	}
	v3 struct {
		name     string
		env      map[string]string
		endpoint string
		disabled string
		headers  map[string]string
	}
	defers []func()
	t5     []struct {
		name     string
		env      map[string]string
		endpoint string
		disabled string
		headers  map[string]string
	}
}

func (__ractx *_raa29253c4Ctx) _raa29253c4Step1() {
	__ractx.v1 = "Basic " + base64.StdEncoding.EncodeToString([]byte("pk:sk"))
}
