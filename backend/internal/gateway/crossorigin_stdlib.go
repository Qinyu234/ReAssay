//go:build go1.25

package gateway

import (
	"net/http"
)

type crossOriginGate struct {
	prot       *http.CrossOriginProtection
	failClosed bool
}

func newCrossOriginGate(trustedOrigin string) crossOriginGate {
	prot := http.NewCrossOriginProtection()
	if err := prot.AddTrustedOrigin(trustedOrigin); err != nil {

		return crossOriginGate{prot: prot, failClosed: true}
	}
	return crossOriginGate{prot: prot}
}

func (g crossOriginGate) allows(r *http.Request) bool {
	if g.prot == nil || g.failClosed {
		return false
	}
	return g.prot.Check(r) == nil
}
