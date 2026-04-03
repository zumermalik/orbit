# orbit

Local microservice development requires deterministic routing and minimal configuration overhead. 

Managing CORS, authentication headers, and multi-port routing across disparate local services introduces unnecessary friction and configuration drift. `orbit` is a zero-configuration, local reverse proxy that unifies local services into a single, predictable development environment.

Standard local topologies rely on brittle `/etc/hosts` modifications, complex Docker Compose networks, or manual CORS overrides embedded directly in application code. `orbit` bypasses these systemic issues entirely. It intercepts HTTP traffic at the application layer, dynamically injecting permissive CORS policies, simulating network degradation, and mocking multi-tenant authentication states without requiring upstream code modifications.

There are no heavy container runtimes or complex DNS configurations to manage. It eliminates the context-switching cost associated with debugging local network communication.

Designed for open-source multi-tenant architectures and SaaS environments where rapid iteration and reliable cross-service communication are critical constraints.

## Architecture

A lightweight, concurrent proxy engine designed for immediate local execution.
* **The Engine:** Go 1.25+ (`net/http`, custom `ServeHTTP` router bypass)
* **The Configuration:** YAML (`gopkg.in/yaml.v3`)
* **The Target:** Local Environment (Codespaces, frontend SPAs, backend microservices)

## Development

This is a self-contained binary built for speed and concurrency. It requires a modern Go toolchain to compile.

*Ensure you have Go 1.25 or higher installed on your system or within your Codespace.*

### 1. Build the Binary
```bash
go build -o orbit ./cmd/orbit/main.go
```

### 2. Run the Gateway
```bash
./orbit
```


## Installation

Install the `orbit` binary globally using the Go toolchain:

```bash
go install github.com/zumermalik/orbit/cmd/orbit@latest
```

*Note: Ensure your `GOPATH/bin` is included in your system `PATH` to execute the binary from any directory.*

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

## Usage

Orbit can be invoked directly from any project directory. It follows a specific priority logic for configuration: **CLI Flags > `orbit.yaml` > Auto-Discovery.**

### 1. Auto-Discovery (Zero-Config)
If no flags are passed and no config file exists, Orbit scans common ports (3000, 8080, 5173, etc.) and builds a routing table automatically:
```bash
orbit
```

### 2. Manual Target Override
Quickly proxy a single service without a configuration file:
```bash
orbit --target http://localhost:8080 --port 9000
```

### 3. Declarative Configuration
Create an `orbit.yaml` in your root directory for complex multi-service routing:
```bash
orbit
```