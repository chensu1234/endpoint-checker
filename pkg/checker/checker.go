// Package checker performs HTTP endpoint health checks.
package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/chensu1234/endpoint-checker/pkg/config"
)

// Result holds the outcome of a single endpoint check.
type Result struct {
	EndpointName   string
	URL            string
	Method         string
	StatusCode     int
	ResponseTime   time.Duration // in milliseconds
	OK             bool
	ErrorMsg       string
	Timestamp      time.Time
	FailureReason  string // e.g. "status_mismatch", "timeout", "network_error"
}

// Checker manages the periodic health check loop.
type Checker struct {
	config *config.Config
	client *http.Client
	// Track previous state to detect changes
	prevStates map[string]bool
}

// New creates a new Checker with the given configuration.
func New(cfg *config.Config) *Checker {
	return &Checker{
		config:    cfg,
		client:    &http.Client{Timeout: time.Duration(cfg.GlobalTimeout) * time.Second},
		prevStates: make(map[string]bool),
	}
}

// CheckEndpoint performs a single health check for one endpoint.
func (c *Checker) CheckEndpoint(ep config.Endpoint) Result {
	start := time.Now()
	url := ep.URL

	var reqBody io.Reader = nil
	if ep.Body != "" {
		reqBody = strings.NewReader(ep.Body)
	}

	req, err := http.NewRequest(ep.Method, url, reqBody)
	if err != nil {
		return Result{
			EndpointName:  ep.Name,
			URL:           url,
			Method:        ep.Method,
			OK:            false,
			ErrorMsg:      err.Error(),
			FailureReason: "request_error",
			Timestamp:     start,
		}
	}

	// Set headers
	for k, v := range ep.Headers {
		req.Header.Set(k, v)
	}
	// Default accept header
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json, text/plain, */*")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ep.Timeout)*time.Second)
	defer cancel()

	resp, err := c.client.Do(req.WithContext(ctx))
	elapsed := time.Since(start)

	if err != nil {
		reason := "network_error"
		if strings.Contains(err.Error(), "timeout") {
			reason = "timeout"
		}
		return Result{
			EndpointName:  ep.Name,
			URL:           url,
			Method:        ep.Method,
			ResponseTime: elapsed,
			OK:            false,
			ErrorMsg:      err.Error(),
			FailureReason: reason,
			Timestamp:     start,
		}
	}
	defer resp.Body.Close()

	// Read response body (limit to 1MB)
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	// Check status code
	if resp.StatusCode != ep.ExpectedStatus {
		return Result{
			EndpointName:  ep.Name,
			URL:           url,
			Method:        ep.Method,
			StatusCode:    resp.StatusCode,
			ResponseTime:  elapsed,
			OK:            false,
			ErrorMsg:      fmt.Sprintf("expected status %d, got %d", ep.ExpectedStatus, resp.StatusCode),
			FailureReason: "status_mismatch",
			Timestamp:     start,
		}
	}

	// Try to parse as JSON for validation
	var jsonBody interface{}
	if json.Valid(bodyBytes) {
		_ = json.Unmarshal(bodyBytes, &jsonBody) // ignore error; just check it's valid JSON
	}

	return Result{
		EndpointName: ep.Name,
		URL:           url,
		Method:        ep.Method,
		StatusCode:    resp.StatusCode,
		ResponseTime:  elapsed,
		OK:            true,
		ErrorMsg:      "",
		FailureReason: "",
		Timestamp:     start,
	}
}

// CheckAll runs health checks for all configured endpoints.
func (c *Checker) CheckAll() []Result {
	results := make([]Result, 0, len(c.config.Endpoints))
	for _, ep := range c.config.Endpoints {
		results = append(results, c.CheckEndpoint(ep))
	}
	return results
}

// HasStateChanged returns true if the health state of an endpoint changed
// compared to the previous check.
func (c *Checker) HasStateChanged(name string, ok bool) bool {
	prev, exists := c.prevStates[name]
	c.prevStates[name] = ok
	if !exists {
		return false // First check, no previous state
	}
	return prev != ok
}

// FormatResult returns a human-readable summary of a check result.
func FormatResult(r Result) string {
	status := "✅ UP"
	if !r.OK {
		status = fmt.Sprintf("❌ DOWN (%s)", r.FailureReason)
	}
	return fmt.Sprintf("[%s] %s | %s %s | %dms | %s",
		r.Timestamp.Format("15:04:05"),
		r.EndpointName,
		r.Method,
		r.URL,
		r.ResponseTime.Milliseconds(),
		status,
	)
}

// ToJSON converts a result to a JSON string.
func ResultToJSON(r []Result) string {
	b, _ := json.MarshalIndent(r, "", "  ")
	return string(b)
}
