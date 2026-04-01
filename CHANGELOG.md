# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] — 2026-04-01

### Added
- Initial release
- `endpoint-checker check` — one-shot endpoint health check
- `endpoint-checker serve` — daemon mode for continuous monitoring
- HTTP health checking with configurable methods (GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS)
- Status code validation per endpoint
- Response time measurement (millisecond precision)
- Custom HTTP headers support per endpoint
- Request body support for POST/PUT requests
- Slack webhook alerting on endpoint failure
- Generic webhook alerting
- Recovery notifications when endpoints come back up
- State-change-only alerting (no duplicate spam alerts)
- YAML-based endpoint configuration
- JSON output mode for scripting and CI/CD integration
- Verbose logging mode
- Graceful shutdown on SIGINT/SIGTERM
- Session summary statistics on shutdown

### Fixed
- N/A

### Changed
- N/A
