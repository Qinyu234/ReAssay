package world

import (
	"context"
	"fmt"
	"sync"
)

type captureResult struct {
	path   string
	digest string
	err    error
}

func captureWorker(ctx context.Context, w *World, jobs <-chan string,
	results chan<- captureResult, group *sync.WaitGroup) {
	defer group.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case path, ok := <-jobs:
			if !ok {
				return
			}
			content, err := w.ReadBytes(path)
			if err != nil {
				select {
				case results <- captureResult{err: fmt.Errorf("cannot snapshot %s; refusing to record: %w", path, err)}:
				case <-ctx.Done():
				}
				return
			}
			digest, err := w.objects.put(content)
			if err != nil {
				select {
				case results <- captureResult{err: err}:
				case <-ctx.Done():
				}
				return
			}
			select {
			case results <- captureResult{path: path, digest: digest}:
			case <-ctx.Done():
				return
			}
		}
	}
}
