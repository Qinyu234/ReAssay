package world

import (
	"fmt"
	"strings"
)

type Effect struct {
	Tier         int    `json:"tier"`
	Resource     string `json:"resource"`
	Identity     string `json:"identity"`
	Before       string `json:"before,omitempty"`
	After        string `json:"after,omitempty"`
	Compensation string `json:"compensation"`
	Why          string `json:"why,omitempty"`
}

type ErrIrreversible struct {
	Tier         int
	Resource     string
	Compensation string
}

func (e ErrIrreversible) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b,
		"Undo stops here: this step's effect happens outside the worl"+
			"d (tier %d, %s) and has no byte-level inverse.\n", e.Tier, e.Resource)
	if e.Compensation != "" {
		b.WriteString("Compensation (you must run it yourself; we will not run it for you):\n  ")
		b.WriteString(e.Compensation)
		b.WriteString("\n")
	} else {
		b.WriteString("No compensation: this kind of effect is truly irreversible a" +
			"nd can only be recorded as having happened.\n")
	}
	return b.String()
}

func irreversibleError(e Effect) error {
	resource := e.Resource
	if e.Identity != "" {
		resource += " " + e.Identity
	}
	return ErrIrreversible{Tier: e.Tier, Resource: resource, Compensation: e.Compensation}
}
