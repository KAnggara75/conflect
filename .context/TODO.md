# Project TODO & Technical Debt

Rencana kerja, perbaikan arsitektural, dan technical debt pengembangan **Conflect (Config Reflect)**.

---

## 1. Immediate Tasks
_Tugas mendesak terkait keandalan, arsitektur, dan eksekusi terdekat._
- [ ] Implementasi **In-Memory Configuration Caching Layer** dengan TTL ([.context/DECISIONS.md#adr-006](.context/DECISIONS.md#adr-006)) untuk meminimalkan I/O disk lokal pada endpoint `/{app}/{env}/{label}`.
- [ ] Implementasi **Server-Sent Events (SSE)** endpoint (`/events/{app}/{env}`) ([.context/DECISIONS.md#adr-007](.context/DECISIONS.md#adr-007)) untuk notifikasi perubahan konfigurasi secara real-time ke client apps.
- [ ] Penambahan pengecekan *health check deep probe* pada `/health` (memeriksa keterbacaan folder Git lokal dan konektivitas Git repository).

---

## 2. Existing Code Annotations (TODO / FIXME)
_Anotasi yang ditemukan langsung di dalam source code._
> *Zero code annotations found (tidak ditemukan komentar TODO, FIXME, HACK, atau DEPRECATED pada direktori `cmd/` dan `internal/`).*

---

## 3. Technical Debt & Structural Improvements
_Inisiatif refaktorisasi jangka panjang dan penguatan produksi._
- [ ] **Multi-Repository Support**: Menambahkan kemampuan membaca dari banyak repositori Git secara terdistribusi (*multi-source configuration*).
- [ ] **Property Value Encryption ({cipher})**: Fitur dekripsi otomatis nilai rahasia dalam konfigurasi yang dienkripsi dengan pola `{cipher}AES...`.
- [ ] **Integration & E2E Tests**: Pengujian end-to-end otomatis yang mensimulasikan webhook push Git dari provider luar hingga pembaruan konfigurasi terbaca di client API.
- [x] **Structured Logging Migration**: Mengganti `log.Printf` dengan `log/slog` (JSON/Text handler) untuk kompatibilitas Loki/Grafana tanpa level `UNK` ([.context/DECISIONS.md#adr-008](.context/DECISIONS.md#adr-008)).
- [x] **Multi-stage Dockerfile Optimization**: Menyediakan `build/package/Dockerfile.distroless` berbasis `gcr.io/distroless/cc-debian12:nonroot` untuk meminimalkan surface area CVE OS.
- [ ] **Helm Chart**: Menyediakan Helm Chart resmi untuk Kubernetes deployment.
