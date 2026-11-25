package configuration

import (
	"fmt"
	"sort"
)

func (s *Store) List() ([]Configuration, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Configuration, 0, len(s.configurations))
	for _, record := range s.configurations {
		out = append(out, record.Configuration)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
func (s *Store) Get(id string) (Configuration, Revision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return Configuration{}, Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return record.Configuration, cloneRevision(record.Revisions[len(record.Revisions)-1]), nil
}
func (s *Store) Revisions(id string) ([]RevisionMeta, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	out := make([]RevisionMeta, 0, len(record.Revisions))
	for i := len(record.Revisions) - 1; i >= 0; i-- {
		out = append(out, RevisionMeta{Revision: record.Revisions[i].Revision, CreatedAt: record.Revisions[i].CreatedAt})
	}
	return out, nil
}
func (s *Store) Revision(id string, revision int64) (result1 Revision, result2 error) {
	__ractx := &_rafa753030Ctx{v0: s, v1: id, v2: revision}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rafa753030RecoverReturn(value)
	}()
	defer func() {
		_rafa753030RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafa753030Ctx struct {
	v0     *Store
	v1     string
	v2     int64
	t3     Revision
	t4     error
	v5     *configurationRecord
	v6     bool
	v7     Revision
	defers []func()
	t9     []Revision
}

func (__ractx *_rafa753030Ctx) _rafa753030Step1() {
	__ractx.v0.mu.RLock()
}
func (__ractx *_rafa753030Ctx) _rafa753030Step2() {
	__ractx.v5, __ractx.v6 = __ractx.v0.configurations[__ractx.v1]
}
func (__ractx *_rafa753030Ctx) _rafa753030Cond4() bool {
	return !__ractx.v6
}
func (__ractx *_rafa753030Ctx) _rafa753030Then5() {
	{
		__ractx.t3, __ractx.t4 = Revision{}, fmt.Errorf("%w: %s", ErrNotFound, __ractx.v1)
		panic(_rafa753030Return)
	}
}
func (__ractx *_rafa753030Ctx) _rafa753030If3() {
	if __ractx._rafa753030Cond4() {
		__ractx._rafa753030Then5()
	}
}
func (__ractx *_rafa753030Ctx) _rafa753030RangeValue7() {
	__ractx.t9 = __ractx.v5.Revisions
}
func (__ractx *_rafa753030Ctx) _rafa753030Cond10() bool {
	return __ractx.v7.Revision == __ractx.v2
}
