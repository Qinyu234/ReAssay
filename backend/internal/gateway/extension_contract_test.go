package gateway_test

import (
	"sort"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/manifest"
)

// UI EXTENSION methods the SPA already calls (app/README.md deviations #1).
// They must become first-class contract methods before live HttpGateway can work.
var uiExtensionMethods = []string{
	"branch.head",
	"snapshot.get",
	"tree.list",
	"trace.query",
	"fs.grep",
}

func TestUIExtensionsPinnedInManifest(t *testing.T) {
	names := map[string]struct{}{}
	for _, n := range manifest.Names() {
		names[n] = struct{}{}
	}
	var missing []string
	for _, m := range uiExtensionMethods {
		if _, ok := names[m]; !ok {
			missing = append(missing, m)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Fatalf("UI EXTENSION methods missing from manifest (pin api_contract + tools_golden first): %v", missing)
	}
}

func TestUIExtensionsRoutableHumanPlane(t *testing.T) {
	routes := gateway.NewRoutes()
	var missing []string
	for _, m := range uiExtensionMethods {
		route, ok := routes.Lookup(m)
		if !ok {
			missing = append(missing, m)
			continue
		}
		if route.Plane != gateway.PlaneHuman {
			t.Errorf("%s plane = %v, want PlaneHuman (UI read path)", m, route.Plane)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Fatalf("UI EXTENSION methods not routable: %v", missing)
	}
}
