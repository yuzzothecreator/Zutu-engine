package downloader

import (
	"context"
	"sync"
)

// Job is a unit of work executed by the worker pool.
type Job func(ctx context.Context) error

// Queue is a bounded worker pool for concurrent downloads.
type Queue struct {
	workers int
	jobs    chan Job
	wg      sync.WaitGroup
	once    sync.Once
	mu      sync.Mutex
	started bool
	closed  bool
}

// NewQueue creates a queue with the given concurrency.
func NewQueue(workers int) *Queue {
	if workers < 1 {
		workers = 1
	}
	return &Queue{
		workers: workers,
		jobs:    make(chan Job, workers*2),
	}
}

// Start launches worker goroutines. Safe to call once.
func (q *Queue) Start(ctx context.Context) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.started || q.closed {
		return
	}
	q.started = true
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker(ctx, i)
	}
}

func (q *Queue) worker(ctx context.Context, id int) {
	defer q.wg.Done()
	_ = id
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-q.jobs:
			if !ok {
				return
			}
			_ = job(ctx)
		}
	}
}

// Submit enqueues a job. Starts the pool lazily if needed.
func (q *Queue) Submit(ctx context.Context, job Job) error {
	q.Start(ctx)
	q.mu.Lock()
	closed := q.closed
	q.mu.Unlock()
	if closed {
		return context.Canceled
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q.jobs <- job:
		return nil
	}
}

// Close stops accepting jobs and waits for workers to finish.
func (q *Queue) Close() {
	q.once.Do(func() {
		q.mu.Lock()
		q.closed = true
		close(q.jobs)
		q.mu.Unlock()
		q.wg.Wait()
	})
}

// Workers returns the configured concurrency.
func (q *Queue) Workers() int {
	return q.workers
}
