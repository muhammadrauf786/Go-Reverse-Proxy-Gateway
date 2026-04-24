package gateway

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// Gateway represents an API Gateway routing requests to backends.
type Gateway struct {
	routes map[string]*httputil.ReverseProxy
}

// NewGateway creates a new instance of the Gateway.
func NewGateway() *Gateway {
	return &Gateway{
		routes: make(map[string]*httputil.ReverseProxy),
	}
}

// AddRoute maps a path prefix to a backend URL.
// Example: AddRoute("/api/v1/openai", "https://api.openai.com")
func (g *Gateway) AddRoute(pathPrefix string, targetURL string) error {
	target, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("invalid target URL: %w", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	// Modify the Director to rewrite the path if needed
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		// Optionally strip the prefix when routing to the backend
		// e.g., /api/v1/openai/chat -> /chat
		req.URL.Path = strings.TrimPrefix(req.URL.Path, pathPrefix)
		if req.URL.Path == "" || req.URL.Path[0] != '/' {
			req.URL.Path = "/" + req.URL.Path
		}
		
		// Important for some backends (like AWS/OpenAI) to match host header
		req.Host = target.Host
	}

	g.routes[pathPrefix] = proxy
	return nil
}

// ServeHTTP implements the http.Handler interface for the Gateway.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for prefix, proxy := range g.routes {
		if strings.HasPrefix(r.URL.Path, prefix) {
			proxy.ServeHTTP(w, r)
			return
		}
	}
	// No route matched
	http.Error(w, "Not Found", http.StatusNotFound)
}
