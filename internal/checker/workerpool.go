package checker

import (
	"context"
	"sync"
)

type workerPool struct {
	qtWorkers int
	jobs      <-chan *monitorTask
	results   chan<- *monitorResponse
	probe     probeFunc
	wg        sync.WaitGroup
}

type probeFunc func(*monitorTask) *monitorResponse

func newWorkerPool(qtWorkers int, jobs <-chan *monitorTask, results chan<- *monitorResponse, probe probeFunc) *workerPool {
	wp := workerPool{
		qtWorkers: qtWorkers,
		jobs:      jobs,
		results:   results,
		probe:     probe,
	}
	return &wp
}

func (wp *workerPool) start(ctx context.Context) {
	for range wp.qtWorkers {
		wp.wg.Go(func() {
			wp.worker(ctx)
		})
	}
}

func (wp *workerPool) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-wp.jobs:
			if !ok {
				return
			}
			wp.results <- wp.probe(j)
		}
	}
}

func (wp *workerPool) wait() {
	wp.wg.Wait()
}
