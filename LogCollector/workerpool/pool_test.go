package workerpool

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"CentralizedLoggingSystem/config"
	"CentralizedLoggingSystem/models"
)

func resetConfigSingleton() {
	// Access the unexported fields through a test helper
	// We need to create a fresh config for each test
}

func createTestConfigFile(t *testing.T) string {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	configContent := `{
		"worker_count": 2,
		"channel_buffer_size": 100,
		"tcp_port": 5514,
		"udp_port": 5515,
		"central_logging_url": "http://localhost:8085",
		"forward_timeout_ms": 5000,
		"submit_timeout_ms": 100,
		"batch_size": 10,
		"batch_flush_timeout_ms": 1000,
		"blacklisted_usernames": ["admin"],
		"blacklisted_ips": ["192.168.1.100"]
	}`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	return configPath
}

func createTestConfig() *config.Config {
	cfg := &config.Config{
		WorkerCount:         2,
		ChannelBufferSize:   100,
		TCPPort:             5514,
		UDPPort:             5515,
		CentralLoggingURL:   "http://localhost:8085",
		ForwardTimeout:      5000,
		SubmitTimeoutMs:     100,
		BatchSize:           10,
		BatchFlushTimeoutMs: 1000,
	}
	return cfg
}

func TestNewPoolValidConfig(t *testing.T) {
	cfg := createTestConfig()

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	if pool == nil {
		t.Fatal("NewPool returned nil pool")
	}

	if pool.WorkerCount() != 2 {
		t.Errorf("Expected 2 workers, got %d", pool.WorkerCount())
	}
}

func TestNewPoolZeroWorkers(t *testing.T) {
	cfg := &config.Config{
		WorkerCount:       0,
		ChannelBufferSize: 100,
	}

	_, err := NewPool(cfg)
	if err == nil {
		t.Error("Expected error for zero workers")
	}
}

func TestNewPoolNegativeWorkers(t *testing.T) {
	cfg := &config.Config{
		WorkerCount:       -1,
		ChannelBufferSize: 100,
	}

	_, err := NewPool(cfg)
	if err == nil {
		t.Error("Expected error for negative workers")
	}
}

func TestPoolWorkerCount(t *testing.T) {
	cfg := createTestConfig()
	cfg.WorkerCount = 5

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	if pool.WorkerCount() != 5 {
		t.Errorf("Expected 5 workers, got %d", pool.WorkerCount())
	}
}

func TestPoolStartAndStop(t *testing.T) {
	cfg := createTestConfig()

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	pool.Start()
	time.Sleep(50 * time.Millisecond)
	pool.Stop()
}

func TestPoolSubmitSuccess(t *testing.T) {
	cfg := createTestConfig()
	cfg.SubmitTimeoutMs = 1000

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	rawLog := &models.RawLog{
		JSONData: []byte(`{"username": "testuser"}`),
	}

	success := pool.Submit(rawLog)
	if !success {
		t.Error("Expected Submit to succeed")
	}
}

func TestPoolSubmitTimeout(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 1
	cfg.SubmitTimeoutMs = 10

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	pool.Submit(&models.RawLog{JSONData: []byte(`{}`)})

	rawLog := &models.RawLog{
		JSONData: []byte(`{"username": "testuser"}`),
	}

	success := pool.Submit(rawLog)
	if success {
		t.Error("Expected Submit to timeout and fail")
	}
}

func TestPoolChannelLength(t *testing.T) {
	cfg := createTestConfig()

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	if pool.ChannelLength() != 0 {
		t.Errorf("Expected channel length 0, got %d", pool.ChannelLength())
	}

	pool.Submit(&models.RawLog{JSONData: []byte(`{}`)})

	if pool.ChannelLength() != 1 {
		t.Errorf("Expected channel length 1, got %d", pool.ChannelLength())
	}
}

func TestPoolStats(t *testing.T) {
	cfg := createTestConfig()
	cfg.WorkerCount = 3

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	stats := pool.Stats()

	if len(stats) != 3 {
		t.Errorf("Expected 3 worker stats, got %d", len(stats))
	}

	for i, stat := range stats {
		if stat.WorkerID != i {
			t.Errorf("Expected WorkerID %d, got %d", i, stat.WorkerID)
		}
	}
}

func TestPoolSubmitMultiple(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 100
	cfg.SubmitTimeoutMs = 1000

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	successCount := 0
	for i := 0; i < 50; i++ {
		rawLog := &models.RawLog{
			JSONData: []byte(`{"username": "testuser"}`),
		}
		if pool.Submit(rawLog) {
			successCount++
		}
	}

	if successCount != 50 {
		t.Errorf("Expected 50 successful submits, got %d", successCount)
	}
}

func TestPoolConcurrentSubmit(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 1000
	cfg.SubmitTimeoutMs = 1000

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	var wg sync.WaitGroup
	successCount := 0
	var mutex sync.Mutex

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rawLog := &models.RawLog{
				JSONData: []byte(`{"username": "testuser"}`),
			}
			if pool.Submit(rawLog) {
				mutex.Lock()
				successCount++
				mutex.Unlock()
			}
		}()
	}

	wg.Wait()

	if successCount != 100 {
		t.Errorf("Expected 100 successful submits, got %d", successCount)
	}
}

func TestPoolMinimumFlushTimeout(t *testing.T) {
	cfg := createTestConfig()
	cfg.BatchFlushTimeoutMs = 500

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	if pool == nil {
		t.Fatal("Pool should be created with minimum flush timeout")
	}
}

func TestPoolStatsAfterStart(t *testing.T) {
	cfg := createTestConfig()

	pool, err := NewPool(cfg)
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}

	pool.Start()
	time.Sleep(50 * time.Millisecond)

	stats := pool.Stats()
	if len(stats) != cfg.WorkerCount {
		t.Errorf("Expected %d worker stats, got %d", cfg.WorkerCount, len(stats))
	}

	pool.Stop()
}

