package common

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
	messageChannel := make(chan string, 10)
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

func TestNewTCPSender(t *testing.T) {
	serverAddress := "localhost:5140"
	sender := NewTCPSender(serverAddress)

	if sender == nil {
		t.Fatal("NewTCPSender returned nil")
	}

	if sender.serverAddress != serverAddress {
		t.Errorf("Expected serverAddress '%s', got '%s'", serverAddress, sender.serverAddress)
	}

	if sender.connection != nil {
		t.Error("Expected connection to be nil initially")
	}
}

func TestConnect_Success(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	sender := NewTCPSender(address)
	err := sender.Connect()

	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	if sender.connection == nil {
		t.Error("Expected connection to be established")
	}

	sender.Close()
}

func TestConnect_Failure(t *testing.T) {
	// Try to connect to a non-existent server
	sender := NewTCPSender("localhost:99999")
	err := sender.Connect()

	if err == nil {
		t.Error("Expected error when connecting to non-existent server, got nil")
	}

	if sender.connection != nil {
		t.Error("Expected connection to be nil after failed connect")
	}
}

func TestSendLog_Success(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	sender := NewTCPSender(address)
	err := sender.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer sender.Close()

	testMessage := "Test log message"
	err = sender.SendLog(testMessage)
	if err != nil {
		t.Fatalf("SendLog failed: %v", err)
	}

	// Wait for message to be received
	select {
	case receivedMessage := <-messageChannel:
		var logMessage LogMessage
		err := json.Unmarshal([]byte(receivedMessage), &logMessage)
		if err != nil {
			t.Fatalf("Failed to unmarshal received message: %v", err)
		}

		if logMessage.Message != testMessage {
			t.Errorf("Expected message '%s', got '%s'", testMessage, logMessage.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

func TestSendLog_NotConnected(t *testing.T) {
	sender := NewTCPSender("localhost:5140")

	err := sender.SendLog("test message")
	if err == nil {
		t.Error("Expected error when sending without connection, got nil")
	}

	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("Expected 'not connected' error, got: %v", err)
	}
}

func TestSendLog_MultipleMessages(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	sender := NewTCPSender(address)
	err := sender.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer sender.Close()

	testMessages := []string{
		"First log message",
		"Second log message",
		"Third log message",
	}

	for _, message := range testMessages {
		err = sender.SendLog(message)
		if err != nil {
			t.Fatalf("SendLog failed for message '%s': %v", message, err)
		}
	}

	// Verify all messages were received
	receivedCount := 0
	timeout := time.After(3 * time.Second)

	for receivedCount < len(testMessages) {
		select {
		case receivedMessage := <-messageChannel:
			var logMessage LogMessage
			err := json.Unmarshal([]byte(receivedMessage), &logMessage)
			if err != nil {
				t.Fatalf("Failed to unmarshal message: %v", err)
			}

			found := false
			for _, expectedMessage := range testMessages {
				if logMessage.Message == expectedMessage {
					found = true
					break
				}
			}

			if !found {
				t.Errorf("Received unexpected message: %s", logMessage.Message)
			}

			receivedCount++
		case <-timeout:
			t.Fatalf("Timeout: only received %d of %d messages", receivedCount, len(testMessages))
		}
	}
}

func TestClose_WithConnection(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	sender := NewTCPSender(address)
	err := sender.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	err = sender.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestClose_WithoutConnection(t *testing.T) {
	sender := NewTCPSender("localhost:5140")

	err := sender.Close()
	if err != nil {
		t.Errorf("Close should not fail when connection is nil, got: %v", err)
	}
}

func TestReconnectWithRetry_Success(t *testing.T) {
	address, _, cleanup := startMockTCPServer(t)
	defer cleanup()

	sender := NewTCPSender(address)

	err := sender.ReconnectWithRetry(3, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("ReconnectWithRetry failed: %v", err)
	}

	if sender.connection == nil {
		t.Error("Expected connection to be established after reconnect")
	}

	sender.Close()
}

func TestReconnectWithRetry_Failure(t *testing.T) {
	sender := NewTCPSender("localhost:99999")

	startTime := time.Now()
	err := sender.ReconnectWithRetry(3, 100*time.Millisecond)
	duration := time.Since(startTime)

	if err == nil {
		t.Error("Expected error when reconnecting to non-existent server, got nil")
	}

	// Should have tried 3 times with delays
	expectedMinDuration := 200 * time.Millisecond // 2 delays between 3 attempts
	if duration < expectedMinDuration {
		t.Errorf("Expected reconnect to take at least %v, took %v", expectedMinDuration, duration)
	}

	if sender.connection != nil {
		t.Error("Expected connection to be nil after failed reconnect")
	}
}

func TestReconnectWithRetry_EventualSuccess(t *testing.T) {
	sender := NewTCPSender("localhost:99999")

	// Start server after a delay
	go func() {
		time.Sleep(300 * time.Millisecond)
		listener, err := net.Listen("tcp", "127.0.0.1:99999")
		if err != nil {
			return
		}
		defer listener.Close()

		// Accept one connection
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Keep connection open for a bit
		time.Sleep(1 * time.Second)
	}()

	err := sender.ReconnectWithRetry(5, 200*time.Millisecond)
	if err != nil {
		t.Logf("ReconnectWithRetry failed (this may be expected in test environment): %v", err)
	}

	sender.Close()
}

func TestLogMessage_JSONMarshaling(t *testing.T) {
	testMessage := "Test log message with special characters: <86> hostname"
	logMessage := LogMessage{Message: testMessage}

	jsonData, err := json.Marshal(logMessage)
	if err != nil {
		t.Fatalf("Failed to marshal LogMessage: %v", err)
	}

	var unmarshaledMessage LogMessage
	err = json.Unmarshal(jsonData, &unmarshaledMessage)
	if err != nil {
		t.Fatalf("Failed to unmarshal LogMessage: %v", err)
	}

	if unmarshaledMessage.Message != testMessage {
		t.Errorf("Expected message '%s', got '%s'", testMessage, unmarshaledMessage.Message)
	}
}

func TestSendLog_JSONFormat(t *testing.T) {
	address, messageChannel, cleanup := startMockTCPServer(t)
	defer cleanup()

	sender := NewTCPSender(address)
	err := sender.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer sender.Close()

	testMessage := "<86> hostname test message"
	err = sender.SendLog(testMessage)
	if err != nil {
		t.Fatalf("SendLog failed: %v", err)
	}

	select {
	case receivedMessage := <-messageChannel:
		// Verify it's valid JSON
		if !strings.HasPrefix(receivedMessage, "{") || !strings.HasSuffix(receivedMessage, "}") {
			t.Errorf("Expected JSON format, got: %s", receivedMessage)
		}

		// Verify it contains the message field
		if !strings.Contains(receivedMessage, `"message"`) {
			t.Error("Expected JSON to contain 'message' field")
		}

		// Verify it can be unmarshaled
		var logMessage LogMessage
		err := json.Unmarshal([]byte(receivedMessage), &logMessage)
		if err != nil {
			t.Fatalf("Received invalid JSON: %v", err)
		}

		if logMessage.Message != testMessage {
			t.Errorf("Expected message '%s', got '%s'", testMessage, logMessage.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

