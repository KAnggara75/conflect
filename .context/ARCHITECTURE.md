# ARCHITECTURE.md

## 1. Alur Sistem & Data Flow (Mermaid Diagram)

Diagram berikut merepresentasikan alur interaksi dari HTTP Request (Client, Git Webhook, Prometheus Scraper, Health Probe) dan Background Workers melalui layer-layer arsitektur Conflect:

```mermaid
graph TD
    Client[Client Application] -->|GET /:app/:env/:label| RootMux[rootMux / HTTP ServeMux]
    GitWebhook[Git Provider / Webhook] -->|POST /webhook| RootMux
    Prometheus[Prometheus Scraper] -->|GET /metrics| RootMux
    KubeProbe[K8s Liveness/Readiness] -->|GET /health| RootMux

    subgraph "Delivery Layer (internal/delivery/http)"
        RootMux -->|GET /health| HealthHandler[Health Check Handler]
        RootMux -->|GET /metrics| PromHandler[Prometheus promhttp.Handler]
        RootMux -->|POST /webhook| WebhookChain[Webhook Middleware Chain]
        RootMux -->|GET /:app/:env/:label| ProtectedChain[Protected Middleware Chain]

        subgraph "Middleware Chains"
            ProtectedChain --> LogMW1[Logging Middleware]
            WebhookChain --> LogMW2[Logging Middleware]
            
            LogMW1 --> RLMW1[RateLimit Middleware]
            LogMW2 --> RLMW2[RateLimit Middleware]

            RLMW1 --> AuthMW[Bearer Auth Middleware]
            AuthMW --> ConfigHandler[s.handleConfig]

            RLMW2 --> SigMW[VerifySignature HMAC MW]
            SigMW --> WebhookHandler[s.handleWebhook]
        end
    end

    subgraph "Service Layer (internal/service)"
        ConfigHandler -->|GetConfig| ConfigSvc[ConfigService]
        WebhookHandler -->|Enqueue branch| Queue[Buffered Channel Queue]
        ConfigSvc -->|Priority Resolution & Merge| ConfigResolver[Property Parser & Merger]
    end

    subgraph "Worker Layer (internal/worker)"
        Queue -->|Dequeue branch| AsyncWorker[Background Worker Loop]
        PeriodicPull[Periodic Pull Ticker] -->|Enqueue branch periodically| Queue
        AsyncWorker -->|Pull & Sync Repo| ConfigSvc
    end

    subgraph "Repository Layer (internal/repository)"
        ConfigSvc -->|Clone / Fetch / Pull / Checkout| GitRepo[GitRepo Repository]
    end

    subgraph "Storage & External Systems"
        GitRepo -->|Read / Write Local Disk| LocalDisk[(Local Git Working Dir)]
        ConfigResolver -->|Parse YAML/JSON/Properties| LocalDisk
        GitRepo <-->|Git Network Protocol| RemoteGit[(Remote Git Repository)]
    end
```

---

## 2. Deskripsi Arsitektur Layer

Conflect mengadopsi arsitektur berlapis (*Layered Architecture*) dengan pemisahan tanggung jawab yang terisolasi ketat (*CONFIRMED*):

### A. Entrypoint Layer (`cmd/conflect/`)
* **Tanggung Jawab**: Titik masuk utama aplikasi (`conflect.go`). Memuat konfigurasi runtime, menginisialisasi dependensi (DI manual tanpa container runtime pihak ketiga), menjalankan worker goroutine, dan memulai HTTP server.
* **Komponen Terkait**: [cmd/conflect/conflect.go](cmd/conflect/conflect.go).

### B. Delivery Layer (`internal/delivery/http/`)
* **Tanggung Jawab**: Menangani *transport layer* HTTP menggunakan router standar Go `net/http.ServeMux`.
* **Routing & Middleware Policy**:
  * **Unprotected Endpoints (`/health`, `/metrics`)**: Dieksekusi langsung tanpa middleware auth/rate-limiting guna menjaga kepastian ketersediaan probe liveness/readiness Kubernetes dan scraping Prometheus.
  * **Protected Endpoints (`/{app}/{env}/{label}`, `/webhook`)**: Melewati rangkaian middleware terstruktur: `Logging` -> `RateLimit` -> `Auth` / `VerifySignature`.
* **Komponen Terkait**:
  * [internal/delivery/http/handler.go](internal/delivery/http/handler.go)
  * [internal/delivery/http/dto/response.go](internal/delivery/http/dto/response.go)
  * Direktori `internal/delivery/http/middleware/` (`auth.go`, `signature.go`, `ratelimit.go`, `logger.go`, `chain.go`).

### C. Service Layer (`internal/service/`)
* **Tanggung Jawab**: Berisi seluruh logika bisnis inti sistem:
  * **Config Resolution Hierarchy**: Menggabungkan file properti dengan urutan prioritas:
    1. `{app}-{env}.yaml` / `.json` / `.properties` (Prioritas Tertinggi)
    2. `{app}.yaml` / `.json` / `.properties`
    3. `application-{env}.yaml` / `.json` / `.properties`
    4. `application.yaml` / `.json` / `.properties` (Prioritas Dasar)
  * **Decoupled Queue**: Buffered channel FIFO yang menampung nama branch yang perlu diperbarui secara asinkron.
* **Komponen Terkait**:
  * [internal/service/config_service.go](internal/service/config_service.go)
  * [internal/service/queue.go](internal/service/queue.go).

### D. Worker Layer (`internal/worker/`)
* **Tanggung Jawab**: Menjalankan proses background berbasis Goroutine:
  * `Start(queue, configService)`: Konsumen antrean sinkronisasi Git.
  * `StartPeriodicPull(cfg, queue, configService)`: Ticker berkala untuk memperbarui seluruh cabang Git secara otomatis jika `PULL_INTERVAL > 0`.
* **Komponen Terkait**:
  * [internal/worker/worker.go](internal/worker/worker.go)
  * [internal/worker/periodic.go](internal/worker/periodic.go).

### E. Repository Layer (`internal/repository/`)
* **Tanggung Jawab**: Mengisolasi interaksi dengan repositori Git menggunakan pustaka `go-git/v5`. Menangani clone awal, *fetch*, checkout branch, dan git pull lokal.
* **Komponen Terkait**:
  * [internal/repository/gitrepo.go](internal/repository/gitrepo.go).

### F. Utility & Helper Layer (`internal/helper/`, `internal/util/`, `internal/errors/`, `internal/config/`)
* **Tanggung Jawab**: Fungsi-fungsi murni (*pure functions*) yang digunakan lintas modul:
  * Parsing berkas YAML, JSON, Properties: [internal/helper/parse.go](internal/helper/parse.go).
  * Normalisasi URL Git: [internal/helper/url.go](internal/helper/url.go).
  * Rate Limiting sliding window berbasis in-memory map dan mutex: [internal/util/ratelimiter.go](internal/util/ratelimiter.go).
  * Pemetaan error HTTP dan file: [internal/errors/http.go](internal/errors/http.go) & [internal/errors/file.go](internal/errors/file.go).

---

## 3. Concurrency & Resource Management (*CONFIRMED*)

1. **In-Memory Channel Asinkron**:
   - Webhook HTTP handler tidak melakukan operasi Git I/O secara langsung.
   - Event sinkronisasi dimasukkan ke channel berkapasitas 100 (`service.NewQueue(100)`).
   - Jika antrean penuh, request baru tidak memblokir goroutine HTTP melainkan di-skip secara elegan (`q.Enqueue` mengembalikan false) untuk mencegah memory leak / thread starvation.
2. **Thread Safety pada Rate Limiter**:
   - `util.RateLimiter` mengamankan map hitungan per-IP/token menggunakan `sync.Mutex` dengan mekanisme background garbage collector ticker untuk menghapus entri kadaluwarsa.
3. **Penyimpanan Lokal Git**:
   - Operasi clone dan sync lokal dikelola secara eksklusif oleh repository layer untuk branch yang diminta.

---

## 4. Observability & Telemetry (*CONFIRMED*)

1. **Prometheus Metrics**:
   - Metrik diekspos melalui standard endpoint `/metrics`.
   - Menggunakan `github.com/prometheus/client_golang`.
   - Melacak jumlah HTTP request per status code dan kegagalan signature webhook.
2. **Health Check Probes**:
   - Endpoint `/health` mengembalikan status JSON `{ "status": "UP" }` tanpa middleware overhead, kompatibel dengan Kubernetes Liveness & Readiness probe.
3. **Logging**:
   - Structured logging berbasis Go standard library `log/slog` (`internal/util/logger`).
   - Mendukung format output JSON (`LOG_FORMAT=json`, default untuk Kubernetes & Loki ingestion) atau Text (`LOG_FORMAT=text`).
   - Level logging terstandarisasi (`LOG_LEVEL=debug|info|warn|error`, default: `info`).
   - Middleware logging mencatat method, URL path, remote IP, status code, dan latency (ms) per HTTP request.
   - Sesuai standar parser Loki / Grafana Promtail tanpa log level `UNK`.

---

## 5. Aturan Komunikasi Antar Modul

1. **Unidirectional Dependency**:
   - `cmd` -> `delivery` & `worker` -> `service` -> `repository`.
   - Package dalam `internal/` tidak boleh saling membentuk siklus impor (*circular dependency*).
2. **Isolasi External Library**:
   - Pustaka `go-git/v5` hanya boleh diimpor oleh `internal/repository`. Modul `delivery` dan `service` tidak boleh memanggil `go-git` langsung.
3. **Pemisahan DTO**:
   - Komunikasi data response HTTP wajib dibungkus melalui DTO terstruktur (`internal/delivery/http/dto`).
