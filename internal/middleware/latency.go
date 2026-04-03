package middleware

import (
	"net/http"
	"time"
)

// WithLatency simulates network delays to test frontend resilience
func WithLatency(next http.Handler, delayStr string) http.Handler {
	// Parse the string (e.g. "200ms", "1s") into a duration
	delay, err := time.ParseDuration(delayStr)
	if err != nil {
		delay = 0 // Fallback to 0 if they type it wrong
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if delay > 0 {
			time.Sleep(delay) // Block this specific goroutine
		}
		next.ServeHTTP(w, r)
	})
}