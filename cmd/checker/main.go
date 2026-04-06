package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/chensu1234/endpoint-checker/internal/checker"
	"github.com/chensu1234/endpoint-checker/internal/config"
	"github.com/chensu1234/endpoint-checker/internal/notifier"
	"github.com/chensu1234/endpoint-checker/internal/store"
)

var (
	version = "1.0.0"
)

func main() {
	// Parse command-line flags
	configPath := flag.String("c", "config/config.yaml", "Path to configuration file")
	verbose := flag.Bool("v", false, "Enable verbose output")
	runOnce := flag.Bool("once", false, "Run checks once and exit")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("endpoint-checker v%s\n", version)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to load config: %v\n", err)
		os.Exit(1)
	}

	if *verbose {
		fmt.Printf("📋 Loaded %d endpoint(s) from %s\n", len(cfg.Endpoints), *configPath)
	}

	// Initialize components
	hc := checker.NewChecker()
	s := store.NewStore(100)
	n := notifier.NewNotifier(cfg.Notifications)

	// Create cancellable context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start monitoring goroutines for each endpoint
	var wg sync.WaitGroup
	stopChan := make(chan struct{})

	for _, ep := range cfg.Endpoints {
		wg.Add(1)
		go func(endpoint config.EndpointConfig) {
			defer wg.Done()
			runChecker(ctx, endpoint, hc, s, n, *verbose, *runOnce, stopChan)
		}(ep)
	}

	// If --once flag, wait for initial checks and exit
	if *runOnce {
		time.Sleep(2 * time.Second)
		cancel()
		close(stopChan)
		if *verbose {
			printSummary(s)
		}
		return
	}

	// Wait for shutdown signal
	sig := <-sigChan
	fmt.Printf("\n⚠️  Received %v, shutting down...\n", sig)

	// Signal all goroutines to stop
	close(stopChan)
	cancel()

	// Wait for goroutines to finish with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("✅ All checks stopped cleanly")
	case <-time.After(5 * time.Second):
		fmt.Println("⚠️  Timeout waiting for checks to stop")
	}

	if *verbose {
		printSummary(s)
	}
}

// runChecker executes periodic health checks for a single endpoint
func runChecker(
	ctx context.Context,
	ep config.EndpointConfig,
	hc *checker.Checker,
	s *store.Store,
	n *notifier.Notifier,
	verbose bool,
	runOnce bool,
	stopChan <-chan struct{},
) {
	interval := ep.GetInterval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run initial check immediately
	runCheck(ctx, ep, hc, s, n, verbose)

	// If running once, don't wait for ticker
	if runOnce {
		return
	}

	for {
		select {
		case <-stopChan:
			if verbose {
				fmt.Printf("🔚 Stopping checker for %s\n", ep.Name)
			}
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCheck(ctx, ep, hc, s, n, verbose)
		}
	}
}

// runCheck executes a single health check and processes the result
func runCheck(
	ctx context.Context,
	ep config.EndpointConfig,
	hc *checker.Checker,
	s *store.Store,
	n *notifier.Notifier,
	verbose bool,
) {
	// Create a context with timeout for this specific check
	checkCtx, cancel := context.WithTimeout(ctx, ep.GetTimeout())
	defer cancel()

	// Perform the health check
	result := hc.Check(checkCtx, ep)

	// Store the result
	s.Add(result)

	// Log the result
	if verbose || result.Status != "up" {
		if result.Status == "up" {
			fmt.Printf("🟢 [%s] %s — OK (latency: %dms)\n",
				time.Now().Format("15:04:05"),
				ep.Name,
				result.LatencyMs,
			)
		} else {
			n.LogFailure(result)
		}
	}

	// Send notification on failure
	if result.Status != "up" {
		n.Notify([]checker.Result{result})
	}
}

// printSummary displays a summary of recent check statistics
func printSummary(s *store.Store) {
	stats := s.Stats()
	fmt.Println("\n📊 Summary:")
	for name, stat := range stats {
		if stat.Total == 0 {
			continue
		}
		upPct := float64(stat.UpCount) / float64(stat.Total) * 100
		fmt.Printf("  %s: %d/%d checks passed (%.1f%% uptime)\n", name, stat.UpCount, stat.Total, upPct)
	}
}
