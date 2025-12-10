package worker

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"CentralizedLoggingSystem/models"
)

type mockParser struct {
	parseFunc func(rawLog *models.RawLog) (*models.LogEntry, error)
}

func (m *mockParser) Parse(rawLog *models.RawLog) (*models.LogEntry, error) {
	if m.parseFunc != nil {
		return m.parseFunc(rawLog)
	}
	return &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}, nil
}

type mockEnricher struct {
	enrichFunc func(logEntry *models.LogEntry) *models.LogEntry
}

func (m *mockEnricher) Enrich(logEntry *models.LogEntry) *models.LogEntry {
	if m.enrichFunc != nil {
		return m.enrichFunc(logEntry)
	}
	return logEntry
}

type mockForwarder struct {
	forwardFunc  func(ctx context.Context, logEntry *models.LogEntry) error
	forwardCount int
	mutex        sync.Mutex
}

func (m *mockForwarder) Forward(ctx context.Context, logEntry *models.LogEntry) error {
	m.mutex.Lock()
	m.forwardCount++
	m.mutex.Unlock()

	if m.forwardFunc != nil {
		return m.forwardFunc(ctx, logEntry)
	}
	return nil
}

func (m *mockForwarder) getForwardCount() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.forwardCount
}

func TestNewWorker(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)

	if worker == nil {
		t.Fatal("NewWorker returned nil")
	}

	if worker.workerID != 1 {
		t.Errorf("Expected workerID 1, got %d", worker.workerID)
	}
}

func TestWorkerID(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(42, sharedChannel, parser, enricher, forwarder)

	if worker.ID() != 42 {
		t.Errorf("Expected ID 42, got %d", worker.ID())
	}
}

func TestWorkerStartAndStop(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)

	worker.Start()
	time.Sleep(50 * time.Millisecond)
	worker.Stop()
}

func TestWorkerProcessesLog(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	rawLog := &models.RawLog{
		JSONData: []byte(`{"username": "testuser"}`),
	}
	sharedChannel <- rawLog

	time.Sleep(100 * time.Millisecond)

	worker.Stop()

	if forwarder.getForwardCount() != 1 {
		t.Errorf("Expected 1 forward, got %d", forwarder.getForwardCount())
	}
}

func TestWorkerProcessesMultipleLogs(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	for i := 0; i < 5; i++ {
		rawLog := &models.RawLog{
			JSONData: []byte(`{"username": "testuser"}`),
		}
		sharedChannel <- rawLog
	}

	time.Sleep(200 * time.Millisecond)

	worker.Stop()

	if forwarder.getForwardCount() != 5 {
		t.Errorf("Expected 5 forwards, got %d", forwarder.getForwardCount())
	}
}

func TestWorkerStatsInitialValues(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)

	stats := worker.Stats()

	if stats.WorkerID != 1 {
		t.Errorf("Expected WorkerID 1, got %d", stats.WorkerID)
	}
	if stats.ProcessedCount != 0 {
		t.Errorf("Expected ProcessedCount 0, got %d", stats.ProcessedCount)
	}
	if stats.ErrorCount != 0 {
		t.Errorf("Expected ErrorCount 0, got %d", stats.ErrorCount)
	}
}

func TestWorkerStatsAfterProcessing(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	for i := 0; i < 3; i++ {
		rawLog := &models.RawLog{
			JSONData: []byte(`{"username": "testuser"}`),
		}
		sharedChannel <- rawLog
	}

	time.Sleep(200 * time.Millisecond)

	worker.Stop()

	stats := worker.Stats()

	if stats.ProcessedCount != 3 {
		t.Errorf("Expected ProcessedCount 3, got %d", stats.ProcessedCount)
	}
}

func TestWorkerParseError(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{
		parseFunc: func(rawLog *models.RawLog) (*models.LogEntry, error) {
			return nil, errors.New("parse error")
		},
	}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	rawLog := &models.RawLog{
		JSONData: []byte(`invalid`),
	}
	sharedChannel <- rawLog

	time.Sleep(100 * time.Millisecond)

	worker.Stop()

	stats := worker.Stats()

	if stats.ErrorCount != 1 {
		t.Errorf("Expected ErrorCount 1, got %d", stats.ErrorCount)
	}
	if stats.ProcessedCount != 0 {
		t.Errorf("Expected ProcessedCount 0, got %d", stats.ProcessedCount)
	}
}

func TestWorkerForwardError(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{
		forwardFunc: func(ctx context.Context, logEntry *models.LogEntry) error {
			return errors.New("forward error")
		},
	}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	rawLog := &models.RawLog{
		JSONData: []byte(`{"username": "testuser"}`),
	}
	sharedChannel <- rawLog

	time.Sleep(100 * time.Millisecond)

	worker.Stop()

	stats := worker.Stats()

	if stats.ErrorCount != 1 {
		t.Errorf("Expected ErrorCount 1, got %d", stats.ErrorCount)
	}
}

func TestWorkerChannelClosed(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}
	enricher := &mockEnricher{}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	close(sharedChannel)

	time.Sleep(100 * time.Millisecond)
}

func TestWorkerEnricherCalled(t *testing.T) {
	sharedChannel := make(chan *models.RawLog, 10)
	parser := &mockParser{}

	enricherCalled := false
	enricher := &mockEnricher{
		enrichFunc: func(logEntry *models.LogEntry) *models.LogEntry {
			enricherCalled = true
			logEntry.IsBlacklisted = true
			return logEntry
		},
	}
	forwarder := &mockForwarder{}

	worker := NewWorker(1, sharedChannel, parser, enricher, forwarder)
	worker.Start()

	rawLog := &models.RawLog{
		JSONData: []byte(`{"username": "testuser"}`),
	}
	sharedChannel <- rawLog

	time.Sleep(100 * time.Millisecond)

	worker.Stop()

	if !enricherCalled {
		t.Error("Expected enricher to be called")
	}
}

func TestWorkerStatsStruct(t *testing.T) {
	stats := WorkerStats{
		WorkerID:       5,
		ProcessedCount: 100,
		ErrorCount:     10,
	}

	if stats.WorkerID != 5 {
		t.Errorf("Expected WorkerID 5, got %d", stats.WorkerID)
	}
	if stats.ProcessedCount != 100 {
		t.Errorf("Expected ProcessedCount 100, got %d", stats.ProcessedCount)
	}
	if stats.ErrorCount != 10 {
		t.Errorf("Expected ErrorCount 10, got %d", stats.ErrorCount)
	}
}

