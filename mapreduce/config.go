package mapreduce

import (
	"os"
	"strconv"
	"time"
)

// Config holds the configuration for the MapReduce system
type Config struct {
	// Master settings
	MasterPort       int
	MasterAddress    string
	HeartbeatTimeout time.Duration
	TaskTimeout      time.Duration
	MaxRetries       int

	// Worker settings
	WorkerID           string
	MaxConcurrentTasks int

	// Job settings
	MaxMapTasks    int
	MaxReduceTasks int

	// Logging
	LogLevel    string
	EnableDebug bool

	// Web Dashboard
	DashboardPort   int
	EnableDashboard bool
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		MasterPort:         1234,
		MasterAddress:      "localhost:1234",
		HeartbeatTimeout:   30 * time.Second,
		TaskTimeout:        5 * time.Minute,
		MaxRetries:         3,
		WorkerID:           "worker-" + GenerateID(),
		MaxConcurrentTasks: 4,
		MaxMapTasks:        100,
		MaxReduceTasks:     10,
		LogLevel:           "INFO",
		EnableDebug:        false,
		DashboardPort:      8080,
		EnableDashboard:    true,
	}
}

// LoadFromEnvironment loads configuration from environment variables
func LoadFromEnvironment() *Config {
	cfg := DefaultConfig()

	// Master
	if port := os.Getenv("MASTER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.MasterPort = p
		}
	}
	if addr := os.Getenv("MASTER_ADDR"); addr != "" {
		cfg.MasterAddress = addr
	}

	// Worker
	if id := os.Getenv("WORKER_ID"); id != "" {
		cfg.WorkerID = id
	}
	if tasks := os.Getenv("MAX_CONCURRENT_TASKS"); tasks != "" {
		if t, err := strconv.Atoi(tasks); err == nil {
			cfg.MaxConcurrentTasks = t
		}
	}

	// Logging
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		cfg.LogLevel = level
	}
	if debug := os.Getenv("DEBUG"); debug == "true" {
		cfg.EnableDebug = true
	}

	// Dashboard
	if port := os.Getenv("DASHBOARD_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.DashboardPort = p
		}
	}
	if dashboard := os.Getenv("ENABLE_DASHBOARD"); dashboard == "false" {
		cfg.EnableDashboard = false
	}

	return cfg
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.MasterPort < 1 || c.MasterPort > 65535 {
		return NewError("Invalid master port: %d", c.MasterPort)
	}
	if c.DashboardPort < 1 || c.DashboardPort > 65535 {
		return NewError("Invalid dashboard port: %d", c.DashboardPort)
	}
	if c.MaxConcurrentTasks < 1 {
		return NewError("MaxConcurrentTasks must be at least 1")
	}
	if c.MaxRetries < 1 {
		return NewError("MaxRetries must be at least 1")
	}
	return nil
}
