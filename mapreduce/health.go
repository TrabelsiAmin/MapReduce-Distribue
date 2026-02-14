package mapreduce

import (
	"encoding/json"
	"net/http"
	"time"
)

// Note: Master struct should have startTime field defined as: startTime time.Time

// HealthCheckHandler handles health check requests
func (m *Master) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.mu.Lock()
	totalTasks := len(m.tasks)
	tasksDone := m.tasksDone
	workersActive := len(m.workers)
	m.mu.Unlock()

	response := map[string]interface{}{
		"status":           "healthy",
		"timestamp":        time.Now().Format(time.RFC3339),
		"workers_active":   workersActive,
		"tasks_total":      totalTasks,
		"tasks_completed":  tasksDone,
		"tasks_pending":    totalTasks - tasksDone,
		"progress_percent": (tasksDone * 100) / totalTasks,
		"system_uptime":    time.Since(m.startTime).String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	Infof("Health check requested")
}

// StatsHandler returns detailed job statistics
func (m *Master) StatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.mu.Lock()
	mapTasks := 0
	mapCompleted := 0
	reduceTasks := 0
	reduceCompleted := 0

	for _, task := range m.tasks {
		if task.Type == MapTask {
			mapTasks++
			if task.Status == "completed" {
				mapCompleted++
			}
		} else if task.Type == ReduceTask {
			reduceTasks++
			if task.Status == "completed" {
				reduceCompleted++
			}
		}
	}
	m.mu.Unlock()

	response := map[string]interface{}{
		"job_name":   m.jobName,
		"start_time": m.startTime.Format(time.RFC3339),
		"status":     m.getJobStatus(),
		"map_tasks": map[string]int{
			"total":     mapTasks,
			"completed": mapCompleted,
			"pending":   mapTasks - mapCompleted,
		},
		"reduce_tasks": map[string]int{
			"total":     reduceTasks,
			"completed": reduceCompleted,
			"pending":   reduceTasks - reduceCompleted,
		},
		"output_file": AnsName(m.jobName),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	Infof("Stats requested")
}

// TasksHandler returns current task status
func (m *Master) TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.mu.Lock()
	tasks := make([]map[string]interface{}, 0, len(m.tasks))
	for _, task := range m.tasks {
		taskInfo := map[string]interface{}{
			"id":        task.ID,
			"type":      string(task.Type),
			"status":    task.Status,
			"worker_id": task.WorkerID,
		}
		if !task.StartTime.IsZero() {
			taskInfo["duration_ms"] = time.Since(task.StartTime).Milliseconds()
		}
		tasks = append(tasks, taskInfo)
	}
	m.mu.Unlock()

	response := map[string]interface{}{
		"tasks":     tasks,
		"total":     len(tasks),
		"completed": m.tasksDone,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// WorkersHandler returns worker status
func (m *Master) WorkersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.mu.Lock()
	workers := make([]map[string]interface{}, 0, len(m.workers))
	for id, worker := range m.workers {
		workers = append(workers, map[string]interface{}{
			"id":      id,
			"status":  worker.Status,
			"address": worker.Address,
		})
	}
	m.mu.Unlock()

	response := map[string]interface{}{
		"workers": workers,
		"total":   len(workers),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	Infof("Workers info requested")
}

// getJobStatus returns the current job status
func (m *Master) getJobStatus() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.tasksDone == len(m.tasks) {
		return "completed"
	}
	return "running"
}

// RegisterHealthEndpoints registers all health check endpoints
func RegisterHealthEndpoints(m *Master, mux *http.ServeMux) {
	mux.HandleFunc("/health", m.HealthCheckHandler)
	mux.HandleFunc("/api/health", m.HealthCheckHandler)
	mux.HandleFunc("/api/stats", m.StatsHandler)
	mux.HandleFunc("/api/tasks", m.TasksHandler)
	mux.HandleFunc("/api/workers", m.WorkersHandler)
	Infof("Health check endpoints registered")
}

// HealthcheckMiddleware provides middleware for health checks
type HealthcheckMiddleware struct {
	master *Master
	next   http.Handler
}

// NewHealthcheckMiddleware creates a new health check middleware
func NewHealthcheckMiddleware(master *Master, next http.Handler) *HealthcheckMiddleware {
	return &HealthcheckMiddleware{
		master: master,
		next:   next,
	}
}

// ServeHTTP implements the http.Handler interface
func (h *HealthcheckMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Add health check headers
	w.Header().Set("X-Health-Status", "ok")
	w.Header().Set("X-Timestamp", time.Now().Format(time.RFC3339))

	// Call next handler
	h.next.ServeHTTP(w, r)
}

// LoggingMiddleware adds request logging
type LoggingMiddleware struct {
	next http.Handler
}

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(next http.Handler) *LoggingMiddleware {
	return &LoggingMiddleware{next: next}
}

// ServeHTTP implements the http.Handler interface
func (l *LoggingMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Create a wrapped response writer to capture status
	wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

	l.next.ServeHTTP(wrapped, r)

	duration := time.Since(start)
	Infof("HTTP %s %s -> %d (%v)", r.Method, r.RequestURI, wrapped.statusCode, duration)
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

// WriteHeader captures the status code
func (w *responseWriter) WriteHeader(code int) {
	if !w.written {
		w.statusCode = code
		w.written = true
		w.ResponseWriter.WriteHeader(code)
	}
}

// Write captures if anything was written
func (w *responseWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
