package forwarder

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"CentralizedLoggingSystem/models"
)

func TestNewHTTPForwarder(t *testing.T) {
	forwarder := NewHTTPForwarder("http://localhost:8085", 5000)

	if forwarder == nil {
		t.Fatal("NewHTTPForwarder returned nil")
	}

	if forwarder.baseURL != "http://localhost:8085" {
		t.Errorf("Expected baseURL 'http://localhost:8085', got %q", forwarder.baseURL)
	}
}

func TestHTTPForwarderForwardNilEntry(t *testing.T) {
	forwarder := NewHTTPForwarder("http://localhost:8085", 5000)

	err := forwarder.Forward(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil entry")
	}
}

func TestHTTPForwarderForwardSuccess(t *testing.T) {
	var receivedBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST method, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/ingest" {
			t.Errorf("Expected path '/api/v1/ingest', got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type 'application/json', got %s", r.Header.Get("Content-Type"))
		}

		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		receivedBody = buf[:n]

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp:     time.Now(),
		Username:      "testuser",
		Hostname:      "server01",
		Severity:      "INFO",
		Message:       "Test message",
		IsBlacklisted: false,
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err != nil {
		t.Fatalf("Forward returned error: %v", err)
	}

	if len(receivedBody) == 0 {
		t.Error("Server received empty body")
	}
}

func TestHTTPForwarderForwardServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err == nil {
		t.Error("Expected error for server error response")
	}
}

func TestHTTPForwarderForwardContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(ctx, logEntry)
	if err == nil {
		t.Error("Expected error for canceled context")
	}
}

func TestHTTPForwarderForwardBadGateway(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err == nil {
		t.Error("Expected error for bad gateway response")
	}
}

func TestNewBatchForwarder(t *testing.T) {
	httpForwarder := NewHTTPForwarder("http://localhost:8085", 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 10, 5, 100)

	if batchForwarder == nil {
		t.Fatal("NewBatchForwarder returned nil")
	}

	if batchForwarder.maximumBatchSize != 10 {
		t.Errorf("Expected maximumBatchSize 10, got %d", batchForwarder.maximumBatchSize)
	}

	if batchForwarder.flushTimeoutSeconds != 5 {
		t.Errorf("Expected flushTimeoutSeconds 5, got %d", batchForwarder.flushTimeoutSeconds)
	}
}

func TestBatchForwarderForwardAddsToChannel(t *testing.T) {
	httpForwarder := NewHTTPForwarder("http://localhost:8085", 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 10, 5, 100)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := batchForwarder.Forward(context.Background(), logEntry)
	if err != nil {
		t.Fatalf("Forward returned error: %v", err)
	}

	if len(batchForwarder.logEntryChannel) != 1 {
		t.Errorf("Expected 1 entry in channel, got %d", len(batchForwarder.logEntryChannel))
	}
}

func TestBatchForwarderForwardContextCanceled(t *testing.T) {
	httpForwarder := NewHTTPForwarder("http://localhost:8085", 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 10, 5, 1)

	batchForwarder.logEntryChannel <- &models.LogEntry{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := batchForwarder.Forward(ctx, logEntry)
	if err == nil {
		t.Error("Expected error for canceled context")
	}
}

func TestBatchForwarderStartAndStop(t *testing.T) {
	var forwardCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwardCount.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	httpForwarder := NewHTTPForwarder(server.URL, 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 2, 1, 100)

	batchForwarder.Start()

	for i := 0; i < 3; i++ {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			Username:  "testuser",
		}
		batchForwarder.Forward(context.Background(), logEntry)
	}

	time.Sleep(100 * time.Millisecond)

	batchForwarder.Stop()

	if forwardCount.Load() < 2 {
		t.Errorf("Expected at least 2 forwards, got %d", forwardCount.Load())
	}
}

func TestBatchForwarderFlushOnBatchFull(t *testing.T) {
	var forwardCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwardCount.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	httpForwarder := NewHTTPForwarder(server.URL, 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 3, 60, 100)

	batchForwarder.Start()

	for i := 0; i < 3; i++ {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			Username:  "testuser",
		}
		batchForwarder.Forward(context.Background(), logEntry)
	}

	time.Sleep(100 * time.Millisecond)

	batchForwarder.Stop()

	if forwardCount.Load() != 3 {
		t.Errorf("Expected 3 forwards (batch full), got %d", forwardCount.Load())
	}
}

func TestBatchForwarderFlushOnTimeout(t *testing.T) {
	var forwardCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwardCount.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	httpForwarder := NewHTTPForwarder(server.URL, 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 100, 1, 100)

	batchForwarder.Start()

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}
	batchForwarder.Forward(context.Background(), logEntry)

	time.Sleep(1500 * time.Millisecond)

	batchForwarder.Stop()

	if forwardCount.Load() != 1 {
		t.Errorf("Expected 1 forward (timeout flush), got %d", forwardCount.Load())
	}
}

func TestBatchForwarderFlushOnStop(t *testing.T) {
	var forwardCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwardCount.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	httpForwarder := NewHTTPForwarder(server.URL, 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 100, 60, 100)

	batchForwarder.Start()

	for i := 0; i < 5; i++ {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			Username:  "testuser",
		}
		batchForwarder.Forward(context.Background(), logEntry)
	}

	// Wait for entries to be received by the batch forwarder goroutine
	time.Sleep(50 * time.Millisecond)

	batchForwarder.Stop()

	if forwardCount.Load() != 5 {
		t.Errorf("Expected 5 forwards (flush on stop), got %d", forwardCount.Load())
	}
}

func TestHTTPForwarderForwardValidJSON(t *testing.T) {
	var receivedEntry models.LogEntry
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)
		decoder.Decode(&receivedEntry)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp:       time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		EventCategory:   "login.audit",
		EventSourceType: "sshd",
		Username:        "testuser",
		Hostname:        "server01",
		Severity:        "INFO",
		Message:         "Test message",
		IsBlacklisted:   true,
		SourceIP:        "192.168.1.100",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err != nil {
		t.Fatalf("Forward returned error: %v", err)
	}

	if receivedEntry.Username != "testuser" {
		t.Errorf("Expected Username 'testuser', got %q", receivedEntry.Username)
	}
	if receivedEntry.IsBlacklisted != true {
		t.Error("Expected IsBlacklisted to be true")
	}
}

func TestHTTPForwarderForwardConnectionRefused(t *testing.T) {
	forwarder := NewHTTPForwarder("http://localhost:59999", 1000)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err == nil {
		t.Error("Expected error for connection refused")
	}
}

func TestHTTPForwarderForwardStatus201(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err != nil {
		t.Errorf("Expected no error for 201 status, got: %v", err)
	}
}

func TestHTTPForwarderForwardStatus299(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(299)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err != nil {
		t.Errorf("Expected no error for 299 status, got: %v", err)
	}
}

func TestHTTPForwarderForwardStatus300(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMultipleChoices)
	}))
	defer server.Close()

	forwarder := NewHTTPForwarder(server.URL, 5000)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "testuser",
	}

	err := forwarder.Forward(context.Background(), logEntry)
	if err == nil {
		t.Error("Expected error for 300 status")
	}
}

func TestBatchForwarderFlushBatchWithErrors(t *testing.T) {
	var forwardCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwardCount.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	httpForwarder := NewHTTPForwarder(server.URL, 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 2, 60, 100)

	batchForwarder.Start()

	for i := 0; i < 2; i++ {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			Username:  "testuser",
		}
		batchForwarder.Forward(context.Background(), logEntry)
	}

	time.Sleep(100 * time.Millisecond)

	batchForwarder.Stop()

	// Even with errors, all entries should be attempted
	if forwardCount.Load() != 2 {
		t.Errorf("Expected 2 forward attempts, got %d", forwardCount.Load())
	}
}

func TestBatchForwarderMultipleBatches(t *testing.T) {
	var forwardCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwardCount.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	httpForwarder := NewHTTPForwarder(server.URL, 5000)
	batchForwarder := NewBatchForwarder(httpForwarder, 3, 60, 100)

	batchForwarder.Start()

	// Send 7 entries - should trigger 2 full batches (3+3) and 1 partial (1)
	for i := 0; i < 7; i++ {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			Username:  "testuser",
		}
		batchForwarder.Forward(context.Background(), logEntry)
	}

	time.Sleep(100 * time.Millisecond)

	batchForwarder.Stop()

	if forwardCount.Load() != 7 {
		t.Errorf("Expected 7 forwards, got %d", forwardCount.Load())
	}
}
