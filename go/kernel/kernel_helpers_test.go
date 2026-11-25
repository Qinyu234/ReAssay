package kernel

import "testing"

func mustStamp(t *testing.T, k *K) string {
	t.Helper()
	return k.clock.Last().String()
}

func mustRead(t *testing.T, k *K, path string) string {
	t.Helper()
	b, err := k.World().ReadBytes(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}
