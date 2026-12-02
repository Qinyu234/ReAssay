package securepath

import (
	"fmt"
	"sort"
)

// Sibling is one entry of a directory listing as the caller observed it. The
// caller supplies the case-folded key because the correct fold differs per host
// (NTFS uses a fixed uppercase table, macOS APFS uses NFD + case folding);
// securepath must not guess.
type Sibling struct {
	// Name is the name as stored on disk, unmodified.
	Name string
	// Key is Name folded by the host's own rule. Two siblings collide exactly
	// when their keys are equal.
	Key string
}

// siblingGroup is one set of siblings sharing a folded key.
//
// SAFETY: this is a struct rather than a delimited string on purpose. An earlier
// version packed (key, name) into one NUL-separated string and split it back
// apart, and a directory entry whose key contains a NUL byte -- reachable through
// the fuzz corpus -- mis-split the pair and panicked. A struct has no delimiter
// to forge.
type siblingGroup struct {
	key   string
	names []string
}

// CheckSiblings reports case-colliding and exactly-duplicated siblings in a
// listing. It returns nil when the listing is registerable.
//
// # Determinism
//
// The reported name is always the lexicographically smallest member of a
// colliding group, and groups are considered in sorted key order, so the verdict
// does not depend on listing order. FuzzCaseCollision asserts exactly that:
// permuting the listing cannot change the verdict or its message.
func CheckSiblings(siblings []Sibling) error {
	groups := groupSiblings(siblings)
	colliding := collidingGroups(groups)
	if len(colliding) == 0 {
		return nil
	}
	first := colliding[0]
	kind := KindCaseCollision
	if allEqual(first.names) {
		kind = KindDuplicateName
	}
	return newError(kind, smallestName(first.names),
		fmt.Sprintf("%d siblings share the folded key %q", len(first.names), first.key))
}

// groupSiblings buckets names by their folded key.
func groupSiblings(siblings []Sibling) []siblingGroup {
	index := make(map[string]int, len(siblings))
	groups := make([]siblingGroup, 0, len(siblings))
	for _, s := range siblings {
		if i, ok := index[s.Key]; ok {
			groups[i].names = append(groups[i].names, s.Name)
			continue
		}
		index[s.Key] = len(groups)
		groups = append(groups, siblingGroup{key: s.Key, names: []string{s.Name}})
	}
	return groups
}

// collidingGroups returns the groups holding more than one name, sorted by key so
// the reported group is stable.
func collidingGroups(groups []siblingGroup) []siblingGroup {
	out := make([]siblingGroup, 0, len(groups))
	for _, g := range groups {
		if len(g.names) > 1 {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

// smallestName returns the lexicographically smallest name. names is never empty
// here because it comes from a colliding group.
func smallestName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	out := names[0]
	for _, n := range names[1:] {
		if n < out {
			out = n
		}
	}
	return out
}

// CheckNoCollision reports whether candidate can be added to a directory whose
// current entries are siblings, given the caller's fold function. It is the
// registration-time check from docs/workspace.md: the new name must not fold to
// the same key as anything already present.
//
// fold must be total and idempotent; passing nil means "exact match only".
//
// Both sides are folded, not just the candidate: Sibling.Key is caller-supplied
// and a caller that forgets to fold it would otherwise get a silent accept of
// "readme.md" next to "Readme.md". Folding an already-folded key is a no-op for
// any sane fold, which removes the entire failure mode.
func CheckNoCollision(candidate string, siblings []Sibling, fold func(string) string) error {
	if err := ValidateComponent(candidate); err != nil {
		return err
	}
	apply := foldOrIdentity(fold)
	key := apply(candidate)
	for _, s := range siblings {
		if apply(s.Key) != key {
			continue
		}
		kind := KindCaseCollision
		if s.Name == candidate {
			kind = KindDuplicateName
		}
		return newError(kind, candidate,
			fmt.Sprintf("folds to the same key as existing %q", s.Name))
	}
	return nil
}

// foldOrIdentity returns fold, or the identity function when fold is nil.
func foldOrIdentity(fold func(string) string) func(string) string {
	if fold != nil {
		return fold
	}
	return func(s string) string { return s }
}
