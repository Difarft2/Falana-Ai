# Falana AI (FALA)

**Falana AI** adalah proyek pendamping AI pribadi yang dibangun dengan arsitektur **Modular Monolith**: Go Core sebagai pusat kendali, Python AI Runtime untuk pemrosesan AI dan integrasi model, Vue Dashboard sebagai antarmuka, serta PostgreSQL sebagai basis data utama.

> **Status proyek:** fondasi inti dan beberapa fitur fase 2–8 sudah tersedia, tetapi proyek **belum siap produksi** dan belum mencakup seluruh visi FALA. Lihat [Status Implementasi](docs/development/implementation-status.md) untuk pemisahan fitur yang sudah ada, celah yang diketahui, dan validasi yang belum dilakukan.

## Arsitektur saat ini

- **Go Core (`apps/core`)** — pusat kendali, autentikasi pemilik, otorisasi, kebijakan domain, orkestrasi, pengelolaan tugas, API, dan satu-satunya komponen yang memiliki akses ke PostgreSQL.
- **Python AI Runtime (`apps/ai-runtime`)** — pemrosesan permintaan AI, pemilihan penyedia/model, percobaan ulang dan fallback terbatas, serta komunikasi internal yang diautentikasi. Runtime tidak mengakses basis data.
- **Vue Dashboard (`apps/dashboard`)** — antarmuka pemilik yang menggunakan API Core melalui `/api/v1`; bukan sumber aturan bisnis kedua.
- **PostgreSQL** — penyimpanan persisten yang hanya diakses oleh Core.

```text
Pemilik
  |
  v
Vue Dashboard -- HTTP /api/v1 --> Go Core (pusat kendali Modular Monolith)
                                      |       |
                                      |       +---- PostgreSQL
                                      |
                                      +---- HTTP internal terautentikasi ----> Python AI Runtime
                                                                                  |
                                                                                  +---- Penyedia model AI
```

## Kemampuan yang sudah tersedia

- Autentikasi pemilik menggunakan PIN Argon2id, pembatasan percobaan login, masa berlaku PIN, dan sesi berbasis basis data.
- Percakapan dan pesan dengan penyimpanan persisten melalui Core.
- Mesin memori permanen terpisah dari riwayat percakapan, termasuk revisi, relasi, deduplikasi, masa kedaluwarsa, klasifikasi sensitivitas, dan persetujuan pemilik.
- Fondasi identitas inti Fala yang tetap, profil kepribadian adaptif berversi, serta profil perilaku, jam tenang, jeda interaksi, batas frekuensi, dan evaluasi pemicu proaktif.
- Kebijakan penyedia/model AI dengan validasi konfigurasi, pemilihan rute, percobaan ulang, fallback, dan pencatatan percobaan.
- Antrean tugas latar belakang persisten dengan handler terdaftar, percobaan ulang, permintaan pembatalan, dan batas waktu eksekusi.
- Dashboard untuk autentikasi, percakapan, memori, kepribadian, perilaku, penyedia, tugas, serta status dan audit sistem.

## Batasan yang diketahui

Fitur berikut **belum dianggap selesai** hanya karena fondasinya sudah tersedia:

- Belum ada pengiriman pesan proaktif keluar atau penjadwal berkala yang mengantrekan pemeriksaan secara otomatis.
- Belum ada adapter WhatsApp, Telegram, atau Discord.
- Belum ada pengelola agen, sub-agen, graf izin agen, registri skill/plugin, maupun adapter agen eksternal seperti OpenCode.
- Belum ada alur unggah dan pemrosesan lampiran untuk gambar, dokumen, dan media lainnya.
- Pengujian browser end-to-end Dashboard belum dibuktikan.
- Pengujian integrasi PostgreSQL langsung dan panggilan langsung ke penyedia model eksternal masih memerlukan konfigurasi operator.
- Otomasi deployment dan alur CI belum tersedia.

## Struktur repositori

```text
.
├── AGENTS.md
├── apps/
│   ├── core/          # Go Core, kebijakan, API, dan akses PostgreSQL
│   ├── ai-runtime/    # Python FastAPI untuk pemrosesan AI
│   ├── dashboard/    # Vue 3 + Vite + TypeScript + Tailwind CSS
│   └── interfaces/   # Rencana adapter platform; belum diimplementasikan
├── packages/
│   ├── contracts/    # Kontrak bersama; dokumentasi/fondasi
│   └── shared/       # Utilitas bersama; dokumentasi/fondasi
├── infrastructure/  # Catatan infrastruktur dan konfigurasi mendatang
└── docs/             # Arsitektur, keputusan, pengembangan, keamanan, dan audit
```

## Teknologi utama

| Area | Teknologi |
|---|---|
| Core | Go, Chi, pgx, golang-migrate, `log/slog` |
| AI Runtime | Python, FastAPI, Uvicorn, `httpx`, pydantic-settings, `uv` |
| Dashboard | Vue 3, Vite, TypeScript, Tailwind CSS 4, Reka UI, pnpm |
| Basis data | PostgreSQL |

Versi terperinci mengikuti berkas toolchain dan lockfile yang tersimpan di repositori.

## Menjalankan secara lokal

Jalankan AI Runtime terlebih dahulu:

```bash
cd apps/ai-runtime
uv sync
uv run fala-ai-runtime
```

Jalankan Go Core setelah konfigurasi lingkungan disiapkan:

```bash
cd apps/core
go run ./cmd/fala-core
```

Jalankan Dashboard dari direktori utama repositori:

```bash
pnpm install
pnpm dev:dashboard
pnpm build:dashboard
```

Petunjuk lengkap, konfigurasi PostgreSQL, variabel lingkungan, dan langkah validasi tersedia di [Panduan Pengembangan Lokal](docs/development/setup.md). Core membaca variabel dari lingkungan proses dan tidak memuat berkas `.env` secara otomatis. Jangan pernah mengunggah kredensial atau berkas `.env` asli ke repositori.

## Validasi

Perintah validasi utama:

```bash
# Dashboard
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build

# Go Core
cd apps/core
gofmt -l .
go vet ./...
go test ./...
go build ./...

# AI Runtime
cd apps/ai-runtime
uv run pytest
uv run ruff check .
uv lock --check
```

Pengujian integrasi PostgreSQL menggunakan tag `integration` dan `FALA_TEST_DATABASE_URL`; pengujian akan dilewati jika basis data pengujian tidak dikonfigurasi. Pengujian E2E Core–Runtime yang tersedia menjalankan proses Python Runtime sungguhan, tetapi menggunakan repositori Core dalam memori. Karena itu, pengujian tersebut bukan bukti integrasi PostgreSQL langsung atau pengujian browser Dashboard.

## Dokumentasi

- [Indeks dokumentasi](docs/README.md)
- [Gambaran arsitektur](docs/architecture/overview.md)
- [Batas modul Core](docs/architecture/core-modules.md)
- [Kontrak sistem, API, dan perilaku — Tahap 3](docs/architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md)
- [Arsitektur domain dan data — Tahap 4](docs/architecture/STAGE-4-DOMAIN-DATA-ARCHITECTURE.md)
- [Status implementasi](docs/development/implementation-status.md)
- [Keputusan arsitektur (ADR)](docs/decisions/)
- [Panduan pengembangan lokal](docs/development/setup.md)
- [Integrasi templat Dashboard](docs/development/dashboard.md)
- [Dasar keamanan](docs/security/security-baseline.md)
- [Kebijakan keamanan](SECURITY.md)

## Alur branch dan rilis

Perubahan dikembangkan melalui branch singkat dan Pull Request yang ditinjau:

```text
feature/* -> develop -> staging -> main
```

- `develop`: integrasi pengembangan harian.
- `staging`: validasi kandidat rilis.
- `main`: riwayat rilis produksi.
- Jangan melakukan push langsung ke branch utama tersebut; gunakan Pull Request.

## Keamanan

Baca [SECURITY.md](SECURITY.md). Jangan pernah melakukan commit terhadap kata sandi, kunci API, token akses, hash PIN, data pribadi, atau berkas lingkungan asli.
