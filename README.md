# RateLimiterAPI

[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/ratelimiterapi)](https://goreportcard.com/report/github.com/yourusername/ratelimiterapi)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

RateLimiterAPI is a production‑ready REST service written in Go that demonstrates a robust per‑client IP rate limiting middleware. It showcases clean architecture, configuration handling, structured logging, and comprehensive testing.

## Features

- **Configurable** rate limits via `config.yaml` (requests per second, burst size)
- **Per‑IP token bucket** implementation using `golang.org/x/time/rate`
- Structured logging with Logrus (JSON or Text)
- Environment based configuration (`.env`) for secret values
- Graceful shutdown handling
- Full test coverage for the rate limiting middleware

## Getting Started

### Prerequisites

- Go 1.22+
- `git`

### Installation

<!-- minor polish -->
