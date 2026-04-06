package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the root configuration structure
type Config struct {
	CheckInterval  int              `yaml:"check_interval"`  // Global default check interval in seconds
	Endpoints      []EndpointConfig `yaml:"endpoints"`        // List of endpoints to monitor
	Notifications  NotificationConfig `yaml:"notifications"`  // Notification settings
}

// EndpointConfig defines a single endpoint to monitor
type EndpointConfig struct {
	Name           string            `yaml:"name"`            // Human-readable name for this endpoint
	URL            string            `yaml:"url"`             // Full URL to check
	Method         string            `yaml:"method"`         // HTTP method (GET, HEAD, POST)
	ExpectedStatus int               `yaml:"expected_status"` // Expected HTTP status code
	Timeout        int               `yaml:"timeout"`         // Request timeout in seconds
	Interval       int               `yaml:"interval"`        // Check interval in seconds (overrides global)
	Headers        map[string]string `yaml:"headers"`         // Custom HTTP headers
}

// NotificationConfig holds notification channel settings
type NotificationConfig struct {
	Webhook WebhookConfig `yaml:"webhook"` // Webhook notification settings
}

// WebhookConfig defines webhook notification parameters
type WebhookConfig struct {
	Enabled bool   `yaml:"enabled"` // Whether webhook notifications are enabled
	URL     string `yaml:"url"`     // Webhook endpoint URL
	Retry   int    `yaml:"retry"`   // Number of retry attempts on failure
}

// Load reads and parses a YAML configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply defaults
	if cfg.CheckInterval == 0 {
		cfg.CheckInterval = 60
	}
	for i := range cfg.Endpoints {
		if cfg.Endpoints[i].Timeout == 0 {
			cfg.Endpoints[i].Timeout = 10
		}
		if cfg.Endpoints[i].Interval == 0 {
			cfg.Endpoints[i].Interval = cfg.CheckInterval
		}
		if cfg.Endpoints[i].Method == "" {
			cfg.Endpoints[i].Method = "GET"
		}
	}

	return &cfg, nil
}

// GetInterval returns the effective check interval for an endpoint
func (c *EndpointConfig) GetInterval() time.Duration {
	return time.Duration(c.Interval) * time.Second
}

// GetTimeout returns the effective timeout for an endpoint
func (c *EndpointConfig) GetTimeout() time.Duration {
	return time.Duration(c.Timeout) * time.Second
}
