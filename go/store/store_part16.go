package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func (__ractx *_ra8c309d2aCtx) _ra8c309d2aThen4() {
	{
		__ractx.t6, __ractx.t7 = nil, __ractx.v8
		panic(_ra8c309d2aReturn)
	}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aIf1() {
	__ractx._ra8c309d2aIfInit3()
	if __ractx._ra8c309d2aCond2() {
		__ractx._ra8c309d2aThen4()
	}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aCond6() bool {
	return strings.TrimSpace(__ractx.v4) == ""
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aThen7() {
	{
		__ractx.t6, __ractx.t7 = nil, errors.New("parent must not be empty")
		panic(_ra8c309d2aReturn)
	}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aIf5() {
	if __ractx._ra8c309d2aCond6() {
		__ractx._ra8c309d2aThen7()
	}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aCond9() bool {
	return __ractx.v5 < 0
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aThen10() {
	{
		__ractx.t6, __ractx.t7 = nil, errors.New("depth must not be negative")
		panic(_ra8c309d2aReturn)
	}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aIf8() {
	if __ractx._ra8c309d2aCond9() {
		__ractx._ra8c309d2aThen10()
	}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aStep11() {
	__ractx.v9 = sessionMeta{parent: __ractx.v4, depth: __ractx.v5, kind: "subagent"}
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aStep12() {
	__ractx.v10 = func(ctx context.Context, tx *sql.Tx) error {
		if __ractx.v0.lock != "" {
			var locked string
			if err := tx.QueryRowContext(ctx, __ractx.v0.q(__ractx.v0.lock), __ractx.v4).Scan(&locked); err != nil {
				if err == sql.ErrNoRows {
					return fmt.Errorf("no session named %s", __ractx.v4)
				}
				return err
			}
		}
		var root string
		if err := tx.QueryRowContext(ctx, __ractx.v0.q(sqlSelectParentRoot), __ractx.v4).Scan(&root); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("no session named %s", __ractx.v4)
			}
			return err
		}
		var kills int
		if err := tx.QueryRowContext(ctx, __ractx.v0.q(sqlCountKill), __ractx.v4).Scan(&kills); err != nil {
			return err
		}
		if kills > 0 {
			return ErrKilled
		}
		if root == "" {
			root = __ractx.v4
		}
		__ractx.v9.root = root
		return nil
	}
}
func (__ractx *_ra8c309d2aCtx) execute() {
	__ractx._ra8c309d2aIf1()
	__ractx._ra8c309d2aIf5()
	__ractx._ra8c309d2aIf8()
	__ractx._ra8c309d2aStep11()
	__ractx._ra8c309d2aStep12()
	{
		__ractx.t6, __ractx.t7 = __ractx.v0.insertSessionWithMeta(__ractx.v1,
			__ractx.v2, __ractx.v3, &__ractx.v9, __ractx.v10)
		panic(_ra8c309d2aReturn)
	}
}

var _ra8c309d2aReturn = &struct{}{}

type _ra8c309d2aLoop struct {
	id        int
	breakLoop bool
}
