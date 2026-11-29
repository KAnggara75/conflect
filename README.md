# Conflect

A distributed configuration server for managing application configurations across multiple environments and branches, inspired by Spring Cloud Config.

## Features

- 🔄 **Git-based Configuration**: Store configurations in Git repositories with branch support
- 🌍 **Multi-Environment**: Support for multiple environments (dev, staging, production, etc.)
- 📁 **Multiple Formats**: Support for YAML, JSON, and Properties files
- 🔐 **Authentication**: Token-based authentication and webhook signature verification
- ⚡ **Rate Limiting**: Built-in rate limiting to prevent abuse
- 🔔 **Webhook Support**: Automatic configuration updates via Git webhooks
- 📊 **Metrics**: Prometheus metrics for monitoring
- 📝 **Structured Logging**: Standard `log/slog` structured logging (JSON/Text) with configurable log levels, fully compatible with Grafana and Loki
- 🚀 **High Performance**: Efficient caching and concurrent request handling

[![codecov](https://codecov.io/gh/KAnggara75/conflect/branch/main/graph/badge.svg?token=1BTPHQG1DP)](https://app.codecov.io/gh/KAnggara75/conflect)

[![Codecov Icicle Graph](https://codecov.io/gh/KAnggara75/conflect/graphs/tree.svg?token=1BTPHQG1DP)](https://app.codecov.io/gh/KAnggara75/conflect)

> 📊 View detailed live coverage reports on [Codecov Dashboard](https://app.codecov.io/gh/KAnggara75/conflect).

### Coverage by Package

| Package                  | Coverage | Status    |
| ------------------------ | -------- | --------- |
| `internal/config`        | 96.3%    | Excellent |
| `internal/delivery/http` | 97.5%    | Excellent |
| `internal/errors`        | 100.0%   | Perfect   |
| `internal/helper`        | 100.0%   | Perfect   |
| `internal/repository`    | 100.0%   | Perfect   |
| `internal/service`       | 97.8%    | Excellent |
| `internal/util`          | 94.3%    | Excellent |
| `internal/util/logger`   | 100.0%   | Perfect   |
| `internal/worker`        | 100.0%   | Perfect   |

### Detailed Coverage Report

```
github.com/KAnggara75/conflect/internal/config/config.go:39:             Load                     80.0%
github.com/KAnggara75/conflect/internal/config/config.go:59:             buildRepoURL             100.0%
github.com/KAnggara75/conflect/internal/config/config.go:68:             readValue                100.0%
github.com/KAnggara75/conflect/internal/config/config.go:81:             getEnv                   100.0%
github.com/KAnggara75/conflect/internal/config/config.go:88:             getEnvInt                100.0%
github.com/KAnggara75/conflect/internal/delivery/http/handler.go:52:     init                     100.0%
github.com/KAnggara75/conflect/internal/delivery/http/handler.go:63:     NewServer                100.0%
github.com/KAnggara75/conflect/internal/delivery/http/handler.go:71:     Start                    93.5%
github.com/KAnggara75/conflect/internal/delivery/http/handler.go:151:    health                   100.0%
github.com/KAnggara75/conflect/internal/delivery/http/handler.go:172:    handleWebhook            100.0%
github.com/KAnggara75/conflect/internal/delivery/http/handler.go:223:    handleConfig             100.0%
github.com/KAnggara75/conflect/internal/delivery/http/middleware/auth.go:28: AuthMiddleware       100.0%
github.com/KAnggara75/conflect/internal/delivery/http/middleware/chain.go:24: Chain              100.0%
github.com/KAnggara75/conflect/internal/delivery/http/middleware/logger.go:25: Logging           100.0%
github.com/KAnggara75/conflect/internal/delivery/http/middleware/ratelimit.go:27: RateLimitMiddleware 100.0%
github.com/KAnggara75/conflect/internal/delivery/http/middleware/signature.go:28: VerifySignature 100.0%
github.com/KAnggara75/conflect/internal/delivery/http/middleware/signature.go:65: writeUnauthorized 100.0%
github.com/KAnggara75/conflect/internal/errors/file.go:24:               ShouldSkipFile           100.0%
github.com/KAnggara75/conflect/internal/errors/http.go:23:               HttpError                100.0%
github.com/KAnggara75/conflect/internal/helper/parse.go:29:              ParseFile                100.0%
github.com/KAnggara75/conflect/internal/helper/parse.go:58:              flattenMap               100.0%
github.com/KAnggara75/conflect/internal/helper/parse.go:89:              parseProperties          100.0%
github.com/KAnggara75/conflect/internal/helper/parse.go:113:             parsePrimitive           100.0%
github.com/KAnggara75/conflect/internal/helper/url.go:24:                NormalizeRepoURL         100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:36:        NewGitRepo               100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:40:        InitAllBranches          100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:62:        listRemoteBranches       100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:90:        EnsureBranch             100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:122:       Pull                     100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:150:       GetCommitHashFromBranch  100.0%
github.com/KAnggara75/conflect/internal/repository/gitrepo.go:166:       ListLocalBranches        100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:40:     NewConfigService         100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:50:     NewConfigServiceFromRepo 100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:54:     UpdateRepo               100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:59:     GetBranchSHA             100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:63:     ListBranches             100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:67:     LoadConfig               100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:115:    isSafePathComponent      100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:128:    generateConfigCandidates 100.0%
github.com/KAnggara75/conflect/internal/service/config_service.go:183:    findAndReadAllConfigs    87.5%
github.com/KAnggara75/conflect/internal/service/queue.go:23:             NewQueue                 100.0%
github.com/KAnggara75/conflect/internal/service/queue.go:28:             Enqueue                  100.0%
github.com/KAnggara75/conflect/internal/service/queue.go:38:             Dequeue                  100.0%
github.com/KAnggara75/conflect/internal/util/logger/logger.go:27:         Init                     100.0%
github.com/KAnggara75/conflect/internal/util/ratelimiter.go:30:          NewRateLimiter           100.0%
github.com/KAnggara75/conflect/internal/util/ratelimiter.go:43:          cleanupLoop              100.0%
github.com/KAnggara75/conflect/internal/util/ratelimiter.go:59:          cleanup                  81.8%
github.com/KAnggara75/conflect/internal/util/ratelimiter.go:82:          Stop                     100.0%
github.com/KAnggara75/conflect/internal/util/ratelimiter.go:86:          IsAllow                  100.0%
github.com/KAnggara75/conflect/internal/worker/periodic.go:27:           StartPeriodicPull        100.0%
github.com/KAnggara75/conflect/internal/worker/worker.go:24:             Start                    100.0%
```

**Total Coverage: 96.4%**

## Installation

```bash
go get github.com/KAnggara75/conflect
```

## Configuration

Conflect can be configured using environment variables:

| Variable          | Description                                  | Default               |
| ----------------- | -------------------------------------------- | --------------------- |
| `APP_PORT`        | HTTP server port                             | `8080`                |
| `RATE_LIMIT`      | Rate limit (requests per minute)             | `10`                  |
| `REPO_PATH`       | Local path for git repository                | `./etc/conflect/repo` |
| `REPO_URL`        | Git repository URL                           | -                     |
| `DEFAULT_BRANCH`  | Default git branch                           | `main`                |
| `APP_AUTH_SECRET` | Authentication token                         | -                     |
| `GIT_AUTH_TOKEN`  | Git authentication token                     | -                     |
| `PULL_INTERVAL`   | Periodic git pull interval in seconds (0=off)| `0`                   |
| `LOG_FORMAT`      | Structured logging format (`json` or `text`) | `json`                |
| `LOG_LEVEL`       | Logging severity (`debug`, `info`, `warn`, `error`) | `info`         |

### File-based Secrets

For sensitive values, you can use file-based configuration:

- `APP_AUTH_SECRET_FILE`: Path to file containing auth secret
- `GIT_AUTH_TOKEN_FILE`: Path to file containing git token
- `REPO_URL_FILE`: Path to file containing repository URL

## Usage

### Starting the Server

```bash
# Set required environment variables
export REPO_URL="https://github.com/your-org/config-repo"
export GIT_AUTH_TOKEN="your-github-token"
export APP_AUTH_SECRET="your-secret-token"

# Run the server
go run cmd/conflect/conflect.go
```

### API Endpoints

#### Health Check
```bash
GET /health
```

#### Get Configuration
```bash
GET /{application}/{environment}?label={branch}

# Example
GET /myapp/production?label=main
```

Response:
```json
{
  "name": "myapp",
  "profiles": ["production"],
  "label": "main",
  "version": "abc123...",
  "propertySources": [
    {
      "name": "myapp-production.yaml",
      "source": {
        "server.port": 8080,
        "database.host": "localhost"
      }
    }
  ]
}
```

#### Webhook (for automatic updates)
```bash
POST /webhook
X-Hub-Signature-256: sha256=...

# Payload
{
  "ref": "refs/heads/main"
}
```

### Configuration File Priority

Conflect loads configuration files in the following order (highest to lowest priority):

1. `{application}-{environment}.{ext}` (e.g., `myapp-production.yaml`)
2. `application-{environment}.{ext}` (e.g., `application-production.yaml`)
3. `application.{ext}` (e.g., `application.yaml`)

Supported file extensions: `.yaml`, `.yml`, `.json`, `.properties`

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -coverprofile=coverage.out

# View coverage report
go tool cover -html=coverage.out

# View coverage summary
go tool cover -func=coverage.out
```

## Development

### Project Structure

```
conflect/
├── cmd/
│   └── conflect/           # Main application entry point
├── internal/
│   ├── config/             # Configuration loading (96.3% coverage)
│   ├── delivery/
│   │   └── http/           # HTTP handlers and middleware (97.5% coverage)
│   ├── errors/             # Error handling utilities (100% coverage)
│   ├── helper/             # Helper functions (100% coverage)
│   ├── repository/         # Git repository operations (100% coverage)
│   ├── service/            # Business logic (97.8% coverage)
│   ├── util/               # Utilities and rate limiter (94.3% coverage)
│   │   └── logger/         # Structured logging via log/slog (100% coverage)
│   └── worker/             # Background workers and periodic pull (100% coverage)
└── README.md
```

### Building

```bash
# Build binary
go build -o conflect cmd/conflect/conflect.go

# Build for production
go build -ldflags="-s -w" -o conflect cmd/conflect/conflect.go
```

## Observability & Logging

### Structured Logging (`log/slog`)

Conflect uses Go's standard library `log/slog` for zero-dependency structured logging. Logs are emitted in JSON format by default, making them immediately parseable by Grafana, Loki, and Promtail without unknown (`UNK`) log levels:

```json
{"time":"2026-11-29T20:14:57.123+07:00","level":"INFO","msg":"http request","method":"GET","path":"/myapp/production","remote_addr":"10.42.0.55:56084","status_code":200,"duration_ms":0.85}
```

Configurable options:
- `LOG_FORMAT`: `json` (default for Kubernetes / production) or `text` (human-readable for local development).
- `LOG_LEVEL`: `debug`, `info` (default), `warn`, `error`.

### Metrics

Conflect exposes Prometheus metrics at `/metrics`:

- HTTP request duration
- Request count by endpoint
- Rate limit hits
- Configuration load times

## License

Copyright (c) 2025 KAnggara75

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

### Testing Guidelines

- Write tests for all new features
- Maintain or improve code coverage
- Run `go test ./...` before submitting PR
- Follow existing code style and conventions

## Roadmap

- [x] Increase test coverage to >95% (currently 96.4%)
- [x] Add tests for Git repository operations & HTTP delivery layer
- [x] Migrate to structured logging (`log/slog`) for Loki/Grafana compatibility
- [ ] Implement in-memory configuration cache with TTL
- [ ] Implement Server-Sent Events (SSE) for real-time config updates
- [ ] Implement configuration encryption (`{cipher}`)
- [ ] Add support for multiple Git repositories
- [ ] Admin UI for configuration management
