# endpoint-checker 🌐

> HTTP endpoint monitoring tool with status validation, response timing, and webhook alerting

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://go.dev/)
[![Build Status](https://img.shields.io/badge/build-passing-green.svg)](#)

`endpoint-checker` is a lightweight, configurable HTTP health monitoring tool written in Go. It periodically checks your endpoints, validates status codes, measures latency, and sends alerts via Slack or generic webhooks when things go wrong — and when they recover.

---

## ✨ Features

- 🚀 **Lightweight & Fast** — Single compiled binary, minimal resource footprint
- 🔍 **Multi-Method Support** — GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS
- ⏱️ **Response Time Tracking** — Know exactly how fast (or slow) your endpoints respond
- ✅ **Status Code Validation** — Assert expected HTTP status codes per endpoint
- 📦 **JSON Body Support** — Send JSON request bodies for POST/PUT endpoints
- 🔔 **Dual Webhook Alerts** — Slack + generic webhook integration
- 📝 **State Change Detection** — Only alerts on actual state transitions (no spam)
- 💬 **Recovery Notifications** — Get notified when endpoints come back up
- 📊 **Daemon Mode** — Run continuously as a background monitor
- 🧩 **YAML Configuration** — Clean, declarative endpoint definitions
- 📋 **JSON Output** — Machine-readable output for scripting and integration

---

## 🏃 Quick Start

### Install

**From source:**

```bash
git clone https://github.com/chensu1234/endpoint-checker.git
cd endpoint-checker
go build -ldflags "-s -w" -o bin/endpoint-checker ./cmd/checker
chmod +x bin/endpoint-checker
```

**Pre-built binary:** (see [Releases](https://github.com/chensu1234/endpoint-checker/releases))

### Run a One-Shot Check

```bash
# Using default config location
./bin/endpoint-checker check

# With explicit config
./bin/endpoint-checker check -c ./config/endpoints.yaml

# JSON output (great for scripting)
./bin/endpoint-checker check --json

# Override via CLI flags
./bin/endpoint-checker check -c ./config/endpoints.yaml -i 30 -t 10 -s "https://hooks.slack.com/..."
```

### Run as a Daemon

```bash
# Continuous monitoring with Slack alerts
./bin/endpoint-checker serve \
  -c ./config/endpoints.yaml \
  -s "https://hooks.slack.com/services/T00/B00/xxxx"

# With generic webhook
./bin/endpoint-checker serve \
  -c ./config/endpoints.yaml \
  -w "https://your-webhook-endpoint.com/alert"
```

---

## ⚙️ Configuration

Edit `config/endpoints.yaml`:

```yaml
# Global settings
global_timeout: 10    # Default request timeout (seconds)
slack_webhook: ""      # Slack webhook URL
webhook_url: ""        # Generic webhook URL
log_file: "./log/endpoint-checker.log"

endpoints:
  - name: My API
    url: https://api.example.com/health
    method: GET
    timeout: 10        # Per-endpoint timeout (overrides global)
    expected_status: 200
    interval: 60       # Check frequency (seconds)
    headers:           # Optional custom headers
      Authorization: "Bearer YOUR_TOKEN"
    description: "Primary API health check"
```

### Endpoint Fields

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `name` | string | ✅ | — | Human-readable endpoint name |
| `url` | string | ✅ | — | Full URL to check |
| `method` | string | ❌ | `GET` | HTTP method |
| `timeout` | int | ❌ | `global_timeout` | Timeout in seconds |
| `expected_status` | int | ❌ | `200` | Expected HTTP status code |
| `interval` | int | ❌ | `60` | Check interval in seconds |
| `headers` | map | ❌ | `{}` | Custom HTTP headers |
| `body` | string | ❌ | — | Request body (for POST/PUT) |
| `description` | string | ❌ | — | Optional description |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SLACK_WEBHOOK` | Slack webhook URL (alternative to `-s`) |
| `WEBHOOK_URL` | Generic webhook URL (alternative to `-w`) |

---

## 📋 Command Line Options

### Global Flags

| Short | Long | Description | Default |
|-------|------|-------------|---------|
| `-c` | `--config` | Path to YAML config file | `./config/endpoints.yaml` |
| `-l` | `--log` | Log file path | `./log/endpoint-checker.log` |
| `-s` | `--slack` | Slack webhook URL | — |
| `-w` | `--webhook` | Generic webhook URL | — |
| `-i` | `--interval` | Global check interval (seconds) | from config |
| `-t` | `--timeout` | Global timeout (seconds) | from config |
| `-j` | `--json` | Output results in JSON format | `false` |
| `-v` | `--verbose` | Verbose output | `false` |
| `-h` | `--help` | Show help | — |
| | `--version` | Show version | — |

### Subcommands

| Command | Description |
|---------|-------------|
| `check` | Run a single health check round and exit |
| `serve` | Run as a daemon (continuous monitoring) |
| `version` | Print version information |

---

## 📁 Project Structure

```
endpoint-checker/
├── bin/
│   └── endpoint-checker          # Compiled binary (after build)
├── cmd/
│   └── checker/
│       └── main.go               # CLI entry point (Cobra)
├── pkg/
│   ├── checker/
│   │   └── checker.go            # Core HTTP checking logic
│   ├── config/
│   │   └── config.go             # YAML config loading & validation
│   └── notifier/
│       └── notifier.go           # Slack & webhook alert dispatch
├── config/
│   └── endpoints.yaml            # Default endpoint definitions
├── log/
│   └── .gitkeep                   # Log directory
├── README.md
├── LICENSE
├── CHANGELOG.md
└── go.mod
```

---

## 🔔 Alerting

### Slack Webhook

Set up an [Incoming Webhook](https://api.slack.com/messaging/webhooks) in Slack, then:

```bash
./bin/endpoint-checker serve -s "https://hooks.slack.com/services/T00/B00/xxxx"
```

### Generic Webhook

Any endpoint that accepts JSON POST payloads:

```bash
./bin/endpoint-checker serve -w "https://your-pagerduty-endpoint.com/alert"
```

Alert payloads include: endpoint name, URL, method, status code, response time, failure reason, and timestamp.

---

## 📝 CHANGELOG

### [v1.0.0] — 2026-04-01

**Added:**
- Initial release
- HTTP endpoint health checking with configurable methods
- Status code validation per endpoint
- Response time measurement
- Slack webhook alerting
- Generic webhook alerting
- Recovery notifications (on state change only)
- YAML-based configuration
- Daemon mode for continuous monitoring
- JSON output mode
- Custom HTTP headers support
- Request body support for POST/PUT methods

---

## 🤝 Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## 📄 License

MIT License — see [LICENSE](LICENSE) for details.
