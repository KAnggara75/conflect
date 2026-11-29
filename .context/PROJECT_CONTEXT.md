# PROJECT_CONTEXT.md

## 1. Visi & Tujuan Proyek

**Conflect (Config Reflect)** adalah *distributed configuration server* berkinerja tinggi yang ditulis dalam bahasa Go, terinspirasi oleh arsitektur Spring Cloud Config.

Tujuan utama Conflect adalah menyediakan layanan terpusat untuk mengelola, menggabungkan, dan mendistribusikan konfigurasi aplikasi (*application configurations*) lintas berbagai lingkungan (*environments*) dan cabang Git (*branches*). Conflect membaca berkas konfigurasi dari repositori Git, mendukung berbagai format file (YAML, JSON, Properties), menyajikan konfigurasi melalui RESTful HTTP API terstruktur, serta menangani sinkronisasi otomatis secara *asynchronous* melalui Webhook Git maupun *periodic pull*.

---

## 2. Tech Stack & Framework

* **Bahasa Pemrograman**: Go (`go 1.26+`, teruji pada `go 1.26.0` & `1.27+`)
* **HTTP Framework / Routing**: Go Standard Library `net/http` dengan *custom middleware chaining*
* **Git Integration**: `github.com/go-git/go-git/v5`
* **Parsing Utilities**: `gopkg.in/yaml.v3` (YAML), standard `encoding/json` (JSON), parser kustom internal (Properties)
* **Observability & Logging**: Go Standard Library `log/slog` (Structured Logging JSON/Text) & `github.com/prometheus/client_golang` (Prometheus Metrics di `/metrics`)
* **DevOps & Tooling**: `Makefile`, `.air.toml` (Live Reloading), `.pre-commit-config.yaml` (Gitleaks & Golangci-lint)

---

## 3. Konvensi Koding & Arsitektur (Coding Conventions)

1. **Struktur Kode**: Mematuhi [Golang Standard Project Layout](https://github.com/golang-standards/project-layout/blob/master/README_id.md) (`cmd/`, `internal/`). Seluruh komponen logika bisnis dan infrastruktur privat wajib berada di dalam direktori `internal/` agar tidak ter-expose keluar modul.
2. **Error Handling**: 
   * Tangani error secara eksplisit (`if err != nil`).
   * Dilarang mengabaikan (*ignore*) error atau menggunakan `panic()` di luar bootstrap `main` / `init`.
   * Gunakan tipe error terstruktur dari `internal/errors` untuk pemetaan status HTTP yang seragam.
3. **Concurrency & Thread Safety**: 
   * Gunakan `sync.Mutex` atau `sync.RWMutex` untuk sinkronisasi state di memori (seperti pada rate limiter).
   * Gunakan Go *channels* untuk komunikasi decoupled antar goroutine (antrean Webhook worker).
4. **Naming Conventions**:
   * Nama paket: *lowercase*, kata tunggal, tanpa *underscore* (contoh: `config`, `service`, `repository`, `worker`).
   * Nama interface / struct: `CamelCase` / `PascalCase`.
   * Nama file: `lowercase_with_underscore.go`.
5. **Testing Standard**:
   * Setiap *package* wajib dilengkapi unit test (`*_test.go`).
   * Target coverage minimal proyek: `>= 80%`.

---

## 4. Core Principles & System Boundaries

* **Git as Single Source of Truth**: Semua konfigurasi aplikasi disimpan dan dilacak versinya di repositori Git terpusat.
* **Self-Contained & Zero External Runtime Dependencies**:
  * Menggunakan antrean in-memory channel (tanpa RabbitMQ/Redis).
  * Rate limiter in-memory sliding window.
  * In-memory cache dengan TTL untuk hasil parsing konfigurasi.
* **Security & Access Control**:
  * Otentikasi berbasis *Bearer Token* untuk akses pengambilan konfigurasi client API.
  * Verifikasi tanda tangan HMAC-SHA256 (`X-Hub-Signature-256`) untuk endpoint Webhook Git.
  * Dukungan *file-based secrets* (`*_FILE`) untuk kepatuhan environment Kubernetes/containerized secrets.
* **Non-blocking Event Loop**: Webhook tidak pernah memblokir thread HTTP; pekerjaan sinkronisasi didelegasikan ke background worker.

---

## 5. Domain Glossary

* **Application (`app`)**: Nama aplikasi/mikroservis peminta konfigurasi (contoh: `orderservice`, `gateway`).
* **Profile / Environment (`env`)**: Lingkungan deployment target (contoh: `dev`, `staging`, `prod`).
* **Label (`label`)**: Cabang (*branch*), tag, atau commit ref Git tempat berkas konfigurasi berada (contoh: `main`, `develop`, `release-v1.0`).
* **Property Source**: Representasi blok konfigurasi dari sebuah file yang berhasil diparse dan digabungkan sesuai aturan prioritas.

---

## 6. Runtime Constraints & Hard Boundaries

* ❌ **DILARANG** mengekspos *internal error stack traces* atau absolute path sistem lokal ke dalam *response HTTP*.
* ❌ **DILARANG** menyimpan *credentials*, *private keys*, atau *secrets* secara *hardcoded* di dalam kode program.
* ❌ **DILARANG** melakukan mutasi variabel global tanpa proteksi *concurrency* (`mutex` / `channels`).
* ❌ **DILARANG** memasukkan logika bisnis atau eksekusi *git* langsung ke dalam HTTP Handler (Wajib melalui layer `service` dan `repository`).
* ❌ **DILARANG** membuat *blocking calls* di dalam HTTP request thread utama untuk proses *git pull/fetch* yang memakan waktu lama.
