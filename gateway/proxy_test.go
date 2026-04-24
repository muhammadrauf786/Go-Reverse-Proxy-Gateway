package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGateway_Routing(t *testing.T) {
	// Create mock backend server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Backend Response: " + r.URL.Path))
	}))
	defer backend.Close()

	// Initialize Gateway
	g := NewGateway()
	err := g.AddRoute("/api/test", backend.URL)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	// Test 1: Valid route
	req, _ := http.NewRequest("GET", "/api/test/hello", nil)
	rr := httptest.NewRecorder()
	g.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %v", rr.Code)
	}
	
	// Backend path should be stripped of prefix
	expectedBody := "Backend Response: /hello"
	if rr.Body.String() != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, rr.Body.String())
	}

	// Test 2: Invalid route (404)
	req404, _ := http.NewRequest("GET", "/unknown/route", nil)
	rr404 := httptest.NewRecorder()
	g.ServeHTTP(rr404, req404)

	if rr404.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %v", rr404.Code)
	}
}
