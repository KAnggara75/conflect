# DECISIONS.md

Dokumen ini mencatat **Architectural Decision Records (ADR)** untuk proyek **Conflect**. Setiap keputusan arsitektur penting dicatat lengkap dengan konteks, keputusan yang diambil, serta implikasi (*consequences*) atau *trade-offs*.

---

## ADR 001: Penggunaan Standard Go Project Layout & Package Boundary `internal/`

* **Status**: Accepted
* **Tanggal**: 2025-09-22
* **Source**: GitHub Issue [#17](https://github.com/KAnggara75/conflect/issues/17) & Codebase design
* **Tracking**: Implemented in foundation architecture

### Context
Aplikasi Conflect dikembangkan sebagai server konfigurasi terdistribusi dalam bahasa Go. Diperlukan struktur direktori yang terorganisir, standar, dan mencegah dependensi liar antar package serta pengimporan kode internal oleh modul eksternal.

### Decision
Menerapkan [Standard Go Project Layout](https://github.com/golang-standards/project-layout/blob/master/README_id.md) dengan memisahkan kode menjadi `cmd/` untuk entrypoint aplikasi dan `internal/` untuk seluruh komponen logika aplikasi (config, delivery, service, repository, worker, util).

### Consequences / Trade-offs
* **Keuntungan**:
  * Struktur mudah dipahami oleh developer Go profesional.
  * Perlindungan tingkat compiler (*Go compiler enforcement*) mencegah package luar mengimpor isi `internal/`.
  * Pembagian layer yang tegas mempermudah penulisan unit test secara terisolasi.
* **Kerugian**:
  * Jumlah direktori dan file bertambah (*indirection*), memerlukan pembacaan awal struktur bagi kontributor baru.

---

## ADR 002: In-Memory Asynchronous Worker Queue untuk Git Webhook Synchronizations

* **Status**: Accepted
* **Tanggal**: 2025-09-22
* **Source**: GitHub Issue [#18](https://github.com/KAnggara75/conflect/issues/18) & Codebase evidence (`internal/service/queue.go`, `internal/worker/worker.go`)
* **Tracking**: Implemented in `internal/service/queue.go` & `internal/worker/worker.go`

### Context
Saat Git Provider (seperti GitHub/GitLab/Bitbucket) mengirimkan Webhook trigger akibat adanya *push* ke branch, Conflect harus melakukan pembaruan lokal repositori (*git pull/fetch*). Jika proses Git ini dilakukan secara synchronous pada HTTP thread Webhook:
1. Latency Webhook request akan sangat tinggi (tergantung kecepatan koneksi Git remote).
2. Jika ada lonjakan push (*burst webhooks*), server bisa mengalami kehabisan resource (*thread starvation*).

### Decision
Menggunakan **Buffered Go Channel Queue** (`internal/service/queue.go`) di memori yang dipadukan dengan **Background Worker Goroutine** (`internal/worker/worker.go`). Endpoint `/webhook` hanya bertugas memvalidasi request dan memasukkan (*enqueue*) nama branch ke antrean memori, kemudian langsung mengembalikan HTTP Status `202 Accepted`.

### Consequences / Trade-offs
* **Keuntungan**:
  * Response time endpoint `/webhook` sangat cepat (< 5ms).
  * Melindungi server dari *overload* saat menerima lonjakan webhook bersamaan.
  * Sederhana tanpa perlu dependensi message broker eksternal seperti RabbitMQ atau Redis.
* **Kerugian**:
  * Antrean tersimpan di dalam memori (*in-memory*). Jika aplikasi *crash* atau *restart* saat ada item antrean yang belum diproses, pesan dalam antrean tersebut akan hilang (dapat dipulihkan pada pemanggilan HTTP config berikutnya atau via periodic pull).

---

## ADR 003: Penggunaan Go Standard Library `net/http` dengan Custom Middleware Chain

* **Status**: Accepted
* **Tanggal**: 2025-09-22
* **Source**: GitHub Issue [#19](https://github.com/KAnggara75/conflect/issues/19) & Codebase evidence (`internal/delivery/http/`)
* **Tracking**: Implemented in `internal/delivery/http/`

### Context
Aplikasi membutuhkan HTTP REST API untuk menyajikan konfigurasi, menerima webhook, dan mengekspos metrik Prometheus. Pemilihan web framework menentukan besar binary, performa, dan jumlah dependensi eksternal.

### Decision
Menggunakan **Standard Library Go (`net/http`)** yang dikombinasikan dengan pembungkus *Custom Middleware Chain* (`middleware.Chain`) tanpa menggunakan framework pihak ketiga seperti Fiber, Echo, atau Gin.

### Consequences / Trade-offs
* **Keuntungan**:
  * Ukuran binary executable sangat kecil dan kompilasi cepat.
  * Performa dan efisiensi alokasi memori maksimal.
  * Tanpa dependensi pihak ketiga untuk routing, mengurangi risiko kerentanan keamanan (*supply chain vulnerability*).
  * Kompatibilitas sempurna dengan exporter Prometheus resmi (`client_golang`).
* **Kerugian**:
  * Routing parameter URL (seperti `/{app}/{env}/{label}`) diparse secara manual menggunakan manipulasi string pada handler.

---

## ADR 004: In-Memory Sliding Window Rate Limiter

* **Status**: Accepted
* **Tanggal**: 2025-09-22
* **Source**: GitHub Issue [#20](https://github.com/KAnggara75/conflect/issues/20) & Codebase evidence (`internal/util/ratelimiter.go`)
* **Tracking**: Implemented in `internal/util/ratelimiter.go`

### Context
Untuk mencegah penyalahgunaan (*abuse*) atau serangan *Denial of Service (DoS)* terhadap endpoint konfigurasi dan webhook, server memerlukan mekanisme *rate limiting* berdasarkan IP atau Token tanpa menambah dependensi eksternal.

### Decision
Mengimplementasikan **In-Memory Rate Limiter** (`internal/util/ratelimiter.go`) menggunakan mekanisme pembersihan berkala (*cleanup ticker*) untuk membatasi jumlah request per menit. Diputuskan tetap menggunakan in-memory untuk mempertahankan desain *contained/zero-dependency* pada deployment single-instance.

### Consequences / Trade-offs
* **Keuntungan**:
  * Performa tinggi tanpa overhead round-trip network ke database eksternal.
  * Zero runtime dependencies (tidak membutuhkan Redis).
  * Mudah diuji menggunakan unit test.
* **Kerugian**:
  * Pembatasan rate limiter berlaku per-instance. Jika Conflect di-deploy secara multi-instance di balik Load Balancer, batasan rate tidak terpusat.

---

## ADR 005: Periodic Pull Worker untuk Fallback Sinkronisasi Git

* **Status**: Accepted
* **Tanggal**: 2026-08-08
* **Source**: GitHub Issue [#16](https://github.com/KAnggara75/conflect/issues/16) & Codebase evidence (`internal/worker/periodic.go`)
* **Tracking**: Implemented via commit [`c989d69`](https://github.com/KAnggara75/conflect/commit/c989d69)

### Context
Beberapa lingkungan jaringan privat atau firewall melarang webhook masuk dari Git Provider publik ke dalam server internal Conflect. Selain itu, jika ada webhook yang terlewat akibat restart atau downtime, server membutuhkan mekanisme rekonsiliasi berkala.

### Decision
Menambahkan modul `StartPeriodicPull` di `internal/worker/periodic.go` yang dijalankan saat bootstrap aplikasi. Jika `PULL_INTERVAL > 0`, ticker periodik akan memanggil `s.ListBranches()` dan memasukkan branch yang ada ke dalam `service.Queue`.

### Consequences / Trade-offs
* **Keuntungan**:
  * Memastikan repositori lokal tetap up-to-date meski tanpa webhook.
  * Self-healing jika terjadi kegagalan transmisi webhook.
* **Kerugian**:
  * Menambah trafik pull ke Git server remote secara berkala.

---

## ADR 006: In-Memory Configuration Caching Layer dengan TTL

* **Status**: Accepted
* **Tanggal**: 2026-11-29
* **Source**: GitHub Issue [#21](https://github.com/KAnggara75/conflect/issues/21) & Developer interview
* **Tracking**: Open for implementation ([#21](https://github.com/KAnggara75/conflect/issues/21))

### Context
Pembacaan dan parsing file konfigurasi (YAML, JSON, Properties) dari disk lokal pada setiap request HTTP berpotensi membebani I/O disk saat trafik tinggi, meskipun pembacaan dilakukan dari disk lokal.

### Decision
Memilih strategi caching berbasis **In-Memory Cache (sync.Map / RWMutex dengan TTL dan invalidation via Webhook/Worker)** langsung di dalam proses Conflect alih-alih menggunakan cache eksternal (seperti Redis).

### Consequences / Trade-offs
* **Keuntungan**:
  * Mengeliminasi I/O disk berulang untuk konfigurasi statis.
  * Latensi pembacaan mendekati sub-milidetik.
  * Menjaga prinsip arsitektur *self-contained* tanpa dependensi infrastruktur tambahan.
* **Kerugian**:
  * Penggunaan memori proses aplikasi bertambah proporsional dengan jumlah repositori dan branch yang di-cache.
  * Cache invalidation harus dieksekusi secara presisi saat worker selesai melakukan git pull.

---

## ADR 007: Server-Sent Events (SSE) untuk Real-Time Config Streaming

* **Status**: Accepted
* **Tanggal**: 2026-11-29
* **Source**: GitHub Issue [#22](https://github.com/KAnggara75/conflect/issues/22) & Developer interview
* **Tracking**: Open for implementation ([#22](https://github.com/KAnggara75/conflect/issues/22))

### Context
Aplikasi client mikroservis memerlukan mekanisme untuk menerima pembaruan konfigurasi secara langsung (*real-time push*) saat terjadi perubahan di Git, tanpa harus melakukan *polling* berkala yang membuang bandwidth.

### Decision
Mengadopsi **Server-Sent Events (SSE)** sebagai protokol standar notifikasi perubahan konfigurasi ke client apps.

### Consequences / Trade-offs
* **Keuntungan**:
  * Menggunakan native HTTP standar (`text/event-stream`), berjalan lancar di atas `net/http` tanpa dependensi WebSocket eksternal.
  * Bersifat *unidirectional* (server ke client) yang sangat cocok untuk *streaming update* konfigurasi.
  * Otomatis mendukung fitur reconnect bawaan dari browser/HTTP client.
* **Kerugian**:
  * Membutuhkan pengelolaan koneksi HTTP open-connection (persistent connection) di server Conflect.

---

## ADR 008: Migrasi ke Structured Logging Berbasis Standard Library `log/slog`

* **Status**: Accepted
* **Tanggal**: 2026-11-29
* **Source**: GitHub Issue [#28](https://github.com/KAnggara75/conflect/issues/28)
* **Tracking**: Implemented in `internal/util/logger`, `internal/delivery/http/middleware/logger.go`, `cmd/conflect`

### Context
Output log lama Conflect menggunakan `log.Printf` dengan format string bebas dan emoji karakter visual (`🔍`, `ℹ️`, `🚀`, `[GET]`). Hal ini mengakibatkan log parser pada Grafana, Loki, dan Promtail tidak dapat mengekstrak level log secara otomatis dan menilainya sebagai `(UNK)` / unknown. Diperlukan structured logging dengan format standar (JSON dan Text) dan level log yang terdefinisi.

### Decision
Menggunakan **`log/slog`** dari Go Standard Library (tersedia sejak Go 1.21+):
1. Membuat package `internal/util/logger` dengan fungsi `Init(format, level string)`.
2. Menyediakan konfigurasi environment:
   - `LOG_FORMAT`: `json` (default) atau `text`.
   - `LOG_LEVEL`: `debug`, `info` (default), `warn`, `error`.
3. Menghapus ketergantungan pada `log.Printf` dan emoji pada log output aplikasi.
4. Mematuhi prinsip *contained dependencies* (zero third-party logging library seperti Zap / Logrus).

### Consequences / Trade-offs
* **Keuntungan**:
  * Log level terurai sempurna oleh parser JSON Loki (`level="info"`, `level="error"`, dsb).
  * Menghilangkan log berlevel `UNK` di Grafana.
  * Tetap mempertahankan zero external dependencies pada project.
  * Fleksibilitas format JSON untuk Kubernetes/production dan text untuk local debugging.
* **Kerugian**:
  * Format log tidak lagi dihiasi emoji visual langsung pada terminal bila menggunakan format JSON default.
