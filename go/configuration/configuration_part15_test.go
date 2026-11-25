package configuration_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"reassay/configuration"
	"sync"
	"testing"
)

func TestConcurrentPublishSingleWinner(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "configurations.json"))
	created, _, err := store.Create("Race", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	const count = 32
	type result struct {
		provider string
		revision configuration.Revision
		config   configuration.Configuration
		err      error
	}
	results := make(chan result, count)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			content := fullRevision()
			content.Provider = fmt.Sprintf("provider-%02d", i)
			name := fmt.Sprintf("Race %02d", i)
			<-start
			config, revision, err := store.Publish(created.ID, 1, name, content)
			results <- result{provider: content.Provider, revision: revision, config: config, err: err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	conflicts := 0
	var winner result
	for got := range results {
		switch {
		case got.err == nil:
			winners++
			winner = got
		case errors.Is(got.err, configuration.ErrConflict):
			conflicts++
		default:
			t.Fatalf("concurrent Publish: %v", got.err)
		}
	}
	if winners != 1 || conflicts != count-1 {
		t.Fatalf("winners = %d conflicts = %d, want 1/%d", winners, conflicts, count-1)
	}
	if winner.revision.Revision != 2 || winner.config.LatestRevision != 2 {
		t.Fatalf("winner revision = %+v config = %+v", winner.revision, winner.config)
	}
	current, currentRevision, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if current.LatestRevision != 2 || currentRevision.Provider != winner.provider {
		t.Fatalf("state after race = %+v / %+v", current, currentRevision)
	}
	metas, err := store.Revisions(created.ID)
	if err != nil {
		t.Fatalf("Revisions: %v", err)
	}
	if len(metas) != 2 {
		t.Fatalf("revision count = %d, want 2", len(metas))
	}
}
func TestValidation(t *testing.T) {
	__ractx := &_ra348818c8Ctx{v0: t}
	defer func() {
		value := recover()
		_ra348818c8RecoverReturn(value)
	}()
	defer func() {
		_ra348818c8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
