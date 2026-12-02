// Package fsops implements ReAssay's fs_* operator layer: the only place in
// the backend that turns a workspace-relative path plus operator arguments
// into host filesystem effects.
//
// # Layering (fixed, do not invert)
//
//	wire (gateway)      JSON-RPC params            docs/schema_and_contracts.md §3
//	  -> ops            ctx, Gate, args            this package
//	    -> Guard        lexical validation         internal/securepath at integration
//	    -> Gate         authority + taint          internal/eh / PDP
//	    -> Root         handles, never strings     os.Root (Go >= 1.25)
//
// Every operator follows the same three steps and no others:
//
//  1. Guard.Clean(args.Path) - a lexical refusal happens before any syscall,
//     so a hazard path (ADS, 8.3 alias, `..`, drive letter, UNC, reserved
//     name, trailing dot/space, case-folding hazard) never reaches Root.
//  2. Gate - CheckRead/CheckWrite, then (for reads) the synchronous taint
//     commit. See gate.go for the ordering proof obligation.
//  3. Root - every path handed to Root is the canonical forward-slash form
//     produced by step 1. No operator ever joins a mount prefix onto a path
//     and never calls os.Open/os.OpenFile directly: Root is the boundary and
//     the test fake asserts that no other call shape was used.
//
// # Why paths are strings here but handles below
//
// docs/research/filesystem_tools.md item 16 requires one *os.Root per mount
// and a component-at-a-time, race-free walk. Root.XXX(name) performs exactly
// that walk internally and returns *os.File handles; the operator layer is
// therefore allowed to hold relative names (they are validated, cheap, and
// needed for compensation records) but never opens a name it did not get back
// from Guard.Clean.
//
// # Mutation shape (item 20)
//
// Tee/Sed/Rm/Mv/Cp do not have an "undo" in the usual sense. Each returns a
// Compensation: an ordered list of steps whose kinds are limited to
//
//	rebind_path  the path now names blob B (or names nothing, for removal)
//	move_path    rename From -> To
//
// A compensation never describes an in-place merge, truncate or partial
// restoration. The pre-image bytes are handed to BlobStore before the host
// mutation (CAS-first, host-materialize-second, docs/filesystem.md §1), and a
// test that applies the operator and then its compensation must observe a
// byte-identical tree.
package fsops
