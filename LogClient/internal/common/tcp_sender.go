package common

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// LogMessage represents the structure of a log message
type LogMessage struct {
	Timestamp        string                 `json:"timestamp"`
	EventCategory    string                 `json:"event.category"`
	EventSourceType  string                 `json:"event.source.type"`
	Username         string                 `json:"username,omitempty"`
	Hostname         string                 `json:"hostname"`
	Severity         string                 `json:"severity"`
	SourceIP         string                 `json:"source.ip,omitempty"`
	Message          string                 `json:"message"`
	Service          string                 `json:"service"`
	Level            string                 `json:"level"`
	AdditionalFields map[string]interface{} `json:"-"` // For any extra fields
}

// TCPSender handles sending logs to a TCP server
type TCPSender struct {
	serverAddress string
	connection    net.Conn
}

// NewTCPSender creates a new TCP sender instance
func NewTCPSender(serverAddress string) *TCPSender {
	return &TCPSender{
		serverAddress: serverAddress,
	}
}

// Connect establishes a connection to the TCP server
func (sender *TCPSender) Connect() error {
	connection, err := net.Dial("tcp", sender.serverAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", sender.serverAddress, err)
	}
	sender.connection = connection
	fmt.Printf("Connected to TCP server at %s\n", sender.serverAddress)
	return nil
}

// SendLog sends a log message to the TCP server (deprecated - use SendStructuredLog)
func (sender *TCPSender) SendLog(logMessage string) error {
	if sender.connection == nil {
		return fmt.Errorf("not connected to server")
	}

	// For backward compatibility, wrap plain string in old format
	message := struct {
		Message string `json:"message"`
	}{Message: logMessage}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal log message: %w", err)
	}

	jsonData = append(jsonData, '\n')
	_, err = sender.connection.Write(jsonData)
	if err != nil {
		return fmt.Errorf("failed to send log: %w", err)
	}

	return nil
}

// SendStructuredLog sends a structured log message with 4-byte length prefix
func (sender *TCPSender) SendStructuredLog(logMessage *LogMessage) error {
	if sender.connection == nil {
		return fmt.Errorf("not connected to server")
	}

	// Marshal the log message to JSON
	jsonData, err := json.Marshal(logMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal log message: %w", err)
	}

	// Create 4-byte length prefix (big-endian)
	messageLength := uint32(len(jsonData))
	lengthPrefix := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthPrefix, messageLength)

	// Send length prefix followed by JSON payload
	_, err = sender.connection.Write(lengthPrefix)
	if err != nil {
		return fmt.Errorf("failed to send length prefix: %w", err)
	}

	_, err = sender.connection.Write(jsonData)
	if err != nil {
		return fmt.Errorf("failed to send log: %w", err)
	}

	return nil
}

// NewLogMessage creates a new structured log message
func NewLogMessage(timestamp time.Time, category, sourceType, username, hostname, severity, sourceIP, message string) *LogMessage {
	return &LogMessage{
		Timestamp:       timestamp.Format(time.RFC3339),
		EventCategory:   category,
		EventSourceType: sourceType,
		Username:        username,
		Hostname:        hostname,
		Severity:        severity,
		SourceIP:        sourceIP,
		Message:         message,
		Service:         "test",
		Level:           "info",
	}
}

// Close closes the TCP connection
func (sender *TCPSender) Close() error {
	if sender.connection != nil {
		return sender.connection.Close()
	}
	return nil
}

// ReconnectWithRetry attempts to reconnect to the server with retries
func (sender *TCPSender) ReconnectWithRetry(maxRetries int, retryDelay time.Duration) error {
	for attempt := 1; attempt <= maxRetries; attempt++ {
		fmt.Printf("Attempting to reconnect (attempt %d/%d)...\n", attempt, maxRetries)
		err := sender.Connect()
		if err == nil {
			return nil
		}
		if attempt < maxRetries {
			time.Sleep(retryDelay)
		}
	}
	return fmt.Errorf("failed to reconnect after %d attempts", maxRetries)
}
