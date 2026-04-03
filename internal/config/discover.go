package config

import (
	"fmt"
	"net"
	"time"
)

// Common dev ports to scan (React, Vite, Python, Go, Node, etc.)
var commonPorts = []string{"3000", "4000", "5173", "8000", "8080"}

// AutoDiscover scans local ports and builds a config on the fly
func AutoDiscover() (*OrbitConfig, error) {
	fmt.Println("🔍 Auto-Discovery: Scanning for running local services...")
	
	cfg := &OrbitConfig{
		Services: make(map[string]Service),
	}

	for _, port := range commonPorts {
		target := fmt.Sprintf("127.0.0.1:%s", port)
		
		// Ping the port with a short 500ms timeout
		conn, err := net.DialTimeout("tcp", target, 500*time.Millisecond)
		if err == nil {
			conn.Close() // It's open! Close the test connection.
			
			// Create an auto-generated route for this discovered service
			host := fmt.Sprintf("service-%s.orbit.local", port)
			cfg.Services[host] = Service{
				Target: fmt.Sprintf("http://localhost:%s", port),
				CORS:   true, // Auto-enable CORS for discovered services
			}
			fmt.Printf("   ✅ Found active service on port %s -> Mapped to %s\n", port, host)
		}
	}

	if len(cfg.Services) == 0 {
		return nil, fmt.Errorf("no local services found on common ports")
	}

	return cfg, nil
}