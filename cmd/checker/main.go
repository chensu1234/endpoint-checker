// Package main is the entry point for endpoint-checker.
package main

import (
	"fmt"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/chensu1234/endpoint-checker/pkg/checker"
	"github.com/chensu1234/endpoint-checker/pkg/config"
	"github.com/chensu1234/endpoint-checker/pkg/notifier"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is set at build time via -ldflags.
var version = "dev"

// Global flags
var (
	cfgFile    string
	interval   int
	timeout    int
	once       bool
	jsonOutput bool
	verbose    bool
	logFile    string
	slackURL   string
	webhookURL string
)

const banner = `
 ██████╗ ███████╗███████╗██████╗  ██████╗ 
 ██╔══██╗██╔════╝██╔════╝██╔══██╗██╔═══██╗
 ██████╔╝█████╗  █████╗  ██████╔╝██║   ██║
 ██╔══██╗██╔══╝  ██╔══╝  ██╔══██╗██║   ██║
 ██║  ██║███████╗███████╗██████╔╝╚██████╔╝
 ╚═╝  ╚═╝╚══════╝╚══════╝╚═════╝  ╚═════╝ 
 HTTP Endpoint Monitor v%s
`

func main() {
	rootCmd := buildRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func buildRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "endpoint-checker",
		Short: "HTTP endpoint monitoring tool with alerting",
		Long: `endpoint-checker monitors HTTP endpoint availability, measures
response times, validates status codes, and sends alerts via
webhooks when endpoints go down or recover.`,
		Version: version,
	}

	// Global flags
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file path (default: ./config/endpoints.yaml)")
	rootCmd.PersistentFlags().StringVarP(&logFile, "log", "l", "", "log file path")
	rootCmd.PersistentFlags().StringVarP(&slackURL, "slack", "s", "", "Slack webhook URL")
	rootCmd.PersistentFlags().StringVarP(&webhookURL, "webhook", "w", "", "Generic webhook URL for alerts")
	rootCmd.PersistentFlags().IntVarP(&interval, "interval", "i", 0, "global check interval in seconds (overrides config)")
	rootCmd.PersistentFlags().IntVarP(&timeout, "timeout", "t", 0, "global timeout in seconds (overrides config)")
	rootCmd.PersistentFlags().BoolVarP(&once, "once", "o", false, "run checks once and exit")
	rootCmd.PersistentFlags().BoolVarP(&jsonOutput, "json", "j", false, "output results in JSON format")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Bind flags to viper
	viper.BindPFlag("config", rootCmd.PersistentFlags().Lookup("config"))
	viper.BindPFlag("log_file", rootCmd.PersistentFlags().Lookup("log"))
	viper.BindPFlag("slack_webhook", rootCmd.PersistentFlags().Lookup("slack"))
	viper.BindPFlag("webhook_url", rootCmd.PersistentFlags().Lookup("webhook"))
	viper.BindPFlag("interval", rootCmd.PersistentFlags().Lookup("interval"))
	viper.BindPFlag("timeout", rootCmd.PersistentFlags().Lookup("timeout"))

	rootCmd.AddCommand(buildCheckCmd())
	rootCmd.AddCommand(buildServeCmd())
	rootCmd.AddCommand(buildVersionCmd())

	return rootCmd
}

// buildCheckCmd creates the `check` subcommand.
func buildCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Run endpoint health checks",
		RunE:  runCheck,
	}
	return cmd
}

// buildServeCmd creates the `serve` (daemon) subcommand.
func buildServeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run as a daemon, periodically checking endpoints",
		RunE:  runServe,
	}
	return cmd
}

// buildVersionCmd creates a simple version command.
func buildVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("endpoint-checker version %s\n", version)
		},
	}
}

func loadConfig() (*config.Config, error) {
	// Determine config file path
	path := cfgFile
	if path == "" {
		// Try common locations
		paths := []string{
			"./config/endpoints.yaml",
			"./config/endpoints.yml",
			"/etc/endpoint-checker/endpoints.yaml",
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}

	if path == "" {
		return nil, fmt.Errorf("no config file specified and none found in default locations")
	}

	cfg, err := config.Load(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// Override from CLI flags
	if interval > 0 {
		for i := range cfg.Endpoints {
			cfg.Endpoints[i].Interval = interval
		}
	}
	if timeout > 0 {
		cfg.GlobalTimeout = timeout
		for i := range cfg.Endpoints {
			if cfg.Endpoints[i].Timeout == 0 {
				cfg.Endpoints[i].Timeout = timeout
			}
		}
	}
	if slackURL != "" {
		cfg.SlackWebhook = slackURL
	}
	if webhookURL != "" {
		cfg.WebHookURL = webhookURL
	}
	if logFile != "" {
		cfg.LogFile = logFile
	}
	if cfg.LogFile == "" {
		cfg.LogFile = "./log/endpoint-checker.log"
	}

	return cfg, nil
}

func getLogger(cfg *config.Config) func(string, ...interface{}) {
	// Ensure log directory exists
	if cfg.LogFile != "" {
		parts := strings.Split(cfg.LogFile, "/")
		if len(parts) > 1 {
			dir := strings.Join(parts[:len(parts)-1], "/")
			os.MkdirAll(dir, 0755)
		}
	}

	var f *os.File
	if cfg.LogFile != "" {
		var err error
		f, err = os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			f = os.Stderr
		}
	}

	return func(format string, args ...interface{}) {
		msg := fmt.Sprintf("[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
		if f != nil {
			f.WriteString(msg)
		}
		if verbose {
			fmt.Print(msg)
		}
	}
}

func printHeader() {
	fmt.Printf(banner, version)
	fmt.Println()
}

// runCheck executes a single round of health checks.
func runCheck(cmd *cobra.Command, args []string) error {
	printHeader()

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	log := getLogger(cfg)
	c := checker.New(cfg)
	notif := notifier.New(cfg.SlackWebhook, cfg.WebHookURL)

	results := c.CheckAll()

	if jsonOutput {
		fmt.Println(checker.ResultToJSON(results))
	} else {
		for _, r := range results {
			line := checker.FormatResult(r)
			fmt.Println(line)
			log("[CHECK] %s", line)
		}
	}

	// Count failures
	failed := 0
	for _, r := range results {
		if !r.OK {
			failed++
		}
	}

	if failed > 0 {
		notif.Notify(results)
		log("[ALERT] %d/%d endpoints are DOWN", failed, len(results))
	}

	return nil
}

// runServe starts the daemon loop.
func runServe(cmd *cobra.Command, args []string) error {
	printHeader()

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	log := getLogger(cfg)
	c := checker.New(cfg)
	notif := notifier.New(cfg.SlackWebhook, cfg.WebHookURL)

	// Track overall stats
	var totalChecks, totalFailures int
	var avgResponseTime float64
	var upCount, downCount int

	// Handle shutdown signals gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Determine daemon interval (use max of all endpoint intervals, or default 60s)
	daemonInterval := 60
	if interval > 0 {
		daemonInterval = interval
	}

	log("[INFO] endpoint-checker daemon started (interval: %ds, endpoints: %d)",
		daemonInterval, len(cfg.Endpoints))

	ticker := time.NewTicker(time.Duration(daemonInterval) * time.Second)
	defer ticker.Stop()

	// Run initial check
	runDaemonIteration(c, notif, cfg, log, &totalChecks, &totalFailures, &avgResponseTime, &upCount, &downCount, false)

	for {
		select {
		case <-ticker.C:
			runDaemonIteration(c, notif, cfg, log, &totalChecks, &totalFailures, &avgResponseTime, &upCount, &downCount, true)
		case sig := <-sigChan:
			log("[INFO] Received signal %v, shutting down gracefully...", sig)
			fmt.Println("\n👋 Shutting down...")
			printSummary(totalChecks, totalFailures, avgResponseTime, upCount, downCount)
			return nil
		}
	}
}

func runDaemonIteration(c *checker.Checker, notif *notifier.Notifier, cfg *config.Config,
	log func(string, ...interface{}),
	totalChecks *int, totalFailures *int, avgResponseTime *float64,
	upCount *int, downCount *int, isDaemon bool) {

	results := c.CheckAll()

	for _, r := range results {
		*totalChecks++
		if !r.OK {
			*totalFailures++
			*downCount++
			// Alert on state change
			if c.HasStateChanged(r.EndpointName, false) {
				log("[ALERT] %s is DOWN: %s", r.EndpointName, r.ErrorMsg)
				notif.Notify([]checker.Result{r})
			}
		} else {
			*upCount++
			// Recovery notification
			if c.HasStateChanged(r.EndpointName, true) {
				log("[RECOVERY] %s is back UP", r.EndpointName)
				notif.RecoveryNotify(r)
			}
		}

		// Running average of response time
		*avgResponseTime = ((*avgResponseTime * float64(*totalChecks-1)) + float64(r.ResponseTime.Milliseconds())) / float64(*totalChecks)
	}

	// Print current status
	if !jsonOutput {
		if isDaemon {
			fmt.Printf("[%s] Check #%d | ", time.Now().Format("15:04:05"), *totalChecks)
		}
		failed := 0
		for _, r := range results {
			if !r.OK {
				failed++
			}
			fmt.Println(checker.FormatResult(r))
		}
		if failed > 0 {
			fmt.Printf("   ⚠️  %d/%d endpoints DOWN\n", failed, len(results))
		}
	}
}

func printSummary(totalChecks, totalFailures int, avgResponseTime float64, upCount, downCount int) {
	fmt.Println("\n========== Session Summary ==========")
	fmt.Printf("  Total Checks:      %d\n", totalChecks)
	fmt.Printf("  Avg Response Time: %.1fms\n", avgResponseTime)
	if totalChecks > 0 {
		upRate := float64(upCount) / float64(totalChecks) * 100
		fmt.Printf("  Uptime Rate:       %.1f%%\n", math.Min(100, upRate))
	}
	fmt.Printf("  Failures Detected: %d\n", totalFailures)
	fmt.Println("===================================")
}
