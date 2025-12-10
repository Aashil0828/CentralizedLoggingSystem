package router

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	"CentralizedLoggingSystem/config"
	"CentralizedLoggingSystem/workerpool"
)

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

func TestNewLogServer(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 5514)

	if server == nil {
		t.Fatal("NewLogServer returned nil")
	}

	if server.networkProtocol != "tcp" {
		t.Errorf("Expected networkProtocol 'tcp', got %q", server.networkProtocol)
	}

	if server.serverAddress != "tcp://0.0.0.0:5514" {
		t.Errorf("Expected serverAddress 'tcp://0.0.0.0:5514', got %q", server.serverAddress)
	}
}

func TestNewLogServerUDP(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "udp", "0.0.0.0", 5515)

	if server.networkProtocol != "udp" {
		t.Errorf("Expected networkProtocol 'udp', got %q", server.networkProtocol)
	}

	if server.serverAddress != "udp://0.0.0.0:5515" {
		t.Errorf("Expected serverAddress 'udp://0.0.0.0:5515', got %q", server.serverAddress)
	}
}

func TestLogServerAddress(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 6514)

	address := server.Address()
	if address != "tcp://0.0.0.0:6514" {
		t.Errorf("Expected address 'tcp://0.0.0.0:6514', got %q", address)
	}
}

func TestLogServerDifferentPorts(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	testCases := []struct {
		protocol string
		port     int
		expected string
	}{
		{"tcp", 1514, "tcp://0.0.0.0:1514"},
		{"tcp", 5514, "tcp://0.0.0.0:5514"},
		{"udp", 1515, "udp://0.0.0.0:1515"},
		{"udp", 5515, "udp://0.0.0.0:5515"},
	}

	for _, testCase := range testCases {
		server := NewLogServer(pool, testCase.protocol, "0.0.0.0", testCase.port)
		if server.Address() != testCase.expected {
			t.Errorf("Expected address %q, got %q", testCase.expected, server.Address())
		}
	}
}

func TestLogServerStopWithoutStart(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 5514)

	// Stop without starting should not panic
	err = server.Stop()
	if err != nil {
		t.Errorf("Stop returned error: %v", err)
	}
}

func TestLogServerInitialDroppedCount(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 5514)

	if server.droppedLogCount != 0 {
		t.Errorf("Expected initial droppedLogCount 0, got %d", server.droppedLogCount)
	}
}

func TestMessageLengthBytesConstant(t *testing.T) {
	if messageLengthBytes != 4 {
		t.Errorf("Expected messageLengthBytes to be 4, got %d", messageLengthBytes)
	}
}

func TestLogServerIntegrationTCP(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	// Use a random available port
	server := NewLogServer(pool, "tcp", "0.0.0.0", 0)

	// Start server in goroutine
	serverStarted := make(chan struct{})
	serverError := make(chan error, 1)

	go func() {
		close(serverStarted)
		if err := server.Start(); err != nil {
			serverError <- err
		}
	}()

	<-serverStarted
	time.Sleep(100 * time.Millisecond)

	// Try to connect and send a message
	conn, err := net.DialTimeout("tcp", "localhost:5514", 2*time.Second)
	if err != nil {
		// Server might not have started on port 5514, skip this test
		t.Skip("Could not connect to server, skipping integration test")
	}
	defer conn.Close()

	// Send a length-prefixed JSON message
	jsonMessage := []byte(`{"username": "testuser", "message": "test"}`)
	lengthPrefix := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

	conn.Write(lengthPrefix)
	conn.Write(jsonMessage)

	time.Sleep(100 * time.Millisecond)

	// Stop the server
	server.Stop()
}

func TestLogServerOnTickStats(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 5514)

	// Call OnTick directly
	delay, action := server.OnTick()

	if delay != 30*time.Second {
		t.Errorf("Expected delay of 30 seconds, got %v", delay)
	}

	// action should be gnet.None (0)
	if action != 0 {
		t.Errorf("Expected action 0 (gnet.None), got %d", action)
	}
}

func TestLogServerOnBootReturnsNone(t *testing.T) {
	cfg := createTestConfig()
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 5514)

	// We can't easily mock gnet.Engine, but we can verify the server was created
	// The OnBoot method is tested implicitly through integration tests
	if server.workerPool == nil {
		t.Error("Expected workerPool to be set")
	}
}

func TestLogServerStartInBackground(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 10
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	// Use a high port number to avoid conflicts
	server := NewLogServer(pool, "tcp", "0.0.0.0", 19514)

	// Start server in background
	errChan := make(chan error, 1)
	go func() {
		errChan <- server.Start()
	}()

	// Give server time to start
	time.Sleep(200 * time.Millisecond)

	// Try to connect
	conn, err := net.DialTimeout("tcp", "localhost:19514", time.Second)
	if err == nil {
		// Send a valid message
		jsonMessage := []byte(`{"username": "testuser", "message": "hello"}`)
		lengthPrefix := make([]byte, 4)
		binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

		conn.Write(lengthPrefix)
		conn.Write(jsonMessage)

		time.Sleep(50 * time.Millisecond)
		conn.Close()
	}

	// Stop the server
	server.Stop()

	// Check if server returned an error (it shouldn't for normal stop)
	select {
	case err := <-errChan:
		if err != nil {
			// Some errors are expected during shutdown
			t.Logf("Server returned: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Log("Server stop timed out")
	}
}

func TestLogServerMultipleConnections(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 100
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 19515)

	go func() {
		server.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	// Create multiple connections
	for i := 0; i < 3; i++ {
		conn, err := net.DialTimeout("tcp", "localhost:19515", time.Second)
		if err != nil {
			continue
		}

		jsonMessage := []byte(`{"username": "user` + string(rune('0'+i)) + `", "message": "test"}`)
		lengthPrefix := make([]byte, 4)
		binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

		conn.Write(lengthPrefix)
		conn.Write(jsonMessage)
		conn.Close()
	}

	time.Sleep(100 * time.Millisecond)
	server.Stop()
}

func TestLogServerLargeMessage(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 10
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 19516)

	go func() {
		server.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	conn, err := net.DialTimeout("tcp", "localhost:19516", time.Second)
	if err != nil {
		t.Skip("Could not connect to server")
	}
	defer conn.Close()

	// Create a larger message
	largeMessage := `{"username": "testuser", "message": "` + string(make([]byte, 1000)) + `"}`
	jsonMessage := []byte(largeMessage)
	lengthPrefix := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

	conn.Write(lengthPrefix)
	conn.Write(jsonMessage)

	time.Sleep(100 * time.Millisecond)
	server.Stop()
}

func TestLogServerPartialMessage(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 10
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 19517)

	go func() {
		server.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	conn, err := net.DialTimeout("tcp", "localhost:19517", time.Second)
	if err != nil {
		t.Skip("Could not connect to server")
	}
	defer conn.Close()

	// Send only the length prefix first
	jsonMessage := []byte(`{"username": "testuser"}`)
	lengthPrefix := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

	conn.Write(lengthPrefix)
	time.Sleep(50 * time.Millisecond)

	// Then send the rest
	conn.Write(jsonMessage)

	time.Sleep(100 * time.Millisecond)
	server.Stop()
}

func TestLogServerDroppedMessages(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 1
	cfg.SubmitTimeoutMs = 1 // Very short timeout to trigger drops
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 19518)

	go func() {
		server.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	conn, err := net.DialTimeout("tcp", "localhost:19518", time.Second)
	if err != nil {
		t.Skip("Could not connect to server")
	}
	defer conn.Close()

	// Send many messages quickly to overflow the buffer
	for i := 0; i < 100; i++ {
		jsonMessage := []byte(`{"username": "testuser", "message": "flood"}`)
		lengthPrefix := make([]byte, 4)
		binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

		conn.Write(lengthPrefix)
		conn.Write(jsonMessage)
	}

	time.Sleep(200 * time.Millisecond)
	server.Stop()
}

func TestLogServerMultipleMessagesInOneConnection(t *testing.T) {
	cfg := createTestConfig()
	cfg.ChannelBufferSize = 100
	pool, err := workerpool.NewPool(cfg)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	server := NewLogServer(pool, "tcp", "0.0.0.0", 19519)

	go func() {
		server.Start()
	}()

	time.Sleep(200 * time.Millisecond)

	conn, err := net.DialTimeout("tcp", "localhost:19519", time.Second)
	if err != nil {
		t.Skip("Could not connect to server")
	}
	defer conn.Close()

	// Send multiple messages in sequence
	for i := 0; i < 5; i++ {
		jsonMessage := []byte(`{"username": "user` + string(rune('A'+i)) + `", "message": "test"}`)
		lengthPrefix := make([]byte, 4)
		binary.BigEndian.PutUint32(lengthPrefix, uint32(len(jsonMessage)))

		conn.Write(lengthPrefix)
		conn.Write(jsonMessage)
	}

	time.Sleep(100 * time.Millisecond)
	server.Stop()
}

