package securepath

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

type Sibling struct {
	Name string
	Key  string
}

// SAFETY: sibling Key is a struct field, not a delimited string (no collision forge).
type siblingGroup struct {
	key   string
	names []string
}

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

func collidingGroups(groups []siblingGroup) []siblingGroup {
	out := make([]siblingGroup, 0, len(groups))
	for _, g := range groups {
		if len(g.names) > 1 {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b siblingGroup) int { return strings.Compare(a.key, b.key) })
	return out
}

func smallestName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	return sorted[0]
}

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

func foldOrIdentity(fold func(string) string) func(string) string {
	if fold != nil {
		return fold
	}
	return func(s string) string { return s }
}
