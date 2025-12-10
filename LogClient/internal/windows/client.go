package windows

import (
	"LogServer/internal/common"
	"fmt"
	"math/rand"
	"time"
)

// Client represents a Windows log client
type Client struct {
	hostname      string
	serverAddress string
	generator     *LogGenerator
	sender        *common.TCPSender
	random        *rand.Rand
	stopChannel   chan bool
}

// NewClient creates a new Windows log client
func NewClient(hostname string, serverAddress string) *Client {
	return &Client{
		hostname:      hostname,
		serverAddress: serverAddress,
		generator:     NewLogGenerator(hostname),
		random:        rand.New(rand.NewSource(time.Now().UnixNano())),
		stopChannel:   make(chan bool),
	}
}

// Start begins the log generation and sending process
func (client *Client) Start() error {
	client.sender = common.NewTCPSender(client.serverAddress)

	fmt.Printf("[Windows Client] Starting client for hostname: %s\n", client.hostname)
	fmt.Printf("[Windows Client] Connecting to TCP server at %s\n", client.serverAddress)

	err := client.sender.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	go client.generateAndSendLogs()
	return nil
}

// generateAndSendLogs continuously generates and sends logs
func (client *Client) generateAndSendLogs() {
	ticker := time.NewTicker(client.getRandomInterval())
	defer ticker.Stop()

	for {
		select {
		case <-client.stopChannel:
			fmt.Println("[Windows Client] Stopping log generation")
			return
		case <-ticker.C:
			client.sendRandomLog()
			ticker.Reset(client.getRandomInterval())
		}
	}
}

// sendRandomLog generates and sends a random log type
func (client *Client) sendRandomLog() {
	logTypes := []func() *common.LogMessage{
		client.generator.GenerateLoginAudit,
		client.generator.GenerateLogoutAudit,
		client.generator.GenerateEventLog,
		client.generator.GenerateFileAudit,
		client.generator.GenerateUserAudit,
	}

	// Select random log type
	selectedLogType := logTypes[client.random.Intn(len(logTypes))]
	logMessage := selectedLogType()

	err := client.sender.SendStructuredLog(logMessage)
	if err != nil {
		fmt.Printf("[Windows Client] Error sending log: %v\n", err)
		// Attempt to reconnect
		err = client.sender.ReconnectWithRetry(3, 2*time.Second)
		if err != nil {
			fmt.Printf("[Windows Client] Failed to reconnect: %v\n", err)
		}
	} else {
		fmt.Printf("[Windows Client] Sent: [%s] %s - %s\n", logMessage.EventCategory, logMessage.Hostname, logMessage.Message)
	}
}

// getRandomInterval returns a random interval between 1 and 2 seconds
func (client *Client) getRandomInterval() time.Duration {
	// Random duration between 1000ms and 2000ms
	milliseconds := 1000 + client.random.Intn(1001)
	return time.Duration(milliseconds) * time.Millisecond
}

// Stop stops the log generation
func (client *Client) Stop() {
	// Check if channel is already closed by trying to send
	select {
	case <-client.stopChannel:
		// Channel already closed
		return
	default:
		close(client.stopChannel)
	}

	if client.sender != nil {
		client.sender.Close()
	}
	fmt.Println("[Windows Client] Client stopped")
}

