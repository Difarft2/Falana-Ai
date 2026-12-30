# Falana AI (FALA)

**Friend First, Assistant Second.**

Falana AI (FALA) adalah proyek AI companion pribadi yang dirancang untuk menjadi teman digital yang konsisten, memahami konteks, mengingat hal penting, dan membantu pemilik dalam aktivitas sehari-hari. FALA bukan sekadar chatbot tanya-jawab. Tujuannya adalah menghadirkan interaksi berkelanjutan melalui identitas, kepribadian, memori, dan perilaku yang dikelola sebagai bagian dari sistem.

## Apa itu FALA?

FALA menggunakan model AI yang sudah tersedia melalui penyedia model. Proyek ini **bukan proyek melatih atau melakukan fine-tuning model dari awal**. Fokus pengembangan berada pada lapisan sistem yang mengatur bagaimana model berinteraksi sebagai Fala.

- **Identitas inti:** fondasi karakter Fala yang dijaga tetap konsisten.
- **Kepribadian adaptif:** pengaturan gaya ekspresi, kehangatan, humor, nada bicara, dan interaksi dalam batas tervalidasi.
- **Memori permanen:** informasi jangka panjang yang dikelola terpisah dari riwayat percakapan.
- **Perilaku pendamping:** aturan bagaimana Fala merespons, menjaga kesinambungan, dan menjalankan kemampuan yang diizinkan.
- **Interaksi proaktif:** inisiatif berdasarkan pemicu dan izin yang jelas, bukan pemantauan tersembunyi.
- **Kendali pemilik:** autentikasi, izin, kebijakan penyimpanan, dan tugas diatur oleh Go Core.

Kepribadian Fala tidak hanya bergantung pada satu prompt. Identitas, konfigurasi, konteks, memori, dan aturan perilakunya dikelola oleh komponen sistem yang berbeda.

## Tujuan

1. Menjaga identitas dan kepribadian Fala tetap konsisten.
2. Mempertahankan konteks percakapan dan memori jangka panjang.
3. Memisahkan riwayat percakapan dari memori permanen.
4. Menyediakan dashboard untuk pengaturan kepribadian dan perilaku.
5. Mendukung beberapa penyedia/model AI tanpa mengikat sistem ke satu vendor.
6. Mengatur interaksi proaktif dengan izin, jam tenang, cooldown, dan batas frekuensi.
7. Menjadi fondasi integrasi platform komunikasi di masa mendatang.

## Arsitektur

FALA menggunakan **modular monolith** dengan satu Go Core, satu Python AI Runtime, Vue Dashboard, dan PostgreSQL.

```text
Pemilik
  |
  v
Vue Dashboard -- HTTP /api/v1 --> Go Core
                                  |-- autentikasi dan otorisasi
                                  |-- kebijakan domain dan orkestrasi
                                  |-- percakapan, memori, kepribadian, perilaku
                                  |-- tugas latar belakang dan audit
                                  |
                                  +-- PostgreSQL (akses hanya oleh Core)
                                  |
                                  +-- HTTP internal terautentikasi --> Python AI Runtime
                                                                         |-- pemrosesan konteks
                                                                         |-- perutean penyedia/model
                                                                         |-- inferensi dan normalisasi
                                                                         |-- usulan kandidat memori
                                                                         +-- Penyedia model AI
```

| Komponen | Teknologi | Tanggung jawab |
|---|---|---|
| Core | Go, Chi, pgx, golang-migrate | Pusat kendali, aturan bisnis, autentikasi, orkestrasi, akses basis data |
| AI Runtime | Python, FastAPI, Uvicorn, uv | Pemrosesan AI dan integrasi penyedia/model |
| Dashboard | Vue 3, Vite, TypeScript, Tailwind CSS 4 | Antarmuka pemilik |
| Penyimpanan | PostgreSQL | Data persisten; hanya Core yang mengaksesnya |

Runtime tidak terhubung langsung ke PostgreSQL. Dashboard juga tidak mengakses basis data atau melewati kebijakan Core.

## Kemampuan yang telah diterapkan

Fondasi dan kemampuan inti yang sudah tersedia meliputi autentikasi PIN satu pemilik, sesi, komunikasi internal Core–Runtime, pengelolaan percakapan, orkestrasi penyedia/model, memori permanen dengan persetujuan dan revisi, identitas inti dan profil kepribadian adaptif, profil perilaku pendamping, pemicu proaktif terbatas, antrean tugas latar belakang, dashboard pengelolaan, serta log terstruktur dengan redaksi data sensitif.

Status validasi, termasuk bagian yang belum diuji langsung, dijelaskan dalam [Status Implementasi](docs/development/implementation-status.md).

## Struktur repositori

```text
.
├── AGENTS.md
├── apps/
│   ├── core/           # Go Core dan PostgreSQL
│   ├── ai-runtime/     # Python FastAPI dan integrasi AI
│   ├── dashboard/      # Vue Dashboard
│   └── interfaces/     # Ruang adaptor platform masa depan
├── packages/
│   ├── contracts/      # Kontrak bersama jika diperlukan
│   └── shared/         # Utilitas bersama jika diperlukan
├── infrastructure/     # Catatan infrastruktur/deployment
└── docs/
    ├── architecture/   # Arsitektur, Stage 3, Stage 4
    ├── decisions/      # Keputusan arsitektur
    ├── development/    # Panduan dan status implementasi
    ├── security/       # Kebijakan keamanan
    └── audit/          # Laporan pemeriksaan
```

## Menjalankan secara lokal

Prasyarat mengikuti toolchain dan lockfile repositori: Go sesuai `apps/core/go.mod`, Python 3.14 + `uv`, Node.js 22 LTS + pnpm, dan PostgreSQL native yang sudah disiapkan pengembang. Repositori tidak membuat klaster PostgreSQL baru dan tidak mewajibkan Docker.

**1. AI Runtime**
```bash
cd apps/ai-runtime
uv sync
# Atur FALA_INTERNAL_SERVICE_TOKEN pada konfigurasi lokal.
uv run fala-ai-runtime
```

**2. Go Core** (terminal baru)
```bash
cd apps/core
cp .env.example .env
# Edit .env, kemudian ekspor variabel:
set -a && . ./.env && set +a
go run ./cmd/fala-migrate
go run ./cmd/fala-core
```

Jalankan migrasi hanya setelah URL basis data lokal diperiksa. Core tidak memuat `.env` secara otomatis.

**3. Dashboard** (terminal baru, dari root repositori)
```bash
pnpm install
pnpm dev:dashboard
```

Vite meneruskan `/api` ke Core pada `127.0.0.1:8080`. Panduan lengkap ada di [Panduan Pengembangan Lokal](docs/development/setup.md).

## Validasi

```bash
# Dashboard
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build

# Go
cd apps/core && gofmt -l . && go vet ./... && go test ./... && go build ./...

# Python
cd apps/ai-runtime && uv run pytest && uv run ruff check . && uv lock --check
```

Tes integrasi PostgreSQL dan uji live penyedia model membutuhkan kredensial operator. Tes yang dilewati bukan bukti verifikasi live berhasil.

## Dokumentasi

- [Indeks dokumentasi](docs/README.md)
- [Gambaran arsitektur](docs/architecture/overview.md)
- [Batas modul Core](docs/architecture/core-modules.md)
- [Stage 3 — Kontrak sistem, API, dan perilaku](docs/architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md)
- [Stage 4 — Arsitektur domain dan data](docs/architecture/STAGE-4-DOMAIN-DATA-ARCHITECTURE.md)
- [Status implementasi](docs/development/implementation-status.md)
- [Panduan setup lokal](docs/development/setup.md)
- [Integrasi dashboard](docs/development/dashboard.md)
- [Baseline keamanan](docs/security/security-baseline.md)
- [Keputusan arsitektur](docs/decisions/)
- [Laporan audit](docs/audit/)

## Batasan yang diketahui

Adaptor WhatsApp/Telegram/Discord, deployment produksi, reverse proxy publik, dan CI/CD belum termasuk implementasi saat ini. PostgreSQL langsung dan penyedia LLM eksternal masih memerlukan verifikasi dengan kredensial operator. Kesiapan produksi tidak dapat disimpulkan hanya dari build dan unit test.

## Alur cabang

`feature/*` atau `docs/*` → `develop` → `staging` → `main`. Gunakan pull request; jangan push langsung ke cabang bersama.

## Keamanan

Jangan commit kata sandi, PIN/hash PIN, token, kunci API, kredensial basis data, berkas `.env` asli, atau data pribadi. Baca [Kebijakan Keamanan](SECURITY.md).
