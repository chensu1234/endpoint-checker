package store

import (
	"sync"
	"time"

	"github.com/chensu1234/endpoint-checker/internal/checker"
)

// Store holds recent check results in memory
type Store struct {
	mu      sync.RWMutex
	results map[string][]checker.Result // results by endpoint name
	limit   int                          // max results per endpoint
}

// NewStore creates a new in-memory result store
func NewStore(limit int) *Store {
	if limit <= 0 {
		limit = 100 // Default to keeping last 100 results per endpoint
	}
	return &Store{
		results: make(map[string][]checker.Result),
		limit:   limit,
	}
}

// Add stores a new check result, maintaining the configured limit
func (s *Store) Add(r checker.Result) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Initialize slice if this is the first result for this endpoint
	if _, exists := s.results[r.Endpoint]; !exists {
		s.results[r.Endpoint] = []checker.Result{}
	}

	// Append the new result
	s.results[r.Endpoint] = append(s.results[r.Endpoint], r)

	// Trim to maintain the result limit (keep most recent)
	if len(s.results[r.Endpoint]) > s.limit {
		s.results[r.Endpoint] = s.results[r.Endpoint][len(s.results[r.Endpoint])-s.limit:]
	}
}

// AddBatch stores multiple check results at once
func (s *Store) AddBatch(results []checker.Result) {
	for _, r := range results {
		s.Add(r)
	}
}

// Get retrieves the most recent N results for an endpoint
func (s *Store) Get(endpoint string, n int) []checker.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if n <= 0 {
		n = s.limit
	}

	results := s.results[endpoint]
	if len(results) == 0 {
		return []checker.Result{}
	}

	// Return the last n results
	start := len(results) - n
	if start < 0 {
		start = 0
	}
	return results[start:]
}

// GetAll returns all stored results grouped by endpoint
func (s *Store) GetAll() map[string][]checker.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Create a deep copy to avoid race conditions with callers
	copy := make(map[string][]checker.Result)
	for k, v := range s.results {
		copy[k] = v
	}
	return copy
}

// Stats returns summary statistics across all endpoints
func (s *Store) Stats() map[string]Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make(map[string]Stats)
	for name, results := range s.results {
		s := Stats{
			Total:   len(results),
			UpCount: 0,
			DownCount: 0,
		}
		for _, r := range results {
			if r.Status == "up" {
				s.UpCount++
			} else {
				s.DownCount++
			}
		}
		stats[name] = s
	}
	return stats
}

// Stats holds aggregate statistics for an endpoint
type Stats struct {
	Total      int     // Total number of checks
	UpCount    int     // Number of successful checks
	DownCount  int     // Number of failed checks
	AvgLatency int64   // Average latency in milliseconds
}

// RecentFailures returns results from the last hour that had failures
func (s *Store) RecentFailures() []checker.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var failures []checker.Result
	cutoff := time.Now().Add(-1 * time.Hour)

	for _, results := range s.results {
		for _, r := range results {
			if r.Timestamp.After(cutoff) && r.Status != "up" {
				failures = append(failures, r)
			}
		}
	}
	return failures
}
