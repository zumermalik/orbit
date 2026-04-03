package middleware

import "net/http"

// WithMockAuth injects dummy JWTs or specific headers for tenant testing
func WithMockAuth(next http.Handler, authType string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if authType == "mock-jwt" && r.Header.Get("Authorization") == "" {
			// Inject a dummy token
			r.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.mock-token")
			
			// Inject standard gateway headers
			r.Header.Set("X-User-Id", "orbit-local-dev-123")
			r.Header.Set("X-Tenant-Id", "tenant-alpha")
		}
		
		next.ServeHTTP(w, r)
	})
}