package filesystem

import "reassay/codemode"

func stageDetails(index int, stage codemode.Stage, userID string) (Atom, Provenance) {
	info := Atom{Stage: index + 1, Cmd: stage.Source}
	proof := Provenance{Stage: info.Stage, Source: stage.Source,
		Operator: stage.Operator, UserID: userID, Effects: stage.Effects}
	return info, proof
}
func applyAtomResult(reply *Reply, info *Atom, proof *Provenance, result atomResult) {
	__ractx := &_ra44260b30Ctx{v0: reply, v1: info, v2: proof, v3: result}
	defer func() {
		value := recover()
		_ra44260b30RecoverReturn(value)
	}()
	defer func() {
		_ra44260b30RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra44260b30Ctx struct {
	v0     *Reply
	v1     *Atom
	v2     *Provenance
	v3     atomResult
	defers []func()
}

func (__ractx *_ra44260b30Ctx) _ra44260b30Step1() {
	__ractx.v1.Exit, __ractx.v1.Seq, __ractx.v1.Changed = __ractx.v3.exit, __ractx.v3.seq, __ractx.v3.changed
	__ractx.v2.Exit, __ractx.v2.Seq = __ractx.v3.exit, __ractx.v3.seq
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Cond3() bool {
	return __ractx.v3.err != nil
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Step5() {
	__ractx.v1.Err = __ractx.v3.err.Error()
	__ractx.v2.Err = __ractx.v1.Err
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Then4() {
	__ractx._ra44260b30Step5()
}
func (__ractx *_ra44260b30Ctx) _ra44260b30If2() {
	if __ractx._ra44260b30Cond3() {
		__ractx._ra44260b30Then4()
	}
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Step6() {
	__ractx.v0.Atoms = append(__ractx.v0.Atoms, *__ractx.v1)
	__ractx.v0.Provenance = append(__ractx.v0.Provenance, *__ractx.v2)
	__ractx.v0.Seq = __ractx.v1.Seq
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Step7() {
	__ractx.v0.Changed = append(__ractx.v0.Changed, __ractx.v1.Changed...)
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Step8() {
	__ractx.v0.Reads = append(__ractx.v0.Reads, __ractx.v3.reads...)
	__ractx.v0.Exit = __ractx.v3.exit
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Step9() {
	__ractx.v0.Err = __ractx.v3.err
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Cond11() bool {
	return __ractx.v3.err != nil && __ractx.v3.exit == 0
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Step13() {
	__ractx.v0.Exit = 1
}
func (__ractx *_ra44260b30Ctx) _ra44260b30Then12() {
	__ractx._ra44260b30Step13()
}
func (__ractx *_ra44260b30Ctx) _ra44260b30If10() {
	if __ractx._ra44260b30Cond11() {
		__ractx._ra44260b30Then12()
	}
}
