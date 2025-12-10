package main

import (
	"LogServer/internal/config"
	"LogServer/internal/linux"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Parse command-line flags
	configFilePath := flag.String("config", "configs/linux-client-config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	fmt.Println("Loading configuration from:", *configFilePath)
	configuration, err := config.LoadConfiguration(*configFilePath)
	if err != nil {
		fmt.Printf("Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Validate service type
	if configuration.Service.Type != "linux" {
		fmt.Printf("Error: Configuration file is for '%s' service, expected 'linux'\n", configuration.Service.Type)
		os.Exit(1)
	}

	// Display configuration
	fmt.Println("=== Linux Log Client Configuration ===")
	fmt.Printf("Hostname: %s\n", configuration.Service.Hostname)
	fmt.Printf("TCP Server: %s\n", configuration.GetFullTCPAddress())
	fmt.Println("======================================")

	// Create and start the Linux client
	client := linux.NewClient(configuration.Service.Hostname, configuration.GetFullTCPAddress())
	
	err = client.Start()
	if err != nil {
		fmt.Printf("Error starting client: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Linux Log Client started successfully. Press Ctrl+C to stop.")

	// Wait for interrupt signal to gracefully shutdown
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	<-signalChannel

	fmt.Println("\nShutting down Linux Log Client...")
	client.Stop()
	fmt.Println("Linux Log Client stopped successfully.")
}

