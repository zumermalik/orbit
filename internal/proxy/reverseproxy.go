package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// NewReverseProxy creates a new proxy that routes to the target URL
func NewReverseProxy(target string) (*httputil.ReverseProxy, error) {
	parsedURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	// Create the standard library reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(parsedURL)

	// Here is where we intercept the response to modify headers later (e.g., CORS)
	proxy.ModifyResponse = func(resp *http.Response) error {
		// Example: Injecting a global header for all proxied requests
		resp.Header.Set("X-Proxied-By", "Orbit")
		return nil
	}

	return proxy, nil
}