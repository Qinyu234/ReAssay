package perm

import "reassay/auth"

type Kind string

const (
	KindRead      Kind = "read"
	KindWrite     Kind = "write"
	KindExecute   Kind = "execute"
	KindConfigure Kind = "configure"
	KindDelegate  Kind = "delegate"
)

func (k Kind) String() string { return string(k) }

type Scope struct {
	WorkspaceID     string
	PathPrefix      string
	SessionID       string
	ConfigurationID string
}

type Options struct {
	auth.Options
	Scope    Scope
	Kinds    []Kind
	Delegate bool
}

type Capability struct {
	scope    Scope
	kinds    []Kind
	delegate bool
	rights   auth.Rights
	opts     auth.Options
}
