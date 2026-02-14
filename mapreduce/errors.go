package mapreduce

import "fmt"

// Error represents a custom error for MapReduce operations
type MapReduceError struct {
	Code    string
	Message string
	Cause   error
}

// NewError creates a new MapReduceError
func NewError(message string, args ...interface{}) *MapReduceError {
	return &MapReduceError{
		Code:    "MR_ERROR",
		Message: fmt.Sprintf(message, args...),
	}
}

// NewErrorWithCause creates a new MapReduceError with a cause
func NewErrorWithCause(code string, message string, cause error) *MapReduceError {
	return &MapReduceError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

func (e *MapReduceError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// WrapError wraps an error with a custom message
func WrapError(code, message string, err error) *MapReduceError {
	if err == nil {
		return nil
	}
	return NewErrorWithCause(code, message, err)
}

// Common error codes
const (
	ErrCodeTaskNotFound   = "TASK_NOT_FOUND"
	ErrCodeWorkerNotFound = "WORKER_NOT_FOUND"
	ErrCodeFileIO         = "FILE_IO_ERROR"
	ErrCodeJSON           = "JSON_ERROR"
	ErrCodeRPC            = "RPC_ERROR"
	ErrCodeTimeout        = "TIMEOUT_ERROR"
	ErrCodeInvalidConfig  = "INVALID_CONFIG"
	ErrCodeMapFailed      = "MAP_FAILED"
	ErrCodeReduceFailed   = "REDUCE_FAILED"
)

// TaskError represents an error in a task
type TaskError struct {
	TaskID string
	Type   string
	Cause  error
}

func (e *TaskError) Error() string {
	return fmt.Sprintf("Task[%s:%s] failed: %v", e.TaskID, e.Type, e.Cause)
}

// WorkerError represents an error related to a worker
type WorkerError struct {
	WorkerID string
	Message  string
	Cause    error
}

func (e *WorkerError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("Worker[%s] error: %s (%v)", e.WorkerID, e.Message, e.Cause)
	}
	return fmt.Sprintf("Worker[%s] error: %s", e.WorkerID, e.Message)
}
