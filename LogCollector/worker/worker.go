package worker

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"

	"CentralizedLoggingSystem/enricher"
	"CentralizedLoggingSystem/forwarder"
	"CentralizedLoggingSystem/models"
	"CentralizedLoggingSystem/parser"
)

// Worker represents a log processing worker that reads from a shared channel
type Worker struct {
	workerID       int
	sharedChannel  <-chan *models.RawLog
	logParser      parser.Parser
	logEnricher    enricher.Enricher
	logForwarder   forwarder.Forwarder
	workerContext  context.Context
	cancelFunction context.CancelFunc
	processedCount atomic.Uint64
	errorCount     atomic.Uint64
}

// NewWorker creates a new Worker that listens on the provided shared channel
func NewWorker(
	workerID int,
	sharedChannel <-chan *models.RawLog,
	logParser parser.Parser,
	logEnricher enricher.Enricher,
	logForwarder forwarder.Forwarder,
) *Worker {
	workerContext, cancelFunction := context.WithCancel(context.Background())

	return &Worker{
		workerID:       workerID,
		sharedChannel:  sharedChannel,
		logParser:      logParser,
		logEnricher:    logEnricher,
		logForwarder:   logForwarder,
		workerContext:  workerContext,
		cancelFunction: cancelFunction,
	}
}

// Start begins the worker's processing loop in a goroutine
func (worker *Worker) Start() {
	go worker.run()
}

// run is the main processing loop
func (worker *Worker) run() {
	log.Printf("Worker %d started", worker.workerID)

	for {
		select {
		case <-worker.workerContext.Done():
			log.Printf("Worker %d shutting down", worker.workerID)
			return

		case rawLogMessage, channelOpen := <-worker.sharedChannel:
			if !channelOpen {
				log.Printf("Worker %d channel closed", worker.workerID)
				return
			}

			// Process the log
			worker.processLog(rawLogMessage)
		}
	}
}

// processLog handles the parse -> enrich -> forward pipeline
func (worker *Worker) processLog(rawLogMessage *models.RawLog) {
	// Parse
	logEntry, parseError := worker.logParser.Parse(rawLogMessage)
	if parseError != nil {
		log.Printf("Worker %d: parse error: %v", worker.workerID, parseError)
		worker.errorCount.Add(1)
		return
	}

	// Enrich
	logEntry = worker.logEnricher.Enrich(logEntry)

	fmt.Println("test" + logEntry.Message)

	// Forward
	if forwardError := worker.logForwarder.Forward(worker.workerContext, logEntry); forwardError != nil {
		log.Printf("Worker %d: forward error: %v", worker.workerID, forwardError)
		worker.errorCount.Add(1)
		return
	}

	worker.processedCount.Add(1)
}

// Stop gracefully stops the worker
func (worker *Worker) Stop() {
	worker.cancelFunction()
}

// ID returns the worker's ID
func (worker *Worker) ID() int {
	return worker.workerID
}

// Stats returns worker statistics
func (worker *Worker) Stats() WorkerStats {
	return WorkerStats{
		WorkerID:       worker.workerID,
		ProcessedCount: worker.processedCount.Load(),
		ErrorCount:     worker.errorCount.Load(),
	}
}

// WorkerStats holds statistics for a worker
type WorkerStats struct {
	WorkerID       int
	ProcessedCount uint64
	ErrorCount     uint64
}
