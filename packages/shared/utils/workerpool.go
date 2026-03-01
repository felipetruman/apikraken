package utils

import (
	"context"
	"sync"

	log "github.com/sirupsen/logrus"
)

// Job represents a unit of work for the pool.
type Job func() error

// WorkerPool manages a pool of goroutines to process jobs concurrently.
type WorkerPool struct {
	workers   int
	jobs      chan Job
	wg        sync.WaitGroup
	closeOnce sync.Once
}

// NewWorkerPool creates a worker pool with the given concurrency.
func NewWorkerPool(workers int) *WorkerPool {
	if workers <= 0 {
		workers = 10
	}
	return &WorkerPool{
		workers: workers,
		jobs:    make(chan Job, workers*2),
	}
}

// Start launches the worker goroutines.
func (p *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		go func(id int) {
			for {
				select {
				case job, ok := <-p.jobs:
					if !ok {
						return
					}
					if err := job(); err != nil {
						log.WithFields(log.Fields{"worker": id}).Warnf("job error: %v", err)
					}
					p.wg.Done()
				case <-ctx.Done():
					log.WithFields(log.Fields{"worker": id}).Debug("context cancelled, worker stopping")
					// Drain the jobs channel to prevent deadlocks on Submit
					for range p.jobs {
						p.wg.Done()
					}
					return
				}
			}
		}(i)
	}
}

// Submit adds a job to the pool.
func (p *WorkerPool) Submit(job Job) {
	p.wg.Add(1)
	p.jobs <- job
}

// Wait blocks until all submitted jobs complete, then closes the channel.
func (p *WorkerPool) Wait() {
	p.wg.Wait()
	p.closeOnce.Do(func() {
		close(p.jobs)
	})
}
