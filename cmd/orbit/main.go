package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/zumermalik/orbit/internal/config"
	"github.com/zumermalik/orbit/internal/proxy"
)

func main() {
	orbitPort := "9000"

	// 1. Load the configuration
	cfg, err := config.LoadConfig("orbit.yaml")
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("⚠️ orbit.yaml not found. (Did you rename orbit.example.yaml?)")
			cfg, _ = config.AutoDiscover()
		} else {
			log.Fatalf("❌ Failed to parse config: %v", err)
		}
	}

	// 2. Initialize the Router with our config
	router, err := proxy.NewRouter(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to initialize router: %v", err)
	}

	// 3. Print startup banner
	fmt.Printf("🚀 Orbit Gateway starting on http://localhost:%s\n", orbitPort)
	fmt.Println("🔀 Active Routes:")
	for host, svc := range cfg.Services {
		fmt.Printf("   - http://%s -> %s\n", host, svc.Target)
	}

	// 4. Start the server
	if err := http.ListenAndServe(":"+orbitPort, router); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}