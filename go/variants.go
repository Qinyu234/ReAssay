package main

import (
	"fmt"
	"strings"
)

type Variant struct {
	Name       string
	Capability string
	Documented string
	build      func() Tool
}

func (v Variant) Build() Tool { return v.build() }

const CapabilityRead = "read"

var variants = []Variant{
	{
		Name:       "read@1",
		Capability: CapabilityRead,
		Documented: "returns the observed bytes verbatim, with a v1 prefix. The baseline.",
		build:      func() Tool { return readEcho{} },
	},
	{
		Name:       "read@2",
		Capability: CapabilityRead,
		Documented: "returns the observed bytes upper-cased, with a v2 prefix. One variable: case normalisation.",
		build:      func() Tool { return readUpper{} },
	},
	{
		Name:       "read@3",
		Capability: CapabilityRead,
		Documented: "returns the observed bytes trimmed, with a v3 prefix. One variable: leading and trailing whitespace.",
		build:      func() Tool { return readTrim{} },
	},
}

func VariantNames() []string {
	names := make([]string, 0, len(variants))
	for _, variant := range variants {
		names = append(names, variant.Name)
	}
	return names
}

func Variants() []Variant { return append([]Variant(nil), variants...) }

func LookupVariant(name string) (Variant, error) {
	for _, variant := range variants {
		if variant.Name == name {
			return variant, nil
		}
	}
	return Variant{}, fmt.Errorf("%w: %q is not in the table (%s)",
		ErrUnknownVar, name, strings.Join(VariantNames(), ", "))
}

const BaselineVariant = "read@1"

type readEcho struct{}

func (readEcho) Name() string       { return "read@1" }
func (readEcho) Capability() string { return CapabilityRead }
func (readEcho) Run(in []byte) ([]byte, error) {
	return append([]byte("v1:"), in...), nil
}

type readUpper struct{}

func (readUpper) Name() string       { return "read@2" }
func (readUpper) Capability() string { return CapabilityRead }
func (readUpper) Run(in []byte) ([]byte, error) {
	return []byte("v2:" + strings.ToUpper(string(in))), nil
}

type readTrim struct{}

func (readTrim) Name() string       { return "read@3" }
func (readTrim) Capability() string { return CapabilityRead }
func (readTrim) Run(in []byte) ([]byte, error) {
	return []byte("v3:" + strings.TrimSpace(string(in))), nil
}
