# SPEC.md — endpoint-checker

## 1. Project Overview

**endpoint-checker** is a lightweight, configurable HTTP/HTTPS endpoint monitoring tool that performs health checks at configurable intervals, measures response times, validates status codes, and sends notifications when endpoints fail.

## 2. Feature List

- **HTTP/HTTPS Health Checks**: GET/HEAD/POST requests with custom headers
- **Response Time Measurement**: Track latency in milliseconds
- **Status Code Validation**: Configurable expected status codes
- **Configurable Intervals**: Per-endpoint check frequency (default 60s)
- **Multiple Notification Channels**: Webhook, stdout (extensible)
- **YAML Configuration**: Single config file for all endpoints
- **Graceful Shutdown**: Handles SIGINT/SIGTERM properly
- **History Tracking**: In-memory store for recent check results
- **Timeout Handling**: Configurable request timeout per endpoint
- **Clean CLI Output**: Colorized status indicators

## 3. Architecture

```
endpoint-checker/
├── cmd/
│   └── checker/
│       └── main.go          # Entry point
├── internal/
│   ├── checker/
│   │   └── health.go        # HTTP health check logic
│   ├── config/
│   │   └── config.go        # YAML config parsing
│   ├── notifier/
│   │   └── notifier.go      # Notification dispatch
│   └── store/
│       └── store.go         # In-memory result store
├── config/
│   └── config.yaml          # Example configuration
├── README.md
├── LICENSE
├── CHANGELOG.md
└── go.mod
```

## 4. Configuration Schema

```yaml
check_interval: 60  # global default interval in seconds

endpoints:
  - name: "example-api"
    url: "https://api.example.com/health"
    method: "GET"
    expected_status: 200
    timeout: 10
    interval: 60
    headers:
      User-Agent: "endpoint-checker/1.0"

notifications:
  webhook:
    enabled: true
    url: "https://hooks.example.com/alert"
    retry: 3
```

## 5. CLI Interface

| Flag | Description | Default |
|------|-------------|---------|
| `-c, --config` | Path to config file | config/config.yaml |
| `-v, --verbose` | Enable verbose output | false |
| `--once` | Run checks once and exit | false |

## 6. Acceptance Criteria

- [ ] Compiles without errors
- [ ] Reads and parses YAML config correctly
- [ ] Performs HTTP GET requests and measures latency
- [ ] Validates expected status codes
- [ ] Logs failure events with details
- [ ] Sends webhook notifications on failure
- [ ] Supports graceful shutdown
- [ ] README is complete with all required sections
