package downloader

import (
	"context"
	"sync"

	"github.com/yuzzothecreator/zutu-engine/core/media"
)

// WorkerPool downloads multiple media items concurrently via the Queue.
type WorkerPool struct {
	dl    Downloader
	queue *Queue
}

// NewWorkerPool wraps a Downloader with a concurrent job queue.
func NewWorkerPool(dl Downloader, workers int) *WorkerPool {
	return &WorkerPool{
		dl:    dl,
		queue: NewQueue(workers),
	}
}

// DownloadAll downloads all infos concurrently and returns results in order.
func (p *WorkerPool) DownloadAll(ctx context.Context, infos []media.Info, opts Options) ([]*Result, []error) {
	p.queue.Start(ctx)

	results := make([]*Result, len(infos))
	errs := make([]error, len(infos))
	var wg sync.WaitGroup

	for i := range infos {
		i := i
		info := infos[i]
		wg.Add(1)
		_ = p.queue.Submit(ctx, func(jobCtx context.Context) error {
			defer wg.Done()
			res, err := p.dl.Download(jobCtx, info, opts)
			results[i] = res
			errs[i] = err
			return err
		})
	}

	wg.Wait()
	return results, errs
}

// Close shuts down the worker pool.
func (p *WorkerPool) Close() {
	p.queue.Close()
}
