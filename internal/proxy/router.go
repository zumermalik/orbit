package proxy

import (
	"fmt"
	"net/http"

	"github.com/zumermalik/orbit/internal/config"
	"github.com/zumermalik/orbit/internal/middleware"
)

// orbitRouter is our custom routing engine that bypasses Go's strict ServeMux
type orbitRouter struct {
	routes   map[string]http.Handler
	fallback http.Handler
}

// ServeHTTP intercepts every single request before Go can throw a 404
func (o *orbitRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. Try to find an exact match for the Host (e.g., api.orbit.local)
	if handler, exists := o.routes[r.Host]; exists {
		handler.ServeHTTP(w, r)
		return
	}

	// 2. If it's a weird GitHub Codespaces URL, aggressively route it to the fallback
	if o.fallback != nil {
		// Log this so we know the fallback caught it!
		fmt.Printf("⚠️ Unrecognized Host '%s'. Routing to default fallback.\n", r.Host)
		o.fallback.ServeHTTP(w, r)
		return
	}

	// 3. Only if everything is truly broken do we 404
	http.NotFound(w, r)
}

// NewRouter initializes our custom gateway router
func NewRouter(cfg *config.OrbitConfig) (http.Handler, error) {
	router := &orbitRouter{
		routes: make(map[string]http.Handler),
	}

	for host, service := range cfg.Services {
		// 1. Create the base proxy
		p, err := NewReverseProxy(service.Target)
		if err != nil {
			return nil, fmt.Errorf("failed to proxy target %s: %w", service.Target, err)
		}

		var handler http.Handler = p

		// 2. Apply Middlewares
		if service.Latency != "" {
			handler = middleware.WithLatency(handler, service.Latency)
		}
		if service.Auth != "" {
			handler = middleware.WithMockAuth(handler, service.Auth)
		}
		if service.CORS {
			handler = middleware.WithCORS(handler)
		}

		// 3. Register it in our custom map
		router.routes[host] = handler

		// 4. Set the very first service we process as the permanent Codespace fallback
		if router.fallback == nil {
			router.fallback = handler
		}
	}

	return router, nil
}