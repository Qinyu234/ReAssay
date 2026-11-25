package store

import "database/sql"

func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05Then16() {
	{
		__ractx.t1 = __ractx.v6
		panic(_ra3aed8e05Return)
	}
}
func (__ractx *_ra3aed8e05Ctx) _ra3aed8e05If13() {
	__ractx._ra3aed8e05IfInit15()
	if __ractx._ra3aed8e05Cond14() {
		__ractx._ra3aed8e05Then16()
	}
}
func (__ractx *_ra3aed8e05Ctx) execute() {
	__ractx._ra3aed8e05Step1()
	__ractx._ra3aed8e05If2()
	{
		deferFn := __ractx.v2.Rollback
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra3aed8e05If5()
	__ractx._ra3aed8e05If9()
	__ractx._ra3aed8e05If13()
	{
		__ractx.t1 = __ractx.v2.Commit()
		panic(_ra3aed8e05Return)
	}
}

var _ra3aed8e05Return = &struct{}{}

type _ra3aed8e05Loop struct {
	id        int
	breakLoop bool
}

func _ra3aed8e05RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3aed8e05RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3aed8e05Return {
		panic(value)
	}
}
func _ra3aed8e05RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3aed8e05RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3aed8e05RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3aed8e05Loop)
	if !_ra3aed8e05LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3aed8e05LoopMatches(signal _ra3aed8e05Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3aed8e05All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3aed8e05Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func ensureEventIDColumn(tx *sql.Tx) error {
	var count int
	err := tx.QueryRow(`select count(*) from pragma_table_info('events') where name = 'id'`).Scan(&count)
	if err != nil || count > 0 {
		return err
	}
	_, err = tx.Exec(`alter table events add column id text not null default ''`)
	return err
}
