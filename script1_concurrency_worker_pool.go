// i don't now this shit

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID  int
	Output string
	Err    error
}

type WorkerPool struct {
	numWorkers  int
	jobQueue    chan Job
	resultQueue chan Result
	wg          sync.WaitGroup
	stopOnce    sync.Once
	stopChan    chan struct{}
	activeJobs  atomic.Int64
}

func NewWorkerPool(numWorkers int, queueSize int) *WorkerPool {
	if numWorkers <= 0 {
		numWorkers = 1
	}

	if queueSize <= 0 {
		queueSize = 100
	}

	return &WorkerPool{
		numWorkers:  numWorkers,
		jobQueue:    make(chan Job, queueSize),
		resultQueue: make(chan Result, queueSize),
		stopChan:    make(chan struct{}),
	}
}

func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.numWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}
}

func (wp *WorkerPool) worker(ctx context.Context, id int) {
	defer wp.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case <-wp.stopChan:
			return
		case job, ok := <-wp.jobQueue:
			if !ok {
				return
			}
			wp.activeJobs.Add(1)
			result := wp.processJob(job)
			wp.activeJobs.Add(-1)

			select {
			case wp.resultQueue <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (wp *WorkerPool) processJob(job Job) Result {
	if job.Payload == "fail" {
		return Result{
			JobID:  job.ID,
			Output: "",
			Err:    fmt.Errorf("processing failed for job %d", job.ID),
		}
	}

	time.Sleep(50 * time.Millisecond)
	return Result{
		JobID:  job.ID,
		Output: fmt.Sprintf("Processed: %s", job.Payload),
		Err:    nil,
	}
}

func (wp *WorkerPool) AddJob(job Job) bool {
	select {
	case <-wp.stopChan:
		return false
	default:
		select {
		case wp.jobQueue <- job:
			return true
		default:
			return false
		}

	}
}

func (wp *WorkerPool) Stop() {
	wp.stopOnce.Do(func() {
		close(wp.stopChan)
		close(wp.jobQueue)
		wp.wg.Wait()
		close(wp.resultQueue)
	})
}

func (wp *WorkerPool) Results() <-chan Result {
	return wp.resultQueue
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	pool := NewWorkerPool(3, 10)
	pool.Start(ctx)

	go func() {
		for i := 1; i <= 20; i++ {
			payload := fmt.Sprintf("job-%d", i)
			if i%7 == 0 {
				payload = "fail"
			}
			if !pool.AddJob(Job{ID: i, Payload: payload}) {
				fmt.Printf("Failed to add job %d (pool stopped or queue full)\n", i)
			}
			time.Sleep(10 * time.Millisecond)
		}
		pool.Stop()
	}()

	go func() {
		for result := range pool.Results() {
			if result.Err != nil {
				fmt.Printf("Error: %v\n", result.Err)
			} else {
				fmt.Printf("Result [%d]: %s\n", result.JobID, result.Output)
			}
		}
	}()

	select {
	case <-sigChan:
		fmt.Println("\nShutdown signal received, cancelling context...")
		cancel()
		pool.Stop()
	case <-ctx.Done():

	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Worker pool finished")
}
