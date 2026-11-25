package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestIndependentTasksCompleteOutOfOrderResultsStayOrdered(t *testing.T) {
	__ractx := &_rab2d4e883Ctx{v0: t}
	defer func() {
		value := recover()
		_rab2d4e883RecoverReturn(value)
	}()
	defer func() {
		_rab2d4e883RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab2d4e883Ctx struct {
	v0     *testing.T
	v1     chan struct{}
	v2     sync.Mutex
	v3     []string
	v4     context.Context
	v5     context.CancelFunc
	v6     []Outcome
	defers []func()
}

func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step1() {
	__ractx.v1 = make(chan struct{})
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step2() {
	__ractx.v3 = make([]string, 0, 2)
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step3() {
	__ractx.v4, __ractx.v5 = context.WithTimeout(context.Background(), 2*time.Second)
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step4() {
	__ractx.v6 = New(Limits{MaxParallel: 2}).Run(__ractx.v4, []Task{{ID: "slow", Run: func(context.Context) (any, error) {
		select {
		case <-__ractx.v1:
		case <-__ractx.v4.Done():
			return nil, __ractx.v4.Err()
		}
		__ractx.v2.Lock()
		__ractx.v3 = append(__ractx.v3, "slow")
		__ractx.v2.Unlock()
		return "slow-value", nil
	}}, {ID: "fast", Run: func(context.Context) (any, error) {
		__ractx.v2.Lock()
		__ractx.v3 = append(__ractx.v3, "fast")
		__ractx.v2.Unlock()
		close(__ractx.v1)
		return "fast-value", nil
	}}})
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Cond6() bool {
	return __ractx.v6[0].Err != nil || __ractx.v6[1].Err != nil
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step8() {
	__ractx.v0.Fatalf("independent tasks failed: %v / %v", __ractx.v6[0].Err, __ractx.v6[1].Err)
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Then7() {
	__ractx._rab2d4e883Step8()
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883If5() {
	if __ractx._rab2d4e883Cond6() {
		__ractx._rab2d4e883Then7()
	}
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Cond10() bool {
	return _raAny(func() bool {
		return len(__ractx.v3) != 2
	}, func() bool {
		return __ractx.v3[0] != "fast"
	}, func() bool {
		return __ractx.v3[1] != "slow"
	})
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step12() {
	__ractx.v0.Fatalf("completion order = %v, want [fast slow]", __ractx.v3)
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Then11() {
	__ractx._rab2d4e883Step12()
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883If9() {
	if __ractx._rab2d4e883Cond10() {
		__ractx._rab2d4e883Then11()
	}
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Cond14() bool {
	return __ractx.v6[0].Index != 0 || __ractx.v6[0].Value != "slow-value"
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step16() {
	__ractx.v0.Fatalf("outcome 0 = %+v, want slow-value at index 0", __ractx.v6[0])
}
