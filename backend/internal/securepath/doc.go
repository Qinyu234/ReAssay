// Package securepath implements the LEXICAL half of ReAssay's safe-path
// resolver: the NTFS hazard table from docs/research/filesystem_tools.md item 16
// and the "Canonical Path Guard" row of docs/workspace.md §1.
//
// # Scope, and what this package deliberately does not do
//
// This package performs no I/O of any kind. It does not stat, open, resolve
// symlinks, call GetLongPathName, or touch os.Root. Every function here is a pure
// function of its string arguments (plus, for the collision helpers, a
// caller-supplied listing). That is what makes it exactly fuzzable, and it is the
// whole reason the layer is separable at all.
//
// The reason it can be lexical *at all* is that the hazards below are decided
// before the syscall. As item 16 records: `New-Item "trail."` and
// `New-Item "trail "` both silently created a file named `trail`; NTFS resolves
// 8.3 aliases transparently; and os.Root's main NtCreateFile path lets `:`
// through (only its pre-OBJ_DONT_REPARSE fallback rejects it). The OS is not
// going to tell us, so we refuse first.
//
// # Layering
//
//	ValidateComponent   one path element, no separators      (component.go)
//	ValidateRelative    a forward-slash separated rel path   (relative.go)
//	IsShortName         the 8.3 alias shape test             (component.go)
//	CheckSiblings       a listing, for collision registration (collision.go)
//	CheckNoCollision    one candidate against a listing       (collision.go)
//
// # Rules that are policy, not OS behaviour
//
// Two rules here are ours rather than NTFS's, and both are stated in
// docs/workspace.md §1 "Canonical Path Guard":
//
//   - `.git`, `.env`, `.reassay` are refused as path elements. This guard is
//     about *reaching* those paths through the workspace view, so nested
//     occurrences are refused too, and the check folds case per component --
//     otherwise `.GIT/` is a trivial bypass on a case-insensitive host.
//   - non-ASCII names are ALLOWED, but only when every rune is a printable
//     non-space character in a letter/digit/mark/punctuation class, and not one
//     of the runes that impersonate a separator or an ADS colon. The specific
//     device-name hazard is the superscript/subscript lookalike set
//     (COM¹ COM² COM³ LPT¹ LPT² LPT³), refused explicitly. See
//     checkNonASCIIRune and confusableSeparators.
//
// # Why nothing here is normalised
//
// No function transliterates, folds, trims, or cleans its input to make it
// acceptable. A validator that rewrites the string makes the validated value
// differ from the value the caller later hands to the OS, which is the entire bug
// class this package exists to prevent. Inputs are either refused with a specific
// ErrKind or returned unchanged.
package securepath
