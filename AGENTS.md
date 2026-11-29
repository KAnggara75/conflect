# AGENTS.md

Petunjuk dan panduan kerja untuk AI agent / pair-programmer yang berkontribusi pada repositori **Conflect**.

---

## 1. Identitas & Gambaran Sistem

* **Nama Proyek**: Conflect (Config Reflect)
* **Deskripsi**: Server konfigurasi terdistribusi berkinerja tinggi berbasis Go yang membaca repositori Git, mendukung multi-format konfigurasi (YAML, JSON, Properties), serta menyediakan sinkronisasi otomatis via Git Webhooks dan periodic pull.
* **Arsitektur**: Layered Architecture mengikuti [Golang Standard Project Layout](https://github.com/golang-standards/project-layout/blob/master/README_id.md) (`cmd/` dan `internal/`).

---

## 2. Baseline Architecture & Project Memory (`.context/`)

Seluruh dokumentasi arsitektur dasar dan keputusan teknis tersimpan di dalam folder `.context/`:
* [.context/CODEBASE_MAP.md](.context/CODEBASE_MAP.md) — Peta modul, tanggung jawab komponen, key files, dependensi, dan konsumer.
* [.context/ARCHITECTURE.md](.context/ARCHITECTURE.md) — Diagram alur sistem (Mermaid), model concurrency, telemetri, dan batasan layer.
* [.context/PROJECT_CONTEXT.md](.context/PROJECT_CONTEXT.md) — Visi sistem, domain glossary, konvensi kode, dan batasan runtime (hard constraints).
* [.context/DECISIONS.md](.context/DECISIONS.md) — Architecture Decision Records (ADR-001 hingga ADR-007) bersifat append-only.
* [.context/TODO.md](.context/TODO.md) — Rencana kerja, technical debt, dan task implementasi prioritas.

---

## 3. Aturan & Standar Pengembangan

1. **Package Isolation**:
   * Seluruh kode privat aplikasi wajib berada di bawah `internal/`. Jangan mengekspos internal package ke `pkg/` kecuali dibutuhkan oleh modul Go eksternal.
2. **Non-blocking Webhooks & Concurrency**:
   * Operasi Git fetch/pull tidak boleh dijalankan secara synchronous di thread HTTP request. Gunakan `service.Queue` dan `worker.Start`.
3. **Contained Dependencies**:
   * Utamakan implementasi lokal (*in-memory/zero runtime dependency*) daripada menambahkan database/broker pihak ketiga (seperti Redis/RabbitMQ).
4. **Delivery & Commit Standards**:
   * **DILARANG** melakukan `git commit` maupun `git push` tanpa perintah eksplisit dari user.
   * Gunakan format Conventional Commits: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`.
   * Jalankan pengujian sebelum commit: `make test` atau `go test ./...`.

---

## 4. Perintah Penting (Commands)

* `make test` — Menjalankan seluruh unit test suite.
* `make coverage` — Menghitung test coverage.
* `make coverage-html` — Menghasilkan visualisasi HTML coverage.
* `make run` — Menjalankan binary aplikasi Conflect secara lokal.
* `make lint` — Menjalankan `golangci-lint` untuk audit kualitas kode.
