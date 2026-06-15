package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
)

// ========== 1. Generic Worker Pool dengan Error Aggregation ==========
type Result[T any] struct {
	Value T
	Err   error
}

func ParallelProcess[T any, R any](
	ctx context.Context,
	items []T,
	workerCount int,
	processor func(context.Context, T) (R, error),
) <-chan Result[R] {
	out := make(chan Result[R])
	if workerCount <= 0 {
		workerCount = runtime.NumCPU()
	}

	go func() {
		defer close(out)
		type task struct {
			idx  int
			item T
		}
		tasks := make(chan task, len(items))
		for i, item := range items {
			tasks <- task{i, item}
		}
		close(tasks)

		var wg sync.WaitGroup
		for i := 0; i < workerCount; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for t := range tasks {
					select {
					case <-ctx.Done():
						out <- Result[R]{Err: ctx.Err()}
						return
					default:
						val, err := processor(ctx, t.item)
						out <- Result[R]{Value: val, Err: err}
					}
				}
			}()
		}
		wg.Wait()
	}()
	return out
}

func main() {
	fmt.Println("=== level 20: Advanced Go Patterns === ")

	// 1. Generic Worker Pool
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	ctx := context.Background()
	results := ParallelProcess(ctx, items, 4, func(ctx context.Context, n int) (int, error) {
		if n == 5 {
			return 0, errors.New("item 5 error")
		}
		return n * n, nil
	})
	for res := range results {
		if res.Err != nil {
			fmt.Printf("Error: %v\n", res.Err)
		} else {
			fmt.Printf("Error: %v\n", res.Value)
		}
	}

	// i still don't know how this works
}
