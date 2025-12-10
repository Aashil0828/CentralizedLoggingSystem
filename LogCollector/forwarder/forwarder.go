package forwarder

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"CentralizedLoggingSystem/models"
)

// Forwarder defines the interface for forwarding logs
type Forwarder interface {
	Forward(requestContext context.Context, logEntry *models.LogEntry) error
}

// HTTPForwarder forwards logs to a central logging service via HTTP POST
type HTTPForwarder struct {
	httpClient *http.Client
	baseURL    string
}

// NewHTTPForwarder creates a new HTTPForwarder instance
func NewHTTPForwarder(baseURL string, timeoutMilliseconds int) *HTTPForwarder {
	return &HTTPForwarder{
		httpClient: &http.Client{
			Timeout: time.Duration(timeoutMilliseconds) * time.Millisecond,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		baseURL: baseURL,
	}
}

// Forward sends a log entry to the central logging service
func (httpForwarder *HTTPForwarder) Forward(requestContext context.Context, logEntry *models.LogEntry) error {
	if logEntry == nil {
		return fmt.Errorf("cannot forward nil entry")
	}

	jsonData, serializationError := logEntry.ToJSON()
	if serializationError != nil {
		return fmt.Errorf("failed to serialize log entry: %w", serializationError)
	}

	requestURL := httpForwarder.baseURL + "/api/v1/ingest"
	httpRequest, requestCreationError := http.NewRequestWithContext(requestContext, http.MethodPost, requestURL, bytes.NewReader(jsonData))
	if requestCreationError != nil {
		return fmt.Errorf("failed to create request: %w", requestCreationError)
	}

	httpRequest.Header.Set("Content-Type", "application/json")

	httpResponse, requestError := httpForwarder.httpClient.Do(httpRequest)
	if requestError != nil {
		return fmt.Errorf("failed to forward log: %w", requestError)
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode < 200 || httpResponse.StatusCode >= 300 {
		return fmt.Errorf("central logging returned status %d", httpResponse.StatusCode)
	}

	return nil
}

// BatchForwarder forwards logs in batches for improved performance
// It flushes when batch is full OR when flush timeout expires
type BatchForwarder struct {
	httpForwarder       *HTTPForwarder
	maximumBatchSize    int
	flushTimeoutSeconds int
	logEntryChannel     chan *models.LogEntry
	stopChannel         chan struct{}
	doneChannel         chan struct{}
	forwarderContext    context.Context
	cancelFunction      context.CancelFunc
}

// NewBatchForwarder creates a new BatchForwarder with timeout-based flushing
func NewBatchForwarder(
	httpForwarder *HTTPForwarder,
	maximumBatchSize int,
	flushTimeoutSeconds int,
	channelBufferSize int,
) *BatchForwarder {
	forwarderContext, cancelFunction := context.WithCancel(context.Background())

	return &BatchForwarder{
		httpForwarder:       httpForwarder,
		maximumBatchSize:    maximumBatchSize,
		flushTimeoutSeconds: flushTimeoutSeconds,
		logEntryChannel:     make(chan *models.LogEntry, channelBufferSize),
		stopChannel:         make(chan struct{}),
		doneChannel:         make(chan struct{}),
		forwarderContext:    forwarderContext,
		cancelFunction:      cancelFunction,
	}
}

// Start begins the batch forwarder's processing loop
func (batchForwarder *BatchForwarder) Start() {
	go batchForwarder.run()
}

// run is the main processing loop that handles batching and timeout-based flushing
func (batchForwarder *BatchForwarder) run() {
	defer close(batchForwarder.doneChannel)

	logEntryBatch := make([]*models.LogEntry, 0, batchForwarder.maximumBatchSize)
	flushTimer := time.NewTimer(time.Duration(batchForwarder.flushTimeoutSeconds) * time.Second)
	defer flushTimer.Stop()

	for {
		select {
		case <-batchForwarder.stopChannel:
			// Flush remaining entries before stopping
			if len(logEntryBatch) > 0 {
				batchForwarder.flushBatch(logEntryBatch)
			}
			return

		case logEntry := <-batchForwarder.logEntryChannel:
			logEntryBatch = append(logEntryBatch, logEntry)

			// Flush if batch is full
			if len(logEntryBatch) >= batchForwarder.maximumBatchSize {
				batchForwarder.flushBatch(logEntryBatch)
				logEntryBatch = logEntryBatch[:0]
				// Reset the timer after flush
				if !flushTimer.Stop() {
					select {
					case <-flushTimer.C:
					default:
					}
				}
				flushTimer.Reset(time.Duration(batchForwarder.flushTimeoutSeconds) * time.Second)
			}

		case <-flushTimer.C:
			// Timeout expired, flush whatever we have
			if len(logEntryBatch) > 0 {
				batchForwarder.flushBatch(logEntryBatch)
				logEntryBatch = logEntryBatch[:0]
			}
			flushTimer.Reset(time.Duration(batchForwarder.flushTimeoutSeconds) * time.Second)
		}
	}
}

// flushBatch sends all entries in the batch to the central logging service
func (batchForwarder *BatchForwarder) flushBatch(logEntryBatch []*models.LogEntry) {
	for _, logEntry := range logEntryBatch {
		if forwardError := batchForwarder.httpForwarder.Forward(batchForwarder.forwarderContext, logEntry); forwardError != nil {
			// Log error but continue with other entries
			fmt.Printf("BatchForwarder: forward error: %v\n", forwardError)
		}
	}
}

// Forward implements the Forwarder interface by adding to the batch channel
func (batchForwarder *BatchForwarder) Forward(requestContext context.Context, logEntry *models.LogEntry) error {
	select {
	case batchForwarder.logEntryChannel <- logEntry:
		return nil
	case <-requestContext.Done():
		return requestContext.Err()
	}
}

// Stop gracefully stops the batch forwarder
func (batchForwarder *BatchForwarder) Stop() {
	close(batchForwarder.stopChannel)
	<-batchForwarder.doneChannel
	batchForwarder.cancelFunction()
}
