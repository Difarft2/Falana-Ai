# AGENTS.md — Falana AI (FALA)

Aturan proyek untuk agen coding dan kontributor. Baca dokumen ini sebelum mengubah kode, dependensi, infrastruktur, konfigurasi, atau dokumentasi.

## Identitas proyek dan status saat ini

Falana AI (FALA) adalah pendamping AI pribadi dengan prinsip **Friend First, Assistant Second**. Repositori berisi fondasi yang sudah mengimplementasikan sejumlah pekerjaan fase 2–8 dan hardening, bukan sekadar kerangka kosong. Jangan menyebut fitur yang sudah diterapkan sebagai rencana, dan jangan menyebut perilaku lingkungan langsung yang belum diverifikasi sebagai sudah terbukti di produksi.

Implementasi saat ini:
- Go Core Modular Monolith: autentikasi pemilik, kebijakan, orkestrasi, modul domain, adapter/migrasi PostgreSQL, pemrosesan tugas latar belakang, dan API HTTP.
- Python AI Runtime: routing penyedia, integrasi model, konteks kepribadian/perilaku, ekstraksi kandidat memori, autentikasi internal, dan logging terstruktur yang disamarkan.
- Vue Dashboard: setup/sign-in pemilik dan tampilan operasional untuk percakapan, memori, kepribadian, perilaku, penyedia, tugas, serta informasi sistem/audit.
- PostgreSQL: persistensi yang hanya dimiliki Core. Runtime dan Dashboard tidak boleh mengakses basis data secara langsung.

Di luar cakupan implementasi saat ini: adapter platform eksternal (WhatsApp, Telegram, Discord), otomasi deployment, CI/CD, serta validasi langsung terhadap PostgreSQL atau penyedia model eksternal yang memerlukan konfigurasi dari operator.

## Arsitektur

- Arsitektur yang disepakati adalah **Modular Monolith**, bukan sistem microservices.
- `apps/core` (Go) merupakan otoritas pusat untuk identitas pemilik, otorisasi, kebijakan domain, orkestrasi, siklus hidup tugas, dan akses PostgreSQL.
- `apps/ai-runtime` (Python) menangani pekerjaan AI/Runtime dan integrasi penyedia. Runtime hanya menerima kebijakan penyedia non-rahasia dari Core, mengambil kunci API dari lingkungannya sendiri, dan tidak boleh terhubung langsung ke PostgreSQL.
- `apps/dashboard` adalah klien UI. Dashboard berkomunikasi dengan API Core dan tidak boleh memuat kebijakan domain atau akses basis data langsung.
- `apps/interfaces` disiapkan untuk adapter platform di masa mendatang. Jangan menambahkan adapter tanpa kebutuhan platform yang konkret dan disetujui.
- `packages/contracts` dan `packages/shared` disiapkan untuk kontrak/utilitas yang benar-benar digunakan bersama; hindari paket placeholder yang spekulatif.
- Pertahankan pemisahan internal modul Core. Pisahkan komponen menjadi layanan lain hanya jika kebutuhan yang terbukti membenarkannya dan pemilik menyetujuinya.

### Batas modul Core

Modul Core yang tersedia saat ini mencakup `auth`, `conversation`, `memory`, `personality`, `behavior`, `orchestration`, `tasks`, dan `audit`. `internal/app` mengomposisikan modul dan menyediakan handler HTTP. Modul tidak boleh mengimpor implementasi privat modul lain; koordinasikan melalui antarmuka aplikasi atau kontrak bersama yang eksplisit.

### Batas data dan kepercayaan

- PostgreSQL hanya dimiliki oleh Core.
- Panggilan Runtime diautentikasi dengan token layanan internal. Tolak permintaan jika token tidak tersedia atau tidak valid.
- Rute untuk pemilik memerlukan autentikasi pemilik, kecuali endpoint autentikasi/bootstrap dan kesehatan yang secara eksplisit publik.
- Kebijakan penyedia tidak boleh berisi rahasia. Jangan kirim nilai kunci API, PIN pemilik, token sesi, URL basis data, atau kredensial lain ke Runtime sebagai data kebijakan.
- Ekstraksi memori adalah usulan, bukan izin untuk menyimpan. Core menerapkan aturan kualitas memori, sensitivitas, scope, deduplikasi, persetujuan, dan penghapusan.
- Perilaku proaktif dan tugas latar belakang wajib menghormati izin eksplisit, jam tenang, cooldown, batas, pembatalan, dan handler tugas terdaftar. Jangan menambahkan pemantauan tersembunyi atau eksekusi otonom tanpa batas.

## Tanggung jawab direktori

| Jalur | Tanggung jawab |
|---|---|
| `apps/core` | API HTTP Go, kebijakan/orkestrasi, modul domain, PostgreSQL dan migrasi |
| `apps/ai-runtime` | Runtime FastAPI Python dan integrasi penyedia; tanpa akses basis data |
| `apps/dashboard` | Dashboard pemilik Vue 3 + Vite + TypeScript + Tailwind CSS 4 |
| `apps/interfaces` | Adapter platform mendatang; saat ini hanya disiapkan |
| `packages/contracts` | Kontrak API/peristiwa bersama jika diperlukan |
| `packages/shared` | Utilitas/tipe bersama jika diperlukan |
| `infrastructure` | Catatan infrastruktur lokal dan konfigurasi deployment mendatang |
| `docs` | Arsitektur, keputusan, setup, status implementasi, audit, dan keamanan |

## Konvensi bahasa dan tooling

Dokumentasi proyek, README, dan catatan operasional harus ditulis dalam **Bahasa Indonesia**. Nama simbol, nama paket, perintah terminal, field API, serta istilah teknis baku tetap menggunakan ejaan aslinya jika diterjemahkan akan mengurangi ketepatan.

### Go (`apps/core`)

- Ikuti versi yang dipatok/dideklarasikan oleh toolchain dan file modul Go di repositori.
- Gunakan `cmd/` untuk entrypoint executable, `internal/` untuk paket privat, dan `migrations/` untuk pasangan migrasi SQL.
- Gunakan logging JSON terstruktur `log/slog` dan konfigurasi berbasis variabel lingkungan.
- Jaga handler HTTP tetap tipis; rangkai dependensi pada lapisan aplikasi/entrypoint.
- Validasi dengan `gofmt`, `go vet ./...`, `go test ./...`, dan `go build ./...`.
- Jangan mengedit migrasi yang sudah diterapkan. Tambahkan pasangan migrasi naik/turun bernomor baru.

### Python (`apps/ai-runtime`)

- Gunakan `uv`, `pyproject.toml`, dan `uv.lock` yang di-commit.
- Jaga dependensi tetap minimal; jangan menambahkan framework ML besar tanpa kebutuhan provider/model yang konkret.
- Gunakan type hints, konfigurasi Pydantic, dan logging JSON terstruktur.
- Validasi dengan `uv run pytest`, `uv run ruff check .`, dan `uv lock --check`.
- Jangan menambahkan driver PostgreSQL atau akses basis data langsung ke aplikasi ini.

### Vue / TypeScript (`apps/dashboard`)

- Gunakan Vue 3 Composition API dengan `<script setup lang="ts">`, Vue Router, dan TypeScript strict. Jangan mengubah Dashboard menjadi Nuxt.
- Gunakan token Tailwind CSS 4 dari `src/assets/main.css`; jangan menambahkan `tailwind.config.js` kecuali stack memang diubah secara sengaja.
- Ikuti konvensi RTL/properti logis (`ms-`, `me-`, `ps-`, `pe-`, `start-`, `end-`) dan sertakan varian dark mode pada elemen bergaya.
- Simpan primitive reusable di `src/components/ui/`, wrapper bersama di `src/components/common/`, dan layout di `src/components/layout/`.
- Pertahankan lisensi MIT dan atribusi TailAdmin di `apps/dashboard/LICENSE`, `apps/dashboard/README.md`, serta dokumentasi terkait.
- Validasi dengan `pnpm --dir apps/dashboard type-check`, `lint`, dan `build`.

### Pengelolaan paket JavaScript

- Gunakan **pnpm saja**. Jangan gunakan npm atau yarn untuk memasang dependensi.
- Pertahankan `pnpm-lock.yaml` root sebagai lockfile otoritatif. Jangan commit `package-lock.json` atau `yarn.lock`.
- Hindari dependensi root yang tidak perlu dan instalasi ganda.

## Persyaratan keamanan

- Jangan pernah commit kredensial asli, kata sandi basis data, kunci API, token, kunci privat, PIN/hash PIN pemilik, materi sesi, atau data pribadi.
- Hanya commit templat `.env.example` yang sudah disanitasi. Berkas `.env` asli tetap lokal dan diabaikan Git.
- Jangan mencetak rahasia ke log, dokumentasi, error, atau keluaran tes. Jangan mencatat URL koneksi basis data lengkap.
- Ikat layanan lokal ke loopback secara default. Jangan membuka layanan pengembangan ke publik.
- Jangan mengubah konfigurasi sistem PostgreSQL, membuat klaster lain, atau menambahkan container basis data sebagai jalan pintas.
- Perlakukan rahasia yang ter-commit sebagai rahasia bocor dan segera rotasi; jangan mencoba menyelesaikan kebocoran hanya dengan menulis ulang riwayat Git.
- Pertahankan persetujuan pemilik dan aturan scope terbatas untuk operasi memori sensitif.

## Konvensi basis data dan migrasi

- PostgreSQL hanya dimiliki oleh `apps/core`. Gunakan instalasi PostgreSQL native yang sudah ada sesuai dokumentasi setup; jangan membuat klaster lain.
- Migrasi adalah pasangan SQL naik/turun di `apps/core/migrations/` dengan pola `NNNNNN_deskripsi.up.sql` dan `NNNNNN_deskripsi.down.sql`.
- Migrasi disematkan ke binary Core. Terapkan hanya melalui runner migrasi yang didokumentasikan dan URL basis data yang dikonfigurasi secara eksplisit.
- Jangan pernah mengedit migrasi yang sudah diterapkan atau menghapus/membuat ulang basis data, role, skema, atau data pengguna yang ada sebagai bagian dari pengembangan rutin.
- Tes integrasi PostgreSQL bersifat opt-in dan wajib menggunakan basis data pengembangan/pengujian khusus; harness harus mengisolasi skema tesnya.

## Pengujian dan pelaporan

- Tambahkan atau perbarui tes untuk perilaku yang diubah.
- Utamakan tes unit yang tidak membutuhkan layanan eksternal. Tes PostgreSQL langsung dan smoke test provider eksternal harus tetap opt-in.
- Laporkan kategori validasi secara terpisah: tes unit, tes integrasi, tes E2E, dan verifikasi lingkungan langsung. Tes langsung yang dilewati bukan berarti verifikasi langsung berhasil.
- Periksa `git diff` untuk perubahan yang tidak terkait, penghapusan tidak sengaja, keluaran hasil generate, dan rahasia sebelum commit atau membuat PR.
- Jangan menyatakan kesiapan produksi hanya karena tes unit/build lokal lulus.

## Alur Git dan branch

- Gunakan branch fitur berumur pendek dan PR yang ditinjau:
  `feature/* -> develop -> staging -> main` (branch dokumentasi dapat memakai `docs/*`).
- Jangan push langsung ke `develop`, `staging`, atau `main`; gunakan Pull Request.
- Jangan force-push, reset branch bersama, menulis ulang riwayat, atau menjalankan pembersihan destruktif.
- Jangan menghapus berkas yang tidak terkait. Pertahankan berkas tata kelola (`SECURITY.md`, `.github/*`) kecuali tugas secara eksplisit mengubahnya.
- Lakukan commit hanya jika tugas secara eksplisit mengizinkan commit. Jaga cakupan commit tetap kecil dan pesannya deskriptif.

## Aturan keputusan dan keselamatan

- Jangan memperkenalkan Redis, Kafka, Kubernetes, message broker, service mesh, atau infrastruktur spekulatif lain tanpa kebutuhan yang terbukti dan persetujuan eksplisit.
- Minta persetujuan sebelum perubahan arsitektur besar, batas layanan baru, dependensi infrastruktur baru, migrasi yang merusak skema/data, atau perubahan framework/package manager.
- Jika dokumentasi dan implementasi tidak sesuai, periksa kode dan tes lalu koreksi dokumentasi; jangan mengikuti pernyataan lama secara membabi buta.
- Catat keputusan yang belum selesai dan prasyarat yang belum tersedia, jangan menebak.
