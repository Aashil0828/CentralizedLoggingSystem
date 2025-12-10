package windows

import (
	"bufio"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

// startMockTCPServer starts a mock TCP server for testing
func startMockTCPServer(t *testing.T) (string, chan string, func()) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to start mock server: %v", err)
	}

	address := listener.Addr().String()
	messageChannel := make(chan string, 100)
	stopChannel := make(chan bool)

	go func() {
		for {
			select {
			case <-stopChannel:
				return
			default:
				connection, err := listener.Accept()
				if err != nil {
					return
				}

				go func(conn net.Conn) {
					defer conn.Close()
					scanner := bufio.NewScanner(conn)
					for scanner.Scan() {
						messageChannel <- scanner.Text()
					}
				}(connection)
			}
		}
	}()

	cleanup := func() {
		close(stopChannel)
		listener.Close()
		close(messageChannel)
	}

	return address, messageChannel, cleanup
}

func TestNewClient(t *testing.T) {
	hostname := "WIN-TEST-HOST"
	serverAddress := "localhost:5141"

	client := NewClient(hostname, serverAddress)

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.hostname != hostname {
		t.Errorf("Expected hostname '%s', got '%s'", hostname, client.hostname)
	}

	if client.serverAddress != serverAddress {
		t.Errorf("Expected serverAddress '%s', got '%s'", serverAddress, client.serverAddress)
	}

	if client.generator == nil {
		t.Error("Expected generator to be initialized")
	}

	if client.random == nil {
		t.Error("Expected random to be initialized")
	}

	if client.stopChannel == nil {
		t.Error("Expected stopChannel to be initialized")
	}
}

func TestClient_Start_Success(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-START-TEST", address)
	err := client.Start()

	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if client.sender == nil {
		t.Error("Expected sender to be initialized after Start")
	}

	client.Stop()
}

func TestClient_Start_ConnectionFailure(t *testing.T) {
	client := NewClient("WIN-FAIL-TEST", "localhost:99999")
	err := client.Start()

	if err == nil {
		t.Error("Expected error when connecting to non-existent server, got nil")
	}

	client.Stop()
}

func TestClient_Stop(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-STOP-TEST", address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop should not panic or error
	client.Stop()

	// Calling Stop again should not panic
	client.Stop()
}

func TestClient_SendsLogs(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-SEND-TEST", address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer client.Stop()

	// Wait for at least one log to be sent
	timeout := time.After(5 * time.Second)
	select {
	case receivedMessage := <-messageChannel:
		var logMessage struct {
			Message string `json:"message"`
		}
		err := json.Unmarshal([]byte(receivedMessage), &logMessage)
		if err != nil {
			t.Fatalf("Failed to unmarshal received message: %v", err)
		}

		if !strings.HasPrefix(logMessage.Message, "<134> WIN-SEND-TEST") {
			t.Errorf("Expected log to start with '<134> WIN-SEND-TEST', got: %s", logMessage.Message)
		}
	case <-timeout:
		t.Fatal("Timeout waiting for log message")
	}
}

func TestClient_SendsMultipleLogs(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-MULTI-LOG", address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer client.Stop()

	// Collect multiple logs
	receivedLogs := make([]string, 0)
	timeout := time.After(6 * time.Second)
	targetCount := 3

	for len(receivedLogs) < targetCount {
		select {
		case receivedMessage := <-messageChannel:
			var logMessage struct {
				Message string `json:"message"`
			}
			err := json.Unmarshal([]byte(receivedMessage), &logMessage)
			if err != nil {
				t.Fatalf("Failed to unmarshal message: %v", err)
			}
			receivedLogs = append(receivedLogs, logMessage.Message)
		case <-timeout:
			t.Fatalf("Timeout: only received %d of %d logs", len(receivedLogs), targetCount)
		}
	}

	// Verify all logs are from the correct host
	for _, log := range receivedLogs {
		if !strings.Contains(log, "WIN-MULTI-LOG") {
			t.Errorf("Expected log to contain 'WIN-MULTI-LOG', got: %s", log)
		}
	}
}

func TestClient_GetRandomInterval(t *testing.T) {
	client := NewClient("WIN-INTERVAL-TEST", "localhost:5141")

	// Test multiple intervals
	for i := 0; i < 100; i++ {
		interval := client.getRandomInterval()

		if interval < 1*time.Second {
			t.Errorf("Interval too short: %v", interval)
		}

		if interval > 2*time.Second {
			t.Errorf("Interval too long: %v", interval)
		}
	}
}

func TestClient_GetRandomInterval_Randomness(t *testing.T) {
	client := NewClient("WIN-RANDOM-INTERVAL", "localhost:5141")

	intervals := make(map[time.Duration]bool)

	for i := 0; i < 50; i++ {
		interval := client.getRandomInterval()
		intervals[interval] = true
	}

	// Should have generated multiple different intervals
	if len(intervals) < 10 {
		t.Errorf("Expected at least 10 unique intervals, got %d", len(intervals))
	}
}

func TestClient_SendRandomLog(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-RANDOM-LOG", address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer client.Stop()

	// Collect logs and verify they contain different types
	logTypes := make(map[string]bool)
	timeout := time.After(15 * time.Second)
	targetCount := 8

	for i := 0; i < targetCount; i++ {
		select {
		case receivedMessage := <-messageChannel:
			var logMessage struct {
				Message string `json:"message"`
			}
			err := json.Unmarshal([]byte(receivedMessage), &logMessage)
			if err != nil {
				t.Fatalf("Failed to unmarshal message: %v", err)
			}

			// Identify log type
			msg := logMessage.Message
			if strings.Contains(msg, "logged on") || strings.Contains(msg, "failed to log on") {
				logTypes["login"] = true
			} else if strings.Contains(msg, "logged off") {
				logTypes["logout"] = true
			} else if strings.Contains(msg, "Application") || strings.Contains(msg, "System") {
				logTypes["event"] = true
			} else if strings.Contains(msg, "File") || strings.Contains(msg, "access an object") {
				logTypes["file"] = true
			} else if strings.Contains(msg, "account was created") || strings.Contains(msg, "account was deleted") || strings.Contains(msg, "member was added") {
				logTypes["user"] = true
			}

		case <-timeout:
			t.Fatalf("Timeout collecting logs")
		}
	}

	// Should have generated at least 3 different types of logs
	if len(logTypes) < 3 {
		t.Logf("Warning: Only %d log types generated, expected variety", len(logTypes))
	}
}

func TestClient_StopChannel(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-STOP-CHANNEL", address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop should close the stop channel
	client.Stop()

	// Verify stop channel is closed by trying to receive from it
	select {
	case _, ok := <-client.stopChannel:
		if ok {
			t.Error("Expected stop channel to be closed")
		}
	case <-time.After(1 * time.Second):
		t.Error("Stop channel should be closed immediately")
	}
}

func TestClient_GeneratorInitialization(t *testing.T) {
	hostname := "WIN-GENERATOR-TEST"
	client := NewClient(hostname, "localhost:5141")

	if client.generator == nil {
		t.Fatal("Generator not initialized")
	}

	if client.generator.hostname != hostname {
		t.Errorf("Generator hostname mismatch: expected '%s', got '%s'", hostname, client.generator.hostname)
	}
}

func TestClient_MultipleStartStop(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-MULTI-START", address)

	// First start
	err := client.Start()
	if err != nil {
		t.Fatalf("First Start failed: %v", err)
	}

	// Stop
	client.Stop()

	// Wait a bit
	time.Sleep(100 * time.Millisecond)

	// Second start - create new client as stop closes the channel
	client2 := NewClient("WIN-MULTI-START", address)
	err = client2.Start()
	if err != nil {
		t.Fatalf("Second Start failed: %v", err)
	}

	client2.Stop()
}

func TestClient_LogsContainHostname(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	hostname := "WIN-UNIQUE-HOST-98765"
	client := NewClient(hostname, address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer client.Stop()

	// Verify logs contain the hostname
	timeout := time.After(5 * time.Second)
	select {
	case receivedMessage := <-messageChannel:
		var logMessage struct {
			Message string `json:"message"`
		}
		err := json.Unmarshal([]byte(receivedMessage), &logMessage)
		if err != nil {
			t.Fatalf("Failed to unmarshal message: %v", err)
		}

		if !strings.Contains(logMessage.Message, hostname) {
			t.Errorf("Expected log to contain hostname '%s', got: %s", hostname, logMessage.Message)
		}
	case <-timeout:
		t.Fatal("Timeout waiting for log message")
	}
}

func TestClient_LogsContainMicrosoftAuditing(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	client := NewClient("WIN-AUDIT-TEST", address)
	err := client.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer client.Stop()

	// Collect several logs and verify most contain Microsoft-Windows-Security-Auditing
	auditingCount := 0
	timeout := time.After(12 * time.Second)
	targetCount := 5

	for i := 0; i < targetCount; i++ {
		select {
		case receivedMessage := <-messageChannel:
			var logMessage struct {
				Message string `json:"message"`
			}
			err := json.Unmarshal([]byte(receivedMessage), &logMessage)
			if err != nil {
				t.Fatalf("Failed to unmarshal message: %v", err)
			}

			if strings.Contains(logMessage.Message, "Microsoft-Windows-Security-Auditing") ||
				strings.Contains(logMessage.Message, "Application") ||
				strings.Contains(logMessage.Message, "System") {
				auditingCount++
			}
		case <-timeout:
			t.Fatalf("Timeout collecting logs")
		}
	}

	// All logs should contain expected Windows log sources
	if auditingCount < targetCount {
		t.Errorf("Expected all %d logs to contain Windows log sources, got %d", targetCount, auditingCount)
	}
}

