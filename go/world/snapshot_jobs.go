package world

import (
	"context"
	"runtime"
)

func captureWorkers(total int) int {
	workers := runtime.GOMAXPROCS(0)
	if workers > maxCaptureWorkers {
		workers = maxCaptureWorkers
	}
	if workers > total {
		workers = total
	}
	return workers
}

func feedCaptureJobs(ctx context.Context, paths []string, jobs chan<- string) {
	defer close(jobs)
	for _, path := range paths {
		select {
		case jobs <- path:
		case <-ctx.Done():
			return
		}
	}
}
