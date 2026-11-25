package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
)

func schemaStatements() []string {
	var statements []string
	for _, statement := range strings.Split(schema, ";") {
		if statement = strings.TrimSpace(statement); statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}
func Queries() []string {
	queries := []string{sqlSelectCombo, sqlInsertSession,
		sqlSelectByID, sqlSelectAll, sqlSelectIDs, sqlInsertMeta,
		sqlSelectParentRoot, sqlSelectChildren, sqlSelectPayloads,
		sqlSelectNextSeq, sqlCountKill, sqlInsertEvent, sqlTouch, sqlLockSession, sqlSearchSessions}
	return append(queries, schemaStatements()...)
}
func Open(url string) (result1 *Store, result2 error) {
	__ractx := &_raad526d9dCtx{v0: url}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raad526d9dRecoverReturn(value)
	}()
	defer func() {
		_raad526d9dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raad526d9dCtx struct {
	v0     string
	t1     *Store
	t2     error
	v3     string
	v4     error
	v5     error
	v6     *sql.DB
	v7     error
	defers []func()
}

func (__ractx *_raad526d9dCtx) _raad526d9dStep1() {
	__ractx.v3, __ractx.v4 = databasePath(__ractx.v0)
}
func (__ractx *_raad526d9dCtx) _raad526d9dCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raad526d9dCtx) _raad526d9dThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_raad526d9dReturn)
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dIf2() {
	if __ractx._raad526d9dCond3() {
		__ractx._raad526d9dThen4()
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dCond6() bool {
	return __ractx.v0 == ""
}
func (__ractx *_raad526d9dCtx) _raad526d9dCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raad526d9dCtx) _raad526d9dIfInit10() {
	__ractx.v5 = os.MkdirAll(filepath.Dir(__ractx.v3), 0o755)
}
func (__ractx *_raad526d9dCtx) _raad526d9dThen11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v5
		panic(_raad526d9dReturn)
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dIf8() {
	__ractx._raad526d9dIfInit10()
	if __ractx._raad526d9dCond9() {
		__ractx._raad526d9dThen11()
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dThen7() {
	__ractx._raad526d9dIf8()
}
func (__ractx *_raad526d9dCtx) _raad526d9dIf5() {
	if __ractx._raad526d9dCond6() {
		__ractx._raad526d9dThen7()
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dStep12() {
	__ractx.v6, __ractx.v4 = sql.Open(sqliteDriver, sqliteDSN(__ractx.v3))
}
