package middleware

import (
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// LogEntry represents structured log format
type LogEntry struct {
	Level      string `json:"level"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	DurationMs int64  `json:"duration_ms"`
	Time       string `json:"time"`
}

// Logger logs requests in structured JSON format
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		// Call next handler
		next.ServeHTTP(w, r)

		duration := time.Since(start).Milliseconds()

		logEntry := LogEntry{
			Level:      "INFO",
			Method:     r.Method,
			Path:       r.URL.Path,
			DurationMs: duration,
			Time:       time.Now().Format(time.RFC3339),
		}

		// Print JSON log to console
		json.NewEncoder(os.Stdout).Encode(logEntry)
	})
}
