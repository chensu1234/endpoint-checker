// Package config handles loading and parsing endpoint configurations.
package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Endpoint represents a single endpoint to monitor.
type Endpoint struct {
	Name        string            `yaml:"name"`        // Human-readable name
	URL         string            `yaml:"url"`         // Target URL
	Method      string            `yaml:"method"`      // HTTP method (GET, POST, etc.)
	Timeout     int               `yaml:"timeout"`     // Timeout in seconds
	ExpectedStatus int            `yaml:"expected_status"` // Expected HTTP status code
	Headers     map[string]string `yaml:"headers"`     // Custom headers
	Body        string            `yaml:"body"`        // Request body (for POST/PUT)
	Interval    int               `yaml:"interval"`    // Check interval in seconds
	Description string            `yaml:"description"` // Optional description
}

// Config holds the top-level configuration.
type Config struct {
	Endpoints    []Endpoint       `yaml:"endpoints"`
	GlobalTimeout int             `yaml:"global_timeout"` // Default timeout
	SlackWebhook  string          `yaml:"slack_webhook"`  // Slack webhook URL
	WebHookURL    string          `yaml:"webhook_url"`    // Generic webhook URL
	LogFile       string          `yaml:"log_file"`       // Log file path
}

// Load reads and parses a YAML configuration file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Apply defaults
	if cfg.GlobalTimeout == 0 {
		cfg.GlobalTimeout = 10
	}
	for i := range cfg.Endpoints {
		if cfg.Endpoints[i].Timeout == 0 {
			cfg.Endpoints[i].Timeout = cfg.GlobalTimeout
		}
		if cfg.Endpoints[i].Method == "" {
			cfg.Endpoints[i].Method = "GET"
		}
		if cfg.Endpoints[i].Interval == 0 {
			cfg.Endpoints[i].Interval = 60
		}
		if cfg.Endpoints[i].ExpectedStatus == 0 {
			cfg.Endpoints[i].ExpectedStatus = 200
		}
	}

	return &cfg, nil
}

// Validate checks the configuration for obvious errors.
func (c *Config) Validate() error {
	if len(c.Endpoints) == 0 {
		return fmt.Errorf("no endpoints defined in config")
	}
	for _, ep := range c.Endpoints {
		if ep.URL == "" {
			return fmt.Errorf("endpoint %q has no URL", ep.Name)
		}
		if !isValidMethod(ep.Method) {
			return fmt.Errorf("endpoint %q has invalid method: %s", ep.Name, ep.Method)
		}
	}
	return nil
}

// isValidMethod checks if the HTTP method is supported.
func isValidMethod(m string) bool {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	for _, allowed := range methods {
		if strings.EqualFold(m, allowed) {
			return true
		}
	}
	return false
}
