package main

import (
	"flag"
	"v_enonce/mapreduce"
)

// fonction main pour le programme worker
func main() {
	masterAddr := flag.String("master", "localhost:1234", "Master RPC address")
	id := flag.String("id", "", "Worker ID")
	flag.Parse()

	// Initialize logger
	logger := mapreduce.NewLogger()
	defer logger.Sync()

	// Load configuration from environment
	config := mapreduce.LoadFromEnvironment()
	config.WorkerID = *id
	if err := config.Validate(); err != nil {
		logger.Errorf("Invalid configuration: %v", err)
		return
	}

	if *id == "" {
		logger.Errorf("Worker ID not provided")
		return
	}

	logger.Infof("Worker %s connecting to master at %s", *id, *masterAddr)
	logger.Infof("Worker configuration: max_tasks=%d, heartbeat_timeout=%d", config.MaxConcurrentTasks, config.HeartbeatTimeout)

	worker := mapreduce.NewWorker(*id, *masterAddr)
	logger.Infof("Worker %s started", *id)
	worker.Run()
	logger.Infof("Worker %s stopped", *id)
}
