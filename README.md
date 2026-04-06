# endpoint-checker

> A lightweight, configurable HTTP/HTTPS endpoint monitoring tool with health checks, latency measurement, and alerting.

[![Go Version](https://img.shields.io/github/go-mod/go-version/chensu1234/endpoint-checker)](go.mod)
[![License](https://img.shields.io/github/license/chensu1234/endpoint-checker)](LICENSE)

## ✨ Features

- **HTTP/HTTPS Health Checks** — Monitor endpoints with GET, HEAD, or POST methods
- **Response Time Measurement** — Track latency in milliseconds
- **Status Code Validation** — Verify expected HTTP status codes
- **Configurable Intervals** — Per-endpoint check frequency
- **Webhook Notifications** — Alert when endpoints go down
- **YAML Configuration** — Simple, declarative config file
- **Graceful Shutdown** — Clean shutdown on SIGINT/SIGTERM
- **Concurrent Checks** — Parallel health checks with rate limiting
- **In-Memory History** — Track recent check results

## 🏃 Quick Start

### Installation

**From Source**

```bash
git clone https://github.com/chensu1234/endpoint-checker.git
cd endpoint-checker
go build -o bin/endpoint-checker ./cmd/checker
```

**Using Go Install**

```bash
go install github.com/chensu1234/endpoint-checker/cmd/checker@latest
```

### Configuration

Create a `config/config.yaml` file:

```yaml
check_interval: 60

endpoints:
  - name: "github-api"
    url: "https://api.github.com/health"
    expected_status: 200
    timeout: 10
    interval: 120

  - name: "my-service"
    url: "https://api.example.com/healthz"
    expected_status: 200
    timeout: 5
    interval: 60

notifications:
  webhook:
    enabled: true
    url: "https://hooks.example.com/alerts"
    retry: 3
```

### Usage

**Start continuous monitoring:**

```bash
./bin/endpoint-checker -c config/config.yaml
```

**Run once and exit:**

```bash
./bin/endpoint-checker -c config/config.yaml --once
```

**Verbose mode:**

```bash
./bin/endpoint-checker -c config/config.yaml -v
```

## ⚙️ Configuration Reference

### Global Settings

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `check_interval` | int | 60 | Default check interval in seconds |

### Endpoint Settings

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | string | ✅ | Human-readable endpoint name |
| `url` | string | ✅ | Full URL to monitor |
| `method` | string | ❌ | HTTP method (GET, HEAD, POST). Default: GET |
| `expected_status` | int | ❌ | Expected HTTP status code. Default: 200 |
| `timeout` | int | ❌ | Request timeout in seconds. Default: 10 |
| `interval` | int | ❌ | Check interval in seconds. Default: check_interval |
| `headers` | map | ❌ | Custom HTTP headers |

### Notification Settings

| Parameter | Type | Description |
|-----------|------|-------------|
| `webhook.enabled` | bool | Enable webhook notifications |
| `webhook.url` | string | Webhook endpoint URL |
| `webhook.retry` | int | Number of retry attempts. Default: 3 |

## 📋 Command Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-c, --config <path>` | Path to configuration file | `config/config.yaml` |
| `-v, --verbose` | Enable verbose output | `false` |
| `--once` | Run checks once and exit | `false` |
| `--version` | Show version and exit | `false` |

## 📁 Project Structure

```
endpoint-checker/
├── cmd/
│   └── checker/
│       └── main.go          # Application entry point
├── internal/
│   ├── checker/
│   │   └── health.go         # HTTP health check logic
│   ├── config/
│   │   └── config.go         # YAML configuration parsing
│   ├── notifier/
│   │   └── notifier.go       # Notification dispatch (webhook)
│   └── store/
│       └── store.go          # In-memory result storage
├── config/
│   └── config.yaml           # Example configuration
├── README.md
├── LICENSE
├── CHANGELOG.md
└── go.mod
```

## 📝 CHANGELOG

See [CHANGELOG.md](CHANGELOG.md) for version history.

## 📄 License

MIT License — see [LICENSE](LICENSE) for details.
