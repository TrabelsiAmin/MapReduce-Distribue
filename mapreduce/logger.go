package mapreduce

import (
	"fmt"
	"log"
	"os"
	"time"
)

// LogLevel defines the severity level of logs
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var (
	// CurrentLogLevel controls which messages are logged
	CurrentLogLevel LogLevel = DEBUG

	logLevelNames = map[LogLevel]string{
		DEBUG: "DEBUG",
		INFO:  "INFO",
		WARN:  "WARN",
		ERROR: "ERROR",
		FATAL: "FATAL",
	}

	// logger is the internal logger
	logger *log.Logger
)

func init() {
	// Initialize logger to stderr with timestamp
	logger = log.New(os.Stderr, "", log.LstdFlags)
}

// SetLogLevel sets the minimum log level to display
func SetLogLevel(level LogLevel) {
	CurrentLogLevel = level
}

// Log logs a message with the given level
func Log(level LogLevel, format string, args ...interface{}) {
	if level < CurrentLogLevel {
		return
	}

	levelName := logLevelNames[level]
	timestamp := time.Now().Format("15:04:05.000")
	message := fmt.Sprintf(format, args...)

	logLine := fmt.Sprintf("[%s] %s | %s", timestamp, levelName, message)
	logger.Println(logLine)

	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs a debug message
func Debugf(format string, args ...interface{}) {
	Log(DEBUG, format, args...)
}

// Info logs an info message
func Infof(format string, args ...interface{}) {
	Log(INFO, format, args...)
}

// Warn logs a warning message
func Warnf(format string, args ...interface{}) {
	Log(WARN, format, args...)
}

// Error logs an error message
func Errorf(format string, args ...interface{}) {
	Log(ERROR, format, args...)
}

// Fatal logs a fatal message and exits
func Fatalf(format string, args ...interface{}) {
	Log(FATAL, format, args...)
}

// LogTask logs a task-related event
func LogTask(taskID, taskType, status, workerID string) {
	Infof("Task[%s:%s] -> %s (Worker: %s)", taskID, taskType, status, workerID)
}

// LogWorker logs a worker-related event
func LogWorker(workerID, status, message string) {
	Infof("Worker[%s] -> %s: %s", workerID, status, message)
}

// LogPerformance logs performance metrics
func LogPerformance(operation string, duration time.Duration, itemsProcessed int) {
	throughput := float64(itemsProcessed) / duration.Seconds()
	Infof("Performance[%s] | Duration: %v | Items: %d | Throughput: %.2f items/sec",
		operation, duration, itemsProcessed, throughput)
}
