package main

import (
	"fmt"
	"strings"
)

// A Variant is a view over a pre-registry manifest: the AB path needs to name
// an implementation and build it, and the registry is the only place those
// names live. There is no second table of implementations.
type Variant struct {
	Name       string
	Capability string
	Documented string
	Manifest   Manifest
}

// Build instantiates the tool a manifest names. Both the arm name and the
// capability come from the manifest, so an arm cannot claim one thing and run
// another.
func (v Variant) Build() Tool {
	cap, err := CapabilityFor(v.Manifest.Body.Impl)
	if err != nil {
		return unbuildable{name: v.Name, capability: v.Capability, why: err}
	}
	return capTool{name: v.Name, capability: v.Capability, cap: cap}
}

const (
	CapabilityRead  = "read"
	CapabilityWrite = "write"
)

// BaselineVariant is the arm every swap is compared against.
const BaselineVariant = "read@v1"

// capabilityOfManifest maps a manifest to the capability it exposes, through the
// capability its impl names. One source, so the two cannot drift.
func capabilityOfManifest(m Manifest) string {
	if cap, err := CapabilityFor(m.Body.Impl); err == nil && cap.Name != "" {
		return cap.Name
	}
	if strings.HasPrefix(m.ID, "write") {
		return CapabilityWrite
	}
	return CapabilityRead
}

// armIDs are the manifests the AB path offers as comparison arms. Being
// runnable is not the same as being a swappable arm: the registry also holds
// declared capabilities such as tool.fs_write@v1, which resolve but are not
// something a user should pick between. This list names arms; it does not carry
// implementations, so the registry stays the single table of those.
var armIDs = []string{"read@v1", "read@v2", "read@v3", "write@v1"}

// preVariants reads the arm manifests out of the registry, in armIDs order so
// the result is stable across restarts and map iteration.
func (r *Registry) preVariants() []Variant {
	st := r.state()
	out := make([]Variant, 0, len(armIDs))
	for _, id := range armIDs {
		m, ok := st.pre[id]
		if !ok || m.Body.Kind != "atomic" {
			continue
		}
		if _, err := CapabilityFor(m.Body.Impl); err != nil {
			// Declared-only capabilities are visible in the registry but are
			// not swappable arms: there is nothing to run.
			continue
		}
		out = append(out, Variant{
			Name:       m.ID,
			Capability: capabilityOfManifest(m),
			Documented: m.Body.Abstraction,
			Manifest:   m,
		})
	}
	return out
}

// VariantNames lists the runnable arms, in table order.
func (r *Registry) VariantNames() []string {
	variants := r.preVariants()
	names := make([]string, 0, len(variants))
	for _, variant := range variants {
		names = append(names, variant.Name)
	}
	return names
}

// LookupVariant finds one runnable arm by name.
func (r *Registry) LookupVariant(name string) (Variant, error) {
	for _, variant := range r.preVariants() {
		if variant.Name == name {
			return variant, nil
		}
	}
	return Variant{}, fmt.Errorf("%w: %q is not in the table (%s)",
		ErrUnknownVar, name, strings.Join(r.VariantNames(), ", "))
}

// capTool adapts a capability to the AB path's Tool interface. An arm is a
// manifest id plus the capability its impl names, so there is no second list of
// implementations anywhere.
type capTool struct {
	name       string
	capability string
	cap        *Capability
}

func (t capTool) Name() string       { return t.name }
func (t capTool) Capability() string { return t.capability }

// Run applies the capability's pure transform to bytes the caller already
// holds. This is the AB path: it compares two versions of one capability over
// the same input, so it supplies the bytes instead of reading the world.
func (t capTool) Run(in []byte) ([]byte, error) {
	if t.cap.Transform == nil {
		return nil, fmt.Errorf("%w: %s has no pure transform to run over given bytes", ErrNoImpl, t.name)
	}
	return t.cap.Transform(in), nil
}

// unbuildable stands in for a manifest whose impl is missing, so a mistaken arm
// fails with a reason instead of a nil pointer.
type unbuildable struct {
	name       string
	capability string
	why        error
}

func (u unbuildable) Name() string               { return u.name }
func (u unbuildable) Capability() string         { return u.capability }
func (u unbuildable) Run([]byte) ([]byte, error) { return nil, u.why }

// preManifests is the compiled-in pre-registry, shared read-only by everything
// that needs to name an arm. Per-server registries add user manifests on top of
// an identical copy; the pre half never differs, so one instance serves.
var preManifests = seedPreRegistry()

// LookupVariant, VariantNames and Variants read the pre-registry. They exist so
// callers that only need the compiled-in arms do not have to carry a Server.
func LookupVariant(name string) (Variant, error) { return preManifests.LookupVariant(name) }
func VariantNames() []string                     { return preManifests.VariantNames() }
func Variants() []Variant                        { return preManifests.preVariants() }

// preManifestCount is how many manifests the host ships with. Tests assert on
// it instead of a literal, so adding a pre-manifest does not silently break a
// merge-count check.
func preManifestCount() int {
	all, err := preManifests.All()
	if err != nil {
		return 0
	}
	return len(all)
}
