package workerpool

import (
	"fmt"
	"log"
	"sync"
	"time"

	"CentralizedLoggingSystem/config"
	"CentralizedLoggingSystem/enricher"
	"CentralizedLoggingSystem/forwarder"
	"CentralizedLoggingSystem/models"
	"CentralizedLoggingSystem/parser"
	"CentralizedLoggingSystem/worker"
)

// Pool manages a collection of workers that share a single input channel
type Pool struct {
	workers        []*worker.Worker
	sharedChannel  chan *models.RawLog
	batchForwarder *forwarder.BatchForwarder
	mutex          sync.RWMutex
	configuration  *config.Config
	submitTimeout  time.Duration
}

// NewPool creates a new worker pool with the specified configuration
func NewPool(configuration *config.Config) (*Pool, error) {
	if configuration.WorkerCount <= 0 {
		return nil, fmt.Errorf("worker count must be greater than 0")
	}

	// Create the shared channel with configurable buffer size
	sharedChannel := make(chan *models.RawLog, configuration.ChannelBufferSize)

	// Create shared components
	jsonLogParser := parser.NewJSONLogParser()
	blacklistEnricher := enricher.NewBlacklistEnricher(configuration)
	httpForwarder := forwarder.NewHTTPForwarder(configuration.CentralLoggingURL, configuration.ForwardTimeout)

	// Create batch forwarder with timeout-based flushing
	// Convert milliseconds to seconds for the flush timeout
	flushTimeoutSeconds := configuration.BatchFlushTimeoutMs / 1000
	if flushTimeoutSeconds <= 0 {
		flushTimeoutSeconds = 1 // Minimum 1 second
	}
	batchForwarder := forwarder.NewBatchForwarder(
		httpForwarder,
		configuration.BatchSize,
		flushTimeoutSeconds,
		configuration.ChannelBufferSize,
	)

	workerPool := &Pool{
		workers:        make([]*worker.Worker, configuration.WorkerCount),
		sharedChannel:  sharedChannel,
		batchForwarder: batchForwarder,
		configuration:  configuration,
		submitTimeout:  time.Duration(configuration.SubmitTimeoutMs) * time.Millisecond,
	}

	// Create workers - all workers share the same channel and batch forwarder
	for workerIndex := 0; workerIndex < configuration.WorkerCount; workerIndex++ {
		workerPool.workers[workerIndex] = worker.NewWorker(
			workerIndex,
			sharedChannel,
			jsonLogParser,
			blacklistEnricher,
			batchForwarder,
		)
	}

	return workerPool, nil
}

// Start starts all workers in the pool and the batch forwarder
func (workerPool *Pool) Start() {
	log.Printf("Starting worker pool with %d workers sharing a channel of size %d",
		len(workerPool.workers), workerPool.configuration.ChannelBufferSize)
	log.Printf("Batch forwarder: batch_size=%d, flush_timeout=%dms",
		workerPool.configuration.BatchSize, workerPool.configuration.BatchFlushTimeoutMs)

	// Start the batch forwarder first
	workerPool.batchForwarder.Start()

	// Start all workers
	for _, logWorker := range workerPool.workers {
		logWorker.Start()
	}
}

// Submit sends a raw log to the shared channel with a configurable timeout
// Returns true if submitted successfully, false if timeout expired (log dropped)
func (workerPool *Pool) Submit(rawLogMessage *models.RawLog) bool {
	select {
	case workerPool.sharedChannel <- rawLogMessage:
		return true
	case <-time.After(workerPool.submitTimeout):
		// Timeout expired, log will be dropped
		return false
	}
}

// Stop gracefully stops all workers, the batch forwarder, and closes the shared channel
func (workerPool *Pool) Stop() {
	log.Println("Stopping worker pool")
	workerPool.mutex.Lock()
	defer workerPool.mutex.Unlock()

	// Close the shared channel first to signal workers to stop
	close(workerPool.sharedChannel)

	// Stop all workers
	for _, logWorker := range workerPool.workers {
		logWorker.Stop()
	}

	// Stop the batch forwarder (this will flush any remaining logs)
	workerPool.batchForwarder.Stop()
}

// Stats returns statistics for all workers
func (workerPool *Pool) Stats() []worker.WorkerStats {
	workerPool.mutex.RLock()
	defer workerPool.mutex.RUnlock()

	workerStatistics := make([]worker.WorkerStats, len(workerPool.workers))
	for workerIndex, logWorker := range workerPool.workers {
		workerStatistics[workerIndex] = logWorker.Stats()
	}
	return workerStatistics
}

// WorkerCount returns the number of workers in the pool
func (workerPool *Pool) WorkerCount() int {
	return len(workerPool.workers)
}

// ChannelLength returns the current number of items in the shared channel
func (workerPool *Pool) ChannelLength() int {
	return len(workerPool.sharedChannel)
}
