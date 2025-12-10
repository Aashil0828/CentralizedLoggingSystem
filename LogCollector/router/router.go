package router

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"time"

	"github.com/panjf2000/gnet/v2"

	"CentralizedLoggingSystem/models"
	"CentralizedLoggingSystem/workerpool"
)

const (
	// messageLengthBytes is the number of bytes used to store the message length prefix
	messageLengthBytes = 4
)

// LogServer implements gnet.EventHandler for high-performance log collection
type LogServer struct {
	gnet.BuiltinEventEngine
	workerPool      *workerpool.Pool
	serverAddress   string
	networkProtocol string
	gnetEngine      gnet.Engine
	droppedLogCount uint64
}

// NewLogServer creates a new LogServer instance
func NewLogServer(workerPool *workerpool.Pool, networkProtocol string, bindAddress string, portNumber int) *LogServer {
	return &LogServer{
		workerPool:      workerPool,
		serverAddress:   fmt.Sprintf("%s://%s:%d", networkProtocol, bindAddress, portNumber),
		networkProtocol: networkProtocol,
	}
}

// OnBoot is called when the server starts
func (logServer *LogServer) OnBoot(engine gnet.Engine) gnet.Action {
	logServer.gnetEngine = engine
	log.Printf("Log server started on %s", logServer.serverAddress)
	return gnet.None
}

// OnOpen is called when a new connection is opened (TCP only)
func (logServer *LogServer) OnOpen(connection gnet.Conn) (out []byte, action gnet.Action) {
	log.Printf("New connection from %s", connection.RemoteAddr().String())
	return nil, gnet.None
}

// OnClose is called when a connection is closed (TCP only)
func (logServer *LogServer) OnClose(connection gnet.Conn, connectionError error) (action gnet.Action) {
	if connectionError != nil {
		log.Printf("Connection closed from %s with error: %v", connection.RemoteAddr().String(), connectionError)
	}
	return gnet.None
}

// OnTraffic is called when data is received on a connection
func (logServer *LogServer) OnTraffic(connection gnet.Conn) gnet.Action {
	// Process all complete messages in the buffer
	for {
		// First, peek at the length prefix (4 bytes)
		lengthBytes, peekError := connection.Peek(messageLengthBytes)
		if peekError != nil || len(lengthBytes) < messageLengthBytes {
			// Not enough data for length prefix, wait for more data
			return gnet.None
		}

		// Parse the message length from the first 4 bytes (big-endian)
		messageLength := binary.BigEndian.Uint32(lengthBytes)

		// Calculate total frame size (length prefix + message body)
		totalFrameSize := messageLengthBytes + int(messageLength)

		// Peek at the complete message to check if we have all the data
		completeFrame, peekError := connection.Peek(totalFrameSize)
		if peekError != nil || len(completeFrame) < totalFrameSize {
			// Not enough data for complete message, wait for more data
			return gnet.None
		}

		// Now consume the data from the buffer since we have a complete message
		_, discardError := connection.Discard(totalFrameSize)
		if discardError != nil {
			log.Printf("Error discarding data: %v", discardError)
			return gnet.None
		}

		// Extract the JSON payload (skip the 4-byte length prefix)
		jsonPayload := make([]byte, messageLength)
		copy(jsonPayload, completeFrame[messageLengthBytes:totalFrameSize])

		rawLogMessage := &models.RawLog{
			JSONData: jsonPayload,
		}

		// Submit to worker pool with timeout - if timeout expires, log is dropped
		if !logServer.workerPool.Submit(rawLogMessage) {
			logServer.droppedLogCount++
			if logServer.droppedLogCount%1000 == 1 {
				log.Printf("Warning: dropping logs due to timeout (total dropped: %d)", logServer.droppedLogCount)
			}
		}
	}
}

// OnTick is called periodically (if tick is enabled)
func (logServer *LogServer) OnTick() (delay time.Duration, action gnet.Action) {
	// Log stats every 30 seconds
	workerStatistics := logServer.workerPool.Stats()
	var totalProcessedCount, totalErrorCount uint64
	for _, workerStat := range workerStatistics {
		totalProcessedCount += workerStat.ProcessedCount
		totalErrorCount += workerStat.ErrorCount
	}
	log.Printf("Stats - Processed: %d, Errors: %d, Dropped: %d, Queue: %d",
		totalProcessedCount, totalErrorCount, logServer.droppedLogCount, logServer.workerPool.ChannelLength())
	return 30 * time.Second, gnet.None
}

// Start starts the gnet server
func (logServer *LogServer) Start() error {
	log.Printf("Starting %s log server on %s", logServer.networkProtocol, logServer.serverAddress)
	return gnet.Run(logServer, logServer.serverAddress,
		gnet.WithMulticore(true),
		gnet.WithReusePort(true),
		gnet.WithTicker(true),
	)
}

// Stop stops the gnet server
func (logServer *LogServer) Stop() error {
	if logServer.gnetEngine.Validate() == nil {
		return logServer.gnetEngine.Stop(context.Background())
	}
	return nil
}

// Address returns the server address
func (logServer *LogServer) Address() string {
	return logServer.serverAddress
}

