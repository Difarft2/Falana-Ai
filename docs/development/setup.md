# Panduan Pengembangan Lokal

## Prasyarat

Versi yang pernah digunakan pada lingkungan pengembangan:

| Perangkat | Versi |
|---|---|
| Go | 1.27.5 |
| Python | 3.14.10 |
| Node.js | 22.24.0 |
| pnpm | 12.28.0 |
| uv | 0.13.15 |
| PostgreSQL | 18.7 (layanan native) |
| Docker | 29.10.2 (tidak diperlukan oleh fondasi ini) |

Jangan gunakan npm atau yarn untuk memasang dependensi JavaScript. Gunakan pnpm.

## PostgreSQL

Repositori tidak memasang PostgreSQL, menginisialisasi klaster, atau mengubah konfigurasi PostgreSQL. Repositori juga tidak mengasumsikan bahwa role atau basis data FALA sudah tersedia. PostgreSQL native diharapkan berjalan lokal pada port 5432.

### Status pemeriksaan lingkungan sebelumnya

Pada 29 Desember 2026, layanan native terdeteksi aktif dan menerima koneksi. Namun, sesi shell saat pemeriksaan tidak memiliki hak/kredensial yang cukup untuk memeriksa role dan basis data. Hal ini tidak membuktikan apakah role atau basis data FALA sudah ada.

### Periksa role dan basis data

Jalankan sebagai administrator PostgreSQL. Periksa keadaan saat ini sebelum membuat atau mengubah objek apa pun:

```sql
SELECT rolname, rolsuper, rolcanlogin
FROM pg_roles
WHERE rolname = 'fala_app';

SELECT datname, pg_get_userbyid(datdba) AS owner
FROM pg_database
WHERE datname = 'fala';
```

### Buat jika memang belum tersedia

Gunakan role aplikasi khusus non-superuser. Jangan gunakan superuser `postgres` untuk koneksi aplikasi sehari-hari. Atur kata sandi secara interaktif dengan `\password`; jangan menulis kata sandi asli di SQL, dokumentasi, atau riwayat shell.

```sql
CREATE ROLE fala_app NOSUPERUSER NOCREATEDB NOCREATEROLE LOGIN;
\password fala_app
CREATE DATABASE fala OWNER fala_app;
```

Jika role/basis data sudah ada, periksa atribut dan pemiliknya lalu biarkan tetap ada kecuali perubahan memang diperlukan. Jangan pernah menghapus atau membuat ulang objek yang sudah ada. Nama `fala_app` dan `fala` hanyalah contoh; gunakan nama lokal yang telah disetujui jika berbeda.

## Konfigurasi lingkungan Go Core

Go Core hanya membaca variabel lingkungan proses dan **tidak memuat berkas `.env` secara otomatis**. Buat berkas lokal dari templat:

```bash
cd apps/core
cp .env.example .env
```

Edit `.env` secara lokal, lalu muat variabelnya sebelum menjalankan Core atau migrasi:

```bash
set -a
. ./.env
set +a
```

Alternatifnya, ekspor variabel secara langsung. Karakter khusus dalam kata sandi URL harus di-URL-encode (misalnya `@` menjadi `%40`). Jangan commit berkas `.env` asli dan jangan mencetak kredensial ke log.

Jalankan migrasi dan Core:

```bash
cd apps/core
go run ./cmd/fala-migrate
go run ./cmd/fala-core
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/readyz
```

Arti status endpoint:
- `/healthz` adalah liveness dan mengembalikan `200` tanpa bergantung pada PostgreSQL.
- Jika `FALA_DATABASE_URL` tidak diatur, `/readyz` mengembalikan `503` dengan status basis data belum dikonfigurasi.
- Jika URL diatur tetapi basis data tidak dapat dijangkau, Core tetap dapat berjalan dan `/readyz` mengembalikan `503`.
- Jika basis data dapat dijangkau, `/readyz` mengembalikan `200`. Ini belum membuktikan seluruh migrasi sudah diterapkan.

## Dashboard

Dashboard merupakan anggota pnpm workspace. Pasang dependensi dan jalankan dari akar repositori:

```bash
pnpm install
pnpm dev:dashboard
pnpm build:dashboard
pnpm typecheck:dashboard
pnpm lint:dashboard
```

Dashboard juga dapat dijalankan dari direktori sendiri setelah dependensi workspace terpasang:

```bash
cd apps/dashboard
pnpm dev
pnpm build
```

Skrip lint hanya memeriksa (tanpa `--fix`). Jalankan ESLint dengan `--fix` hanya jika memang ingin menerapkan perbaikan otomatis.

Klien API Dashboard menggunakan `/api/v1` pada origin yang sama. Saat pengembangan, Vite meneruskan `/api` ke `http://127.0.0.1:8080`. Tidak diperlukan variabel lingkungan frontend. Jalankan Runtime dan Core terlebih dahulu, kemudian buka Dashboard. Kunjungan pertama akan diarahkan ke `/setup` untuk membuat PIN pemilik.

## Go Core

```bash
cd apps/core
go vet ./...
go test ./...
go build ./...
go run ./cmd/fala-core
```

Konfigurasi dibaca dari lingkungan proses (lihat `apps/core/.env.example`):

- `FALA_ENV` (default `local`)
- `FALA_HTTP_ADDR` (default `127.0.0.1:8080`)
- `FALA_LOG_LEVEL` (default `info`)
- `FALA_DATABASE_URL` (opsional; tanpa nilai ini Core memakai repository memori untuk pengembangan lokal dan readiness menyatakan basis data belum dikonfigurasi)
- `FALA_AI_RUNTIME_URL` (default `http://127.0.0.1:8001`)
- `FALA_INTERNAL_SERVICE_TOKEN` (token internal bersama; permintaan ditolak jika kosong)
- `FALA_COOKIE_SECURE` (default lokal `false`; atur `true` di belakang HTTPS)
- `FALA_TASK_WORKER_ENABLED` (default `true`)
- `FALA_TASK_TIMEOUT_SECONDS` (default `45`, rentang 1–600 detik; pastikan wiring service menerapkan nilai ini)

Migrasi memerlukan `FALA_DATABASE_URL` di lingkungan proses:

```bash
go run ./cmd/fala-migrate
```

## Python AI Runtime

```bash
cd apps/ai-runtime
uv sync
uv run pytest
uv run ruff check .
uv run fala-ai-runtime
```

Proyek memakai virtual environment lokal dengan Python 3.14 dan lockfile `uv.lock`. Pengaturan dibaca dari variabel `FALA_AI_RUNTIME_*` dan, jika Runtime dijalankan dari `apps/ai-runtime`, berkas `.env` lokal yang dimuat `pydantic-settings`. Variabel proses memiliki prioritas lebih tinggi.

Runtime menyediakan `GET /healthz` pada `127.0.0.1:8001`. Endpoint `/v1/*` dan `/internal/*` memerlukan `X-Internal-Service-Token` yang cocok dengan `FALA_INTERNAL_SERVICE_TOKEN`; permintaan ditolak jika token kosong. UI dokumentasi dinonaktifkan kecuali `FALA_AI_RUNTIME_DOCS_ENABLED=true`.

Pengaturan tambahan antara lain:
- `FALA_AI_RUNTIME_PROVIDER_TIMEOUT_SECONDS` (default 30; maksimum 120)
- `FALA_AI_RUNTIME_PROVIDER_MAX_ATTEMPTS` (default 2; rentang 1–4)
- `FALA_AI_RUNTIME_PROVIDER_RETRY_BACKOFF_SECONDS` (default 0.05)
- `FALA_AI_RUNTIME_PROVIDER_MAX_RETRY_AFTER_SECONDS` (default 30; rentang 0–300)
- `FALA_AI_RUNTIME_MAX_HISTORY_MESSAGES` (default 40; rentang 1–200)

Nama variabel kunci API penyedia harus memakai awalan `FALA_PROVIDER_` dan huruf kapital, angka, atau garis bawah setelah awalan tersebut. Kebijakan penyedia dikirim oleh Core sebagai metadata non-rahasia. Runtime mengambil kunci dari variabel lingkungan yang dirujuk; jangan menyimpan kunci API literal di JSON provider, payload permintaan, atau repositori.

Provider default adalah `echo` jika `FALA_AI_RUNTIME_PROVIDERS` kosong. Jika Core memiliki kebijakan penyedia, kebijakan non-rahasia tersebut dikirim pada setiap permintaan chat dan digunakan untuk membangun registry routing Runtime.

Smoke test langsung OpenAI-compatible bersifat opsional dan dilewati jika konfigurasi tidak tersedia:

```bash
cd apps/ai-runtime
FALA_LIVE_PROVIDER_BASE_URL='https://provider.example/v1' \
FALA_LIVE_PROVIDER_MODEL='nama-model' \
FALA_PROVIDER_LIVE_KEY='<kunci-dari-operator>' \
uv run pytest tests/test_live_smoke.py -v
```

Untuk E2E, jalankan Runtime dan Core dengan nilai `FALA_INTERNAL_SERVICE_TOKEN` yang sama, lalu:

```bash
cd apps/core
go test -tags=e2e ./internal/app -run TestE2EPhase8FlowWithRealRuntime -v
```

## Harness integrasi PostgreSQL

Pengujian Go di `apps/core/internal/integration` bersifat opt-in dan memerlukan build tag `integration` serta `FALA_TEST_DATABASE_URL` yang menunjuk ke basis data pengembangan/pengujian. Setiap pengujian membuat skema `fala_it_*` yang unik, menerapkan migrasi di skema itu, lalu hanya menghapus skemanya sendiri.

```bash
cd apps/core
FALA_TEST_DATABASE_URL='postgres://fala_app:<kata-sandi>@127.0.0.1:5432/fala_test?sslmode=disable' \
go test -tags=integration ./internal/integration -v
```

Jika `FALA_TEST_DATABASE_URL` tidak diatur, pengujian akan dilewati. Jangan jalankan harness ini terhadap basis data produksi.

## Ringkasan validasi

```bash
# Dashboard
pnpm install --frozen-lockfile
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build

# Go Core
cd apps/core && gofmt -l . && go vet ./... && go test ./... && go build ./...

# Python Runtime
cd apps/ai-runtime && uv run pytest && uv run ruff check . && uv lock --check
```

## Catatan pemecahan masalah

- `pnpm install` memerlukan izin skrip build `esbuild`; pengaturan ini tercatat di `pnpm-workspace.yaml`.
- Rangkaian tes Python dapat menampilkan peringatan deprecation dari Starlette terkait `httpx` dan `httpx2`. Tinjau kembali saat dukungan upstream stabil.
