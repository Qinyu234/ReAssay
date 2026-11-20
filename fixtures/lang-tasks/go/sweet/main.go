// 订单查询网关：中间件链 + 令牌桶限流 + singleflight 合并 + 有界扇出 + 截止时间。
// Go 的主场：在一台机器上把并发与超时管住，build 出的单二进制丢到远端就跑。
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

type call struct {
	wg    sync.WaitGroup
	value string
	found bool
}

// group 是 singleflight：同一 key 的在途请求只打一次上游。
type group struct {
	mu      sync.Mutex
	pending map[string]*call
	calls   int
}

func (g *group) do(key string, fn func() (string, bool)) (string, bool) {
	g.mu.Lock()
	if g.pending == nil {
		g.pending = make(map[string]*call)
	}
	if seen, ok := g.pending[key]; ok {
		g.mu.Unlock()
		seen.wg.Wait()
		return seen.value, seen.found
	}
	flight := &call{}
	flight.wg.Add(1)
	g.pending[key] = flight
	g.calls++
	g.mu.Unlock()

	flight.value, flight.found = fn()
	flight.wg.Done()

	g.mu.Lock()
	delete(g.pending, key)
	g.mu.Unlock()
	return flight.value, flight.found
}

type bucket struct {
	mu     sync.Mutex
	tokens int
}

func (b *bucket) take() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens == 0 {
		return false
	}
	b.tokens--
	return true
}

type gateway struct {
	orders map[string]string
	fetch  func(string) (string, bool)
	group  *group
}

func (g *gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/orders/")
	body, found := g.group.do(id, func() (string, bool) { return g.fetch(id) })
	if !found {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	fmt.Fprint(w, body)
}

func limited(next http.Handler, b *bucket) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !b.take() {
			http.Error(w, "slow down", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newGateway() *gateway {
	g := &gateway{
		orders: map[string]string{"o1001": "o1001:120000", "o1003": "o1003:80000"},
		group:  &group{},
	}
	g.fetch = func(id string) (string, bool) {
		value, ok := g.orders[id]
		return value, ok
	}
	return g
}

func get(handler http.Handler, path string) (int, string) {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder.Code, strings.TrimSpace(recorder.Body.String())
}

func main() {
	// 1. 路由 + 404
	gw := newGateway()
	code, body := get(gw, "/orders/o1001")
	fmt.Printf("get /orders/o1001 %d %s\n", code, body)
	code, body = get(gw, "/orders/o9999")
	fmt.Printf("get /orders/o9999 %d %s\n", code, body)

	// 2. 限流：3 个令牌，连打 6 次
	burst := newGateway()
	handler := limited(burst, &bucket{tokens: 3})
	allowed, dropped := 0, 0
	for i := 0; i < 6; i++ {
		code, _ := get(handler, "/orders/o1001")
		if code == http.StatusOK {
			allowed++
		} else {
			dropped++
		}
	}
	fmt.Printf("burst=6 allowed=%d limited=%d\n", allowed, dropped)

	// 3. singleflight：3 个并发同一 key，只打一次上游
	flight := newGateway()
	flight.fetch = func(id string) (string, bool) {
		time.Sleep(10 * time.Millisecond)
		return flight.orders[id], true
	}
	var wait sync.WaitGroup
	for i := 0; i < 3; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			get(flight, "/orders/o1003")
		}()
	}
	wait.Wait()
	fmt.Printf("singleflight upstream=%d clients=3\n", flight.group.calls)

	// 4. 有界扇出：6 个源、最多 2 个在途
	var mu sync.Mutex
	inFlight, peak := 0, 0
	slots := make(chan struct{}, 2)
	var fan sync.WaitGroup
	for i := 0; i < 6; i++ {
		fan.Add(1)
		go func() {
			defer fan.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			mu.Lock()
			inFlight++
			if inFlight > peak {
				peak = inFlight
			}
			mu.Unlock()
			time.Sleep(10 * time.Millisecond)
			mu.Lock()
			inFlight--
			mu.Unlock()
		}()
	}
	fan.Wait()
	fmt.Printf("fanout sources=6 max=%d\n", peak)

	// 5. 截止时间：上游 30ms，网关只给 5ms
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	done := make(chan struct{})
	go func() {
		time.Sleep(30 * time.Millisecond)
		close(done)
	}()
	select {
	case <-done:
		fmt.Println("deadline=200")
	case <-ctx.Done():
		fmt.Println("deadline=504")
	}
}
