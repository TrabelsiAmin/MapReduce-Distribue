package main

import (
	"flag"
	"fmt"
	"net/http"
	"strings"
	"v_enonce/mapreduce"
)

// fonction main pour le programme master
func main() {
	jobName := flag.String("job", "testjob", "Job name")
	files := flag.String("files", "", "Comma-separated input files")
	nReduce := flag.Int("nreduce", 2, "Number of reduce tasks")
	flag.Parse()

	// Initialize logger with configured level
	logger := mapreduce.NewLogger()
	defer logger.Sync()

	// Load configuration from environment
	config := mapreduce.LoadFromEnvironment()
	if err := config.Validate(); err != nil {
		logger.Errorf("Invalid configuration: %v", err)
		return
	}

	logger.Infof("Master initialized with config: port=%d, timeout=%d", config.MasterPort, config.HeartbeatTimeout)

	if *files == "" {
		logger.Errorf("No input files provided")
		return
	}

	fileList := strings.Split(*files, ",")
	logger.Infof("Processing files: %v with %d reduce tasks", fileList, *nReduce)

	// Start the master
	master := mapreduce.NewMaster(*jobName, fileList, *nReduce)

	// Register health check endpoints
	mux := http.NewServeMux()
	mapreduce.RegisterHealthEndpoints(mux)

	// Start HTTP server in goroutine for monitoring
	go func() {
		healthAddr := fmt.Sprintf(":%d", config.MasterPort+1000) // Use offset port for health checks
		logger.Infof("Health check server starting on %s", healthAddr)
		if err := http.ListenAndServe(healthAddr, mux); err != nil {
			logger.Errorf("Health check server error: %v", err)
		}
	}()

	logger.Infof("Starting master job: %s", *jobName)
	master.Run()
	logger.Infof("Master job completed: %s", *jobName)
}
