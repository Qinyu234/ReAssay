package world

import (
	"context"
	"sync"
)

type Snapshot struct {
	Files map[string]string `json:"files"`
}

const maxCaptureWorkers = 16

func (w *World) Capture() (*Snapshot, error) {
	paths, err := w.List()
	if err != nil {
		return nil, err
	}
	snapshot := &Snapshot{Files: make(map[string]string, len(paths))}
	if len(paths) == 0 {
		return snapshot, nil
	}
	workers := captureWorkers(len(paths))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	jobs := make(chan string)
	results := make(chan captureResult, workers)

	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go captureWorker(ctx, w, jobs, results, &group)
	}
	go feedCaptureJobs(ctx, paths, jobs)
	go func() {
		group.Wait()
		close(results)
	}()

	var firstErr error
	for item := range results {
		if item.err != nil {
			if firstErr == nil {
				firstErr = item.err
				cancel()
			}
			continue
		}
		snapshot.Files[item.path] = item.digest
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return snapshot, nil
}
