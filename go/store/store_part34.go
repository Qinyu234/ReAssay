package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

func scanSession(store *Store, row interface{ Scan(dest ...any) error }) (*Session, error) {
	var header Header
	if err := row.Scan(&header.ID, &header.Provider, &header.Model,
		&header.Project, &header.Cwd, &header.CreatedAt, &header.Parent,
		&header.Root, &header.Depth, &header.Kind); err != nil {
		return nil, err
	}
	header.Type = "session"
	header.Version = version
	return &Session{Header: header, store: store}, nil
}
func (s *Store) loadEvents(session *Session) (result1 error) {
	__ractx := &_ra9abd28cdCtx{v0: s, v1: session}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra9abd28cdRecoverReturn(value)
	}()
	defer func() {
		_ra9abd28cdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9abd28cdCtx struct {
	v0     *Store
	v1     *Session
	t2     error
	v3     *sql.Rows
	v4     error
	v5     string
	v6     error
	v7     Event
	v8     error
	defers []func()
}

func (__ractx *_ra9abd28cdCtx) _ra9abd28cdStep1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.db.Query(__ractx.v0.q(sqlSelectPayloads), __ractx.v1.ID())
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdThen4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra9abd28cdReturn)
	}
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdIf2() {
	if __ractx._ra9abd28cdCond3() {
		__ractx._ra9abd28cdThen4()
	}
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdCond6() bool {
	return __ractx.v3.Next()
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdIfInit10() {
	__ractx.v6 = __ractx.v3.Scan(&__ractx.v5)
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdThen11() {
	{
		__ractx.t2 = __ractx.v6
		panic(_ra9abd28cdReturn)
	}
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdIf8() {
	__ractx._ra9abd28cdIfInit10()
	if __ractx._ra9abd28cdCond9() {
		__ractx._ra9abd28cdThen11()
	}
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdCond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdIfInit14() {
	__ractx.v8 = json.Unmarshal([]byte(__ractx.v5), &__ractx.v7)
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdThen15() {
	{
		__ractx.t2 = fmt.Errorf("events for session %s are not valid JSON: %w", __ractx.v1.ID(), __ractx.v8)
		panic(_ra9abd28cdReturn)
	}
}
