package store

import (
	"os"
	"sync"
	"testing"
)

func TestPostgresConcurrentAppendOnSameSession(t *testing.T) {
	base := os.Getenv("REASSAY_TEST_PG")
	if base == "" {
		t.Skip("没设 REASSAY_TEST_PG")
	}
	url := postgresTestURL(t, base)

	const writers = 8
	const rounds = 5

	stores := make([]*Store, writers)
	for i := range stores {
		st, err := Open(url)
		if err != nil {
			t.Fatal(err)
		}
		stores[i] = st
		defer st.Close()
	}

	first, err := stores[0].Resume("/w", "deepseek", "race")
	if err != nil {
		t.Fatal(err)
	}
	sessionID := first.ID()

	var wg sync.WaitGroup
	errs := make(chan error, writers*rounds)
	start := make(chan struct{})
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(st *Store, n int) {
			defer wg.Done()
			session, err := st.Load(sessionID)
			if err != nil {
				errs <- err
				return
			}
			<-start
			for round := 0; round < rounds; round++ {
				if err := session.Append(Event{Role: "user", Content: "并发"}); err != nil {
					errs <- err
					return
				}
			}
		}(stores[i], i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("并发追加失败：%v", err)
	}

	again, err := stores[0].Load(sessionID)
	if err != nil {
		t.Fatal(err)
	}
	want := writers * rounds
	if got := len(again.Events); got != want {
		t.Fatalf("写进 %d 条，读到 %d 条", want, got)
	}
	for index, ev := range again.Events {
		if ev.Seq != int64(index) {
			t.Fatalf("第 %d 条的 seq 是 %d：seq 有空洞或重复", index, ev.Seq)
		}
	}
}
