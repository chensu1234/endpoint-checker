package checker

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/chensu1234/endpoint-checker/internal/config"
)

// Result holds the outcome of a health check
type Result struct {
	Endpoint     string        // Endpoint name
	URL          string        // Requested URL
	Status       string        // "up", "down", "timeout", "error"
	StatusCode   int           // HTTP status code received
	Latency      time.Duration // Time taken for the request
	LatencyMs    int64         // Latency in milliseconds
	ErrorMessage string        // Error description if failed
	Timestamp    time.Time     // When the check was performed
}

// Checker performs HTTP health checks on configured endpoints
type Checker struct {
	client *http.Client // Reusable HTTP client
}

// NewChecker creates a new health checker with configured timeouts
func NewChecker() *Checker {
	return &Checker{
		client: &http.Client{
			Timeout: 30 * time.Second, // Global client timeout (individual endpoint timeouts are enforced per-request)
		},
	}
}

// Check performs a single health check on the given endpoint configuration
func (c *Checker) Check(ctx context.Context, ep config.EndpointConfig) Result {
	start := time.Now()
	result := Result{
		Endpoint:  ep.Name,
		URL:       ep.URL,
		Timestamp: start,
	}

	// Create HTTP request with context for timeout control
	req, err := http.NewRequestWithContext(ctx, ep.Method, ep.URL, nil)
	if err != nil {
		result.Status = "error"
		result.ErrorMessage = fmt.Sprintf("failed to create request: %v", err)
		return result
	}

	// Apply custom headers
	for key, value := range ep.Headers {
		req.Header.Set(key, value)
	}

	// Perform the HTTP request
	resp, err := c.client.Do(req)
	if err != nil {
		// Check if this was a timeout
		if ctx.Err() == context.DeadlineExceeded {
			result.Status = "timeout"
			result.ErrorMessage = fmt.Sprintf("request timed out after %v", ep.GetTimeout())
		} else {
			result.Status = "error"
			result.ErrorMessage = fmt.Sprintf("request failed: %v", err)
		}
		return result
	}
	defer resp.Body.Close()

	// Calculate latency
	result.Latency = time.Since(start)
	result.LatencyMs = result.Latency.Milliseconds()
	result.StatusCode = resp.StatusCode

	// Determine if the endpoint is up based on status code
	if resp.StatusCode == ep.ExpectedStatus {
		result.Status = "up"
	} else {
		result.Status = "down"
		result.ErrorMessage = fmt.Sprintf("expected status %d, got %d", ep.ExpectedStatus, resp.StatusCode)
	}

	return result
}

// CheckAll performs health checks on all provided endpoints in parallel using goroutines
// Returns a slice of results, one per endpoint
func (c *Checker) CheckAll(ctx context.Context, endpoints []config.EndpointConfig) []Result {
	results := make([]Result, len(endpoints))

	// Use a semaphore to limit concurrent checks (max 10 at a time)
	sem := make(chan struct{}, 10)

	for i, ep := range endpoints {
		sem <- struct{}{} // Acquire semaphore
		go func(idx int, endpoint config.EndpointConfig) {
			defer func() { <-sem }() // Release semaphore when done
			results[idx] = c.Check(ctx, endpoint)
		}(i, ep)
	}

	// Wait for all goroutines to complete by draining the semaphore
	for i := 0; i < cap(sem); i++ {
		sem <- struct{}{}
	}

	return results
}
