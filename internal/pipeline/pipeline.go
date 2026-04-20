package pipeline

import (
	"context"
	"github.com/parinyadagon/resize-image/internal/job"
	"github.com/parinyadagon/resize-image/internal/resizer"
	"sync"
)

func Process(ctx context.Context, jobs <-chan job.Job, numWorkers int) <-chan job.Result {

	results := make(chan job.Result)
	var wg sync.WaitGroup

	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					select {
					case results <- job.Result{Job: j, Err: resizer.Resize(j)}:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
