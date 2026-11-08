package main

// A Module is one isolated part of the workspace. Each has its own vocabulary,
// its own state, and its own reversibility; the center records what a module
// says and compares what a module reports, but does not know what its keys mean.
//
// The contract is deliberately method calls plus event records, not a message
// bus. A module is compiled in and called directly; what crosses the boundary is
// the record of what it did. Serialising every call would buy distribution
// before there is a second process to distribute to, and would make the center
// responsible for a wire format no consumer exists for yet.
//
// What the center is allowed to do with a module: ask it for a snapshot, ask it
// to apply committed changes, ask for a digest, and ask whether a key is
// addressable. Everything else — what the keys mean, how a change lands, how it
// is undone — belongs to the module.
type Module interface {
	// Name identifies the module in records. It is stable and part of history.
	Name() string
	// Validate refuses a key this module could not address. The center calls
	// it instead of knowing what a key looks like.
	Validate(key string) error
	// Snapshot reports what the module holds right now, as opaque key -> value.
	// It is a pure read: nothing is committed and no frame is written.
	Snapshot() (map[string]string, error)
	// Apply lands a set of committed changes and returns how to take them back.
	// The undo is used only when the journal refuses the frame afterwards.
	Apply(changes []Change) (undo func(), err error)
	// Digest is a stable hash of this module's share of the state. Two runs that
	// reached the same state report the same digest; that is what makes "the
	// same world" a comparison instead of an opinion.
	Digest(files map[string]string) (string, error)
}
