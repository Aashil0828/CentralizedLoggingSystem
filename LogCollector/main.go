package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"CentralizedLoggingSystem/config"
	"CentralizedLoggingSystem/router"
	"CentralizedLoggingSystem/workerpool"
)

func main() {
	// Parse command line flags
	configFilePath := flag.String("config", "config.json", "Path to configuration file")
	flag.Parse()

	// Load configuration
	configuration, loadError := config.Load(*configFilePath)
	if loadError != nil {
		log.Fatalf("Failed to load configuration: %v", loadError)
	}

	log.Printf("Configuration loaded successfully")
	log.Printf("  Workers: %d", configuration.WorkerCount)
	log.Printf("  Buffer Size: %d", configuration.ChannelBufferSize)
	log.Printf("  Submit Timeout: %d ms", configuration.SubmitTimeoutMs)
	log.Printf("  Batch Size: %d", configuration.BatchSize)
	log.Printf("  Batch Flush Timeout: %d ms", configuration.BatchFlushTimeoutMs)
	log.Printf("  TCP Port: %d", configuration.TCPPort)
	log.Printf("  UDP Port: %d", configuration.UDPPort)
	log.Printf("  Central Logging URL: %s", configuration.CentralLoggingURL)
	log.Printf("  Forward Timeout: %d ms", configuration.ForwardTimeout)
	log.Printf("  Blacklisted Usernames: %v", configuration.BlacklistedUsernames)
	log.Printf("  Blacklisted IPs: %v", configuration.BlacklistedIPs)

	// Create worker pool
	logWorkerPool, poolCreationError := workerpool.NewPool(configuration)
	if poolCreationError != nil {
		log.Fatalf("Failed to create worker pool: %v", poolCreationError)
	}

	// Start worker pool
	logWorkerPool.Start()

	// Create and start TCP server if configured
	var tcpLogServer *router.LogServer
	if configuration.TCPPort > 0 {
		tcpLogServer = router.NewLogServer(logWorkerPool, "tcp", configuration.BindAddress, configuration.TCPPort)
		go func() {
			if serverError := tcpLogServer.Start(); serverError != nil {
				log.Printf("TCP server error: %v", serverError)
			}
		}()
	}

	// Create and start UDP server if configured
	var udpLogServer *router.LogServer
	if configuration.UDPPort > 0 {
		udpLogServer = router.NewLogServer(logWorkerPool, "udp", configuration.BindAddress, configuration.UDPPort)
		go func() {
			if serverError := udpLogServer.Start(); serverError != nil {
				log.Printf("UDP server error: %v", serverError)
			}
		}()
	}

	log.Println("Log collector service started")

	// Wait for shutdown signal
	shutdownSignalChannel := make(chan os.Signal, 1)
	signal.Notify(shutdownSignalChannel, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignalChannel

	log.Println("Shutting down...")

	// Graceful shutdown
	if tcpLogServer != nil {
		if stopError := tcpLogServer.Stop(); stopError != nil {
			log.Printf("Error stopping TCP server: %v", stopError)
		}
	}
	if udpLogServer != nil {
		if stopError := udpLogServer.Stop(); stopError != nil {
			log.Printf("Error stopping UDP server: %v", stopError)
		}
	}

	logWorkerPool.Stop()

	log.Println("Log collector service stopped")
}