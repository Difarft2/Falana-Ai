# AGENTS.md — Panduan Agen dan Kontributor Falana AI

Baca dokumen ini sebelum mengubah kode, dependensi, infrastruktur, konfigurasi, atau dokumentasi.

## 1. Identitas dan keadaan proyek

Falana AI (FALA) adalah **AI companion pribadi** dengan filosofi **Friend First, Assistant Second**. Tujuannya membangun sistem yang mengelola identitas, kepribadian, memori, perilaku, dan interaksi Fala secara konsisten.

Repositori telah memiliki implementasi fondasi dan kemampuan inti fase 2–8 beserta penguatan terkait. Jangan menyebut fitur yang sudah diterapkan sebagai rencana. Jangan pula menyatakan perilaku lingkungan langsung yang belum diuji sebagai terverifikasi untuk produksi.

Keadaan implementasi yang terdokumentasi:
- Go Core modular monolith: autentikasi pemilik, kebijakan, orkestrasi, modul domain, adaptor/migrasi PostgreSQL, tugas latar belakang, dan HTTP API.
- Python AI Runtime: perutean penyedia, integrasi model, konteks kepribadian/perilaku, ekstraksi kandidat memori, autentikasi internal, dan log terstruktur yang disamarkan.
- Vue Dashboard: setup/masuk pemilik dan tampilan percakapan, memori, kepribadian, perilaku, penyedia, tugas, serta sistem/audit.
- PostgreSQL: persistensi yang hanya dimiliki Core.

Di luar cakupan saat ini: adaptor WhatsApp/Telegram/Discord, otomatisasi deployment, CI/CD, serta verifikasi langsung PostgreSQL dan penyedia model eksternal yang memerlukan kredensial operator.

## 2. Arsitektur

- Arsitektur yang disepakati adalah **modular monolith**, bukan microservices.
- `apps/core` (Go) menjadi otoritas identitas pemilik, otorisasi, kebijakan domain, orkestrasi, siklus tugas, dan akses PostgreSQL.
- `apps/ai-runtime` (Python) menangani pemrosesan AI dan integrasi penyedia/model. Runtime hanya menerima kebijakan penyedia non-rahasia, mengambil kunci API dari environment sendiri, dan tidak boleh mengakses PostgreSQL.
- `apps/dashboard` adalah klien UI API Core. Dashboard tidak memuat kebijakan domain atau akses basis data langsung.
- `apps/interfaces` disiapkan untuk adaptor platform masa depan. Jangan menambah adaptor tanpa kebutuhan konkret dan persetujuan.
- `packages/contracts` dan `packages/shared` hanya digunakan jika ada kebutuhan bersama yang nyata.
- Pertahankan batas internal modul Core. Ekstraksi layanan memerlukan kebutuhan terbukti dan persetujuan pemilik.

### Batas modul dan data

Modul Core saat ini: `auth`, `conversation`, `memory`, `personality`, `behavior`, `orchestration`, `tasks`, dan `audit`. `internal/app` menggabungkan modul dan handler. Modul tidak boleh mengimpor implementasi privat modul lain.

PostgreSQL hanya dimiliki Core. Panggilan Runtime memakai token layanan internal dan gagal tertutup jika token tidak ada/tidak valid. Rute pemilik memerlukan autentikasi kecuali endpoint bootstrap/auth dan health yang dibuka eksplisit. Kebijakan penyedia tidak boleh membawa kunci API, PIN, token sesi, URL basis data, atau kredensial lain. Ekstraksi memori hanya usulan; Core memutuskan kualitas, sensitivitas, cakupan, deduplikasi, persetujuan, dan penghapusan. Perilaku proaktif dan tugas wajib mengikuti izin, jam tenang, cooldown, batas frekuensi, pembatalan, serta handler terdaftar. Jangan menambahkan pemantauan tersembunyi atau eksekusi tanpa batas.

## 3. Tanggung jawab direktori

| Jalur | Tanggung jawab |
|---|---|
| `apps/core` | Go API, kebijakan/orkestrasi, modul domain, PostgreSQL, migrasi |
| `apps/ai-runtime` | Python FastAPI dan integrasi penyedia/model; tanpa akses basis data |
| `apps/dashboard` | Dashboard pemilik Vue 3 + Vite + TypeScript + Tailwind CSS 4 |
| `apps/interfaces` | Adaptor platform masa depan |
| `packages/contracts` | Kontrak API/peristiwa bersama jika diperlukan |
| `packages/shared` | Utilitas/tipe bersama jika diperlukan |
| `infrastructure` | Catatan infrastruktur lokal dan deployment masa depan |
| `docs` | Arsitektur, keputusan, setup, status, audit, keamanan |

## 4. Bahasa dan aturan teknologi

### Go
Ikuti toolchain/module repositori. Gunakan `cmd/` untuk entrypoint, `internal/` untuk paket privat, dan `migrations/` untuk pasangan SQL. Gunakan log JSON `log/slog`, konfigurasi environment, handler tipis, dan perakitan dependensi pada lapisan aplikasi. Validasi dengan `gofmt`, `go vet ./...`, `go test ./...`, dan `go build ./...`. Jangan mengubah migrasi yang telah diterapkan.

### Python
Gunakan `uv`, `pyproject.toml`, dan `uv.lock`. Jaga dependensi minimal. Gunakan type hints, Pydantic, dan log JSON. Validasi dengan `uv run pytest`, `uv run ruff check .`, dan `uv lock --check`. Jangan menambahkan driver PostgreSQL atau akses basis data langsung.

### Vue/TypeScript
Gunakan Vue 3 Composition API dengan `<script setup lang="ts">`, Vue Router, dan TypeScript ketat. Jangan ubah dashboard menjadi Nuxt. Gunakan token Tailwind CSS 4 dari `src/assets/main.css`. Ikuti properti logis RTL (`ms-`, `me-`, `ps-`, `pe-`, `start-`, `end-`) dan mode gelap. Komponen UI berada di `src/components/ui/`, pembungkus bersama di `src/components/common/`, layout di `src/components/layout/`. Pertahankan lisensi MIT dan atribusi TailAdmin. Validasi type-check, lint, dan build.

### JavaScript
Gunakan **pnpm saja**, jangan npm/yarn. `pnpm-lock.yaml` root adalah lockfile utama. Hindari `package-lock.json`, `yarn.lock`, dependensi root yang tidak perlu, dan instalasi duplikat.

## 5. Keamanan

Jangan commit kredensial, kata sandi basis data, kunci API, token, private key, PIN/hash PIN, materi sesi, atau data pribadi. Commit hanya template `.env.example`. Jangan cetak rahasia atau URL koneksi lengkap ke log/error. Bind layanan lokal ke loopback. Jangan mengubah konfigurasi PostgreSQL, membuat klaster lain, atau menambahkan container basis data. Rahasia yang bocor harus dirotasi; rewrite riwayat bukan mitigasi yang cukup. Pertahankan persetujuan pemilik dan cakupan terbatas untuk memori sensitif.

## 6. Basis data dan migrasi

PostgreSQL hanya dimiliki Core. Gunakan instalasi native yang telah tersedia. Migrasi memakai pasangan `NNNNNN_nama.up.sql` dan `NNNNNN_nama.down.sql` yang ditanam ke binary. Jalankan melalui runner dengan URL eksplisit. Jangan mengubah migrasi yang telah diterapkan atau menghapus/membuat ulang data/role/skema. Tes integrasi harus memakai basis data pengembangan/pengujian khusus dan skema terisolasi.

## 7. Pengujian dan pelaporan

Tambahkan tes untuk perilaku yang diubah. Utamakan unit test tanpa layanan eksternal; tes live bersifat opt-in. Laporkan unit, integrasi, E2E, dan verifikasi lingkungan langsung secara terpisah. Tes live yang dilewati bukan bukti sukses. Periksa `git diff` untuk perubahan tak terkait, penghapusan, output build, dan rahasia. Jangan menyatakan siap produksi hanya karena build/unit test berhasil.

## 8. Alur Git

Gunakan cabang `feature/*` atau `docs/*` → `develop` → `staging` → `main`. Jangan push langsung ke cabang bersama, force-push, reset cabang bersama, atau menulis ulang riwayat. Jangan menghapus file tak terkait. Pertahankan `SECURITY.md` dan `.github/*` kecuali tugas memang mengubahnya. Buat commit hanya jika diizinkan secara eksplisit.

## 9. Keputusan dan keselamatan

Jangan menambahkan Redis, Kafka, Kubernetes, broker, service mesh, atau infrastruktur spekulatif tanpa kebutuhan nyata dan persetujuan. Minta persetujuan untuk perubahan arsitektur besar, layanan baru, infrastruktur, migrasi destruktif, atau pergantian framework/package manager. Jika dokumentasi berbeda dengan implementasi, periksa kode dan tes lalu perbaiki dokumentasi. Catat keputusan/prasyarat yang belum selesai; jangan menebak.
