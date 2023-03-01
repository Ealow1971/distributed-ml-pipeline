package worker

import (
	"context"
	"sync"
)

type WorkerPool struct {
	numWorkers int
	tasks      chan func()
	wg         sync.WaitGroup
}

func NewWorkerPool(numWorkers int) *WorkerPool {
	return &WorkerPool{
		numWorkers: numWorkers,
		tasks:      make(chan func()),
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.numWorkers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case task, ok := <-p.tasks:
					if !ok { return }
					task()
				case <-ctx.Done():
					return
				}
			}
		}()
	}
}
