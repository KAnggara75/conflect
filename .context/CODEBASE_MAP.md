# Codebase Navigation Map

Peta navigasi modul dan berkas proyek **Conflect (Config Reflect)** disusun berdasarkan konvensi [Golang Standard Project Layout](https://github.com/golang-standards/project-layout/blob/master/README_id.md).

```
conflect/
├── .air.toml                    # Konfigurasi Live Reloading untuk pengembangan lokal (Air)
├── .codecov.yml                 # Konfigurasi pelaporan cakupan kode (Codecov)
├── .dockerignore                # Daftar file/folder yang dikecualikan dari Docker build
├── .gitignore                   # Daftar file/folder yang diabaikan oleh Git
├── .pre-commit-config.yaml      # Konfigurasi hook pre-commit (gitleaks & golangci-lint)
├── LICENSE                      # Lisensi proyek (GNU General Public License v3.0)
├── Makefile                     # Build automation, linting, testing, dan Docker packaging
├── README.md                    # Dokumentasi utama proyek & petunjuk penggunaan
├── SECURITY.md                  # Kebijakan pelaporan kerentanan keamanan
├── TESTING.md                   # Panduan eksekusi & standar pengujian
├── TEST_SUMMARY.md              # Laporan ringkasan pengujian unit
├── AGENTS.md                    # Panduan dan direktif kerja AI pair-programmer
├── .context/                    # Baseline memory & dokumentasi arsitektur sistem
│   ├── CODEBASE_MAP.md          # Peta navigasi modul, dependensi, dan konsumer
│   ├── ARCHITECTURE.md          # Detail arsitektur teknis, diagram Mermaid, aliran data
│   ├── PROJECT_CONTEXT.md       # Visi, tech stack, konvensi, dan batasan runtime
│   ├── DECISIONS.md             # Architecture Decision Records (ADR)
│   └── TODO.md                  # Inventaris technical debt dan rencana kerja
├── cmd/                         # Entrypoint aplikasi utama (Main Applications)
│   └── conflect/                # Executable binary package untuk Conflect
│       └── conflect.go          # Main function: bootstrap server, DI, background workers
├── go.mod                       # Definisi modul Go & dependensi proyek (Go 1.25+)
├── go.sum                       # Checksum verifikasi integritas dependensi Go
├── internal/                    # Kode privat aplikasi (dilindungi compiler Go)
│   ├── config/                  # Modul pembacaan konfigurasi environment aplikasi
│   │   ├── config.go            # Struct Config, parsing env & secret files (*_FILE)
│   │   └── config_test.go       # Unit test pemuat konfigurasi
│   ├── delivery/                # Presentation Layer (Delivery Mechanism)
│   │   └── http/                # Server HTTP, routing, dan handler
│   │       ├── dto/             # Data Transfer Objects
│   │       │   └── response.go  # Struct response JSON standar untuk API
│   │       ├── middleware/      # Middleware HTTP modular
│   │       │   ├── auth.go      # Middleware autentikasi token Bearer
│   │       │   ├── chain.go     # Utility pembuat rantai (chaining) middleware
│   │       │   ├── logger.go    # Middleware pencatatan log HTTP request
│   │       │   ├── ratelimit.go # Middleware pembatas laju request (Rate Limiting)
│   │       │   ├── signature.go # Middleware verifikasi signature HMAC Webhook Git
│   │       │   └── middleware_test.go # Unit test suite middleware
│   │       ├── handler.go       # Router ServeMux & HTTP handler endpoints
│   │       └── handler_test.go  # Unit test HTTP handler
│   ├── errors/                  # Modul kustom error & HTTP error mapper
│   │   ├── file.go              # Utility pembacaan & identifikasi file skip
│   │   ├── file_test.go         # Unit test file error
│   │   ├── http.go              # Struct HttpError & penanganan HTTP status code
│   │   └── http_test.go         # Unit test HTTP error mapper
│   ├── helper/                  # Modul pembantu umum (Parsing & URL)
│   │   ├── parse.go             # Parser untuk YAML, JSON, dan Properties files
│   │   ├── parse_test.go        # Unit test parser konfigurasi
│   │   ├── url.go               # Utility normalisasi URL Git
│   │   └── url_test.go          # Unit test normalisasi URL
│   ├── repository/              # Data Access Layer / Storage Abstraction
│   │   ├── gitrepo.go           # Abstraksi repositori Git menggunakan go-git
│   │   └── gitrepo_test.go      # Unit test & mock Git repository
│   ├── service/                 # Business Logic & Core Domain
│   │   ├── config_service.go    # Resolusi hirarki konfigurasi & penggabungan properti
│   │   ├── config_service_test.go # Unit test resolusi konfigurasi
│   │   ├── queue.go             # Antrean buffered channel untuk Webhook & periodic worker
│   │   └── queue_test.go        # Unit test antrean pembaruan
│   ├── util/                    # Utility umum terpakai ulang
│   │   ├── logger/              # Inisialisasi structured logger berbasis log/slog
│   │   │   ├── logger.go        # Init handler JSON / Text dan konfigurasi log level
│   │   │   └── logger_test.go   # Unit test logger
│   │   ├── ratelimiter.go       # Implementasi sliding window / token rate limiter
│   │   └── ratelimiter_test.go  # Unit test rate limiter
│   └── worker/                  # Background Jobs & Asynchronous Processing
│       ├── worker.go            # Worker loop konsumen antrean sinkronisasi Git
│       ├── worker_test.go       # Unit test worker konsumen
│       ├── periodic.go          # Background worker periodic pull Git berbasis interval
│       └── periodic_test.go     # Unit test periodic pull worker
└── loadTest/                    # Script pengujian beban (Load Testing / Benchmark)
```

---

## Modul & Sub-sistem Detail

### `cmd/conflect/`
- **Responsibility**: Inisialisasi dependency injection, parsing konfigurasi, bootstrap worker goroutine, dan start HTTP server.
- **Entry / Key Files**:
  - [cmd/conflect/conflect.go](cmd/conflect/conflect.go) — Titik masuk eksekusi binary `conflect`.
- **Dependencies**: `internal/config`, `internal/delivery/http`, `internal/service`, `internal/worker`.
- **Consumers**: OS / container process entrypoint.
- **External Integrations**: Tidak ada secara langsung.
- **Key Notes**: Menjalankan dua background goroutine: worker konsumen antrean dan periodic pull worker.

### `internal/config/`
- **Responsibility**: Membaca variabel lingkungan runtime (`.env`), parameter default, serta file-based secrets (`*_FILE`) untuk deployment container/Kubernetes.
- **Entry / Key Files**:
  - [internal/config/config.go](internal/config/config.go) — Deklarasi struct `Config` dan fungsi `Load()`.
  - [internal/config/config_test.go](internal/config/config_test.go) — Verifikasi pembacaan variabel lingkungan dan fallback secrets.
- **Dependencies**: Standard library Go (`os`, `strconv`, `strings`).
- **Consumers**: `cmd/conflect/conflect.go`, `internal/delivery/http`, `internal/service`, `internal/worker`.
- **External Integrations**: Filesystem (`*_FILE` secrets) & Environment variables.

### `internal/delivery/http/`
- **Responsibility**: Menangani transport layer HTTP, routing endpoint REST API, response formatting (DTO), serta rantai middleware.
- **Entry / Key Files**:
  - [internal/delivery/http/handler.go](internal/delivery/http/handler.go) — Inisialisasi router `http.ServeMux` dan handler endpoint (`/health`, `/metrics`, `/webhook`, `/{app}/{env}/{label}`).
  - [internal/delivery/http/dto/response.go](internal/delivery/http/dto/response.go) — Struct DTO response JSON (`ConfigResponse`, `PropertySource`).
  - [internal/delivery/http/middleware/](internal/delivery/http/middleware/) — Middleware: `auth.go` (Bearer token), `signature.go` (HMAC SHA-256 webhook), `ratelimit.go`, `logger.go`, `chain.go`.
- **Dependencies**: `internal/config`, `internal/errors`, `internal/service`, `internal/util`, `github.com/prometheus/client_golang/prometheus/promhttp`.
- **Consumers**: `cmd/conflect/conflect.go`.
- **External Integrations**: HTTP Clients (microservices peminta config), Git Webhook triggers (GitHub/GitLab/Bitbucket), Prometheus scraper.

### `internal/service/`
- **Responsibility**: Logika bisnis inti sistem — penggabungan konfigurasi berhirarki (*priority merge*) dan antrean sinkronisasi repositori di memori.
- **Entry / Key Files**:
  - [internal/service/config_service.go](internal/service/config_service.go) — Menggabungkan file properti dengan urutan prioritas (`{app}-{env}.yaml` > `application-{env}.yaml` > `application.yaml`), checkout repositori Git via repository layer, dan traversal direktori konfigurasi.
  - [internal/service/queue.go](internal/service/queue.go) — Antrean berbasis buffered Go channel FIFO dengan penanganan *drop/skip* jika penuh.
- **Dependencies**: `internal/config`, `internal/errors`, `internal/helper`, `internal/repository`.
- **Consumers**: `internal/delivery/http`, `internal/worker`, `cmd/conflect/conflect.go`.
- **External Integrations**: Git repository abstraction via `internal/repository`.

### `internal/worker/`
- **Responsibility**: Eksekusi pekerjaan background di luar thread HTTP request agar sinkronisasi Git tidak memblokir respon ke client.
- **Entry / Key Files**:
  - [internal/worker/worker.go](internal/worker/worker.go) — Loop goroutine yang mendengarkan event nama branch dari `service.Queue` dan menjalankan sinkronisasi via `service.ConfigService`.
  - [internal/worker/periodic.go](internal/worker/periodic.go) — Ticker loop yang memicu sinkronisasi periodik seluruh branch jika `PULL_INTERVAL > 0`.
- **Dependencies**: `internal/config`, `internal/service`.
- **Consumers**: `cmd/conflect/conflect.go`.
- **External Integrations**: Tidak ada secara langsung (memanggil `service.ConfigService`).

### `internal/repository/`
- **Responsibility**: Abstraksi akses data dan operasi Git pada sistem berkas lokal menggunakan pustaka `go-git`.
- **Entry / Key Files**:
  - [internal/repository/gitrepo.go](internal/repository/gitrepo.go) — Wrapper `go-git` untuk clone awal, fetch, pull, dan checkout branch Git.
- **Dependencies**: `github.com/go-git/go-git/v5`, standard library `os`.
- **Consumers**: `internal/service`.
- **External Integrations**: Remote Git server via HTTP/HTTPS/SSH.

### `internal/helper/` & `internal/util/` & `internal/errors/`
- **Responsibility**: Utilitas parsing berkas multi-format (YAML, JSON, Java Properties), normalisasi URL Git, rate limiting in-memory, serta standarisasi tipe error dan status HTTP.
- **Entry / Key Files**:
  - [internal/helper/parse.go](internal/helper/parse.go) — Parser format `.yaml`, `.yml`, `.json`, `.properties`.
  - [internal/helper/url.go](internal/helper/url.go) — Normalisasi URL remote Git (penambahan kredensial token, sanitasi).
  - [internal/util/ratelimiter.go](internal/util/ratelimiter.go) — Sliding window in-memory rate limiter dengan background cleanup ticker.
  - [internal/errors/http.go](internal/errors/http.go) & [internal/errors/file.go](internal/errors/file.go) — Error wrapper terstruktur.
- **Dependencies**: `gopkg.in/yaml.v3`, standard library Go (`encoding/json`, `sync`, `net/http`).
- **Consumers**: Digunakan lintas seluruh internal package (`service`, `delivery`, `repository`).
