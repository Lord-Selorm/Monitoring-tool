package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"urlmonitor/monitor"
)

func main() {
	// Parse command line flags
	configFile := flag.String("config", "config.yaml", "Path to configuration file")
	interval := flag.Duration("interval", 30*time.Second, "Monitoring interval")
	flag.Parse()

	// Load configuration
	config, err := monitor.LoadConfig(*configFile)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Initialize monitor
	monitor := monitor.NewMonitor(config, *interval)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start monitoring
	monitor.Start()

	// Wait for termination signal
	<-sigChan
	monitor.Stop()
	fmt.Println("\nShutting down monitor...")
}
