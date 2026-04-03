package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/zumermalik/orbit/internal/config"
	"github.com/zumermalik/orbit/internal/proxy"
)

func main() {
	// 1. Define our CLI flags
	portFlag := flag.String("port", "9000", "Port to run the Orbit gateway on")
	targetFlag := flag.String("target", "", "Quickly proxy to a target (e.g., http://localhost:8080) bypassing orbit.yaml")
	corsFlag := flag.Bool("cors", true, "Enable permissive CORS (only applies when using --target)")

	flag.Parse()

	// 2. Declare our variables at the top so they exist everywhere
	var router http.Handler
	var cfg *config.OrbitConfig 
	var err error

	// 3. Determine operating mode
	if *targetFlag != "" {
		// MODE A: CLI Override Mode
		fmt.Println("⚡ Running in CLI Override Mode")
		
		cfg = &config.OrbitConfig{
			Services: map[string]config.Service{
				fmt.Sprintf("localhost:%s", *portFlag): {
					Target: *targetFlag,
					CORS:   *corsFlag,
				},
			},
		}
		
		router, err = proxy.NewRouter(cfg)
		if err != nil {
			log.Fatalf("❌ Failed to initialize CLI router: %v", err)
		}
		
		fmt.Printf("🔀 Quick Route: http://localhost:%s -> %s (CORS: %v)\n", *portFlag, *targetFlag, *corsFlag)

	} else {
		// MODE B: Standard YAML Mode
		cfg, err = config.LoadConfig("orbit.yaml")
		if err != nil {
			if os.IsNotExist(err) {
				// MODE C: Auto-Discovery Fallback
				fmt.Println("⚠️ orbit.yaml not found. Attempting Auto-Discovery...")
				cfg, err = config.AutoDiscover()
				
				if err != nil {
					fmt.Printf("❌ Auto-Discovery failed: %v\n", err)
					fmt.Println("💡 Try running with flags: go run ./cmd/orbit/main.go --target http://localhost:8080")
					os.Exit(1)
				}
			} else {
				log.Fatalf("❌ Failed to parse config: %v", err)
			}
		}

		router, err = proxy.NewRouter(cfg)
		if err != nil {
			log.Fatalf("❌ Failed to initialize router: %v", err)
		}

		fmt.Println("🔀 Active Routes:")
		for host, svc := range cfg.Services {
			fmt.Printf("   - http://%s -> %s\n", host, svc.Target)
		}
	}

	// 4. Start the server
	fmt.Printf("🚀 Orbit Gateway starting on http://localhost:%s\n", *portFlag)
	if err := http.ListenAndServe(":"+*portFlag, router); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}