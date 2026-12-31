# Panduan Pengembangan Lokal

Panduan ini menjelaskan cara menjalankan FALA pada mesin pengembangan. Repositori tidak membuat klaster PostgreSQL baru dan tidak mengubah konfigurasi server basis data secara otomatis.

## 1. Prasyarat

Gunakan versi yang dinyatakan toolchain dan lockfile. Baseline lingkungan yang tercatat pada pemeriksaan terakhir:

| Alat | Versi tercatat |
|---|---|
| Go | 1.27.5 |
| Python | 3.14.10 |
| Node.js | 22.24.0 |
| pnpm | 12.28.0 |
| uv | 0.13.15 |
| PostgreSQL | 18.7 native |
| Docker | 29.10.2 (tidak diperlukan) |

Gunakan **pnpm**, bukan npm atau yarn, untuk pekerjaan JavaScript/TypeScript.

## 2. PostgreSQL

Repositori tidak memasang PostgreSQL, menginisialisasi klaster, atau mengubah konfigurasi server. PostgreSQL native diharapkan berjalan pada port 5432.

Periksa role dan basis data sebagai administrator sebelum membuat apa pun:

```sql
SELECT rolname, rolsuper, rolcanlogin
FROM pg_roles WHERE rolname = 'fala_app';

SELECT datname, pg_get_userbyid(datdba) AS owner
FROM pg_database WHERE datname = 'fala';
```

Jika belum tersedia, gunakan role aplikasi non-superuser:

```sql
CREATE ROLE fala_app NOSUPERUSER NOCREATEDB NOCREATEROLE LOGIN;
\\password fala_app
CREATE DATABASE fala OWNER fala_app;
```

Nama `fala_app` dan `fala` hanya contoh. Jika objek sudah ada, periksa pemilik dan atributnya; jangan menghapus atau membuat ulang objek yang telah digunakan. Jangan gunakan superuser `postgres` untuk koneksi aplikasi.

## 3. Konfigurasi dan menjalankan Go Core

Core membaca variabel dari environment proses dan **tidak memuat `.env` otomatis**.

```bash
cd apps/core
cp .env.example .env
# Edit .env secara lokal, lalu ekspor:
set -a
. ./.env
set +a
```

Variabel penting: `FALA_ENV`, `FALA_HTTP_ADDR` (bawaan `127.0.0.1:8080`), `FALA_LOG_LEVEL`, `FALA_DATABASE_URL` (opsional untuk repositori in-memory lokal), `FALA_AI_RUNTIME_URL` (bawaan `http://127.0.0.1:8001`), `FALA_INTERNAL_SERVICE_TOKEN`, `FALA_COOKIE_SECURE`, `FALA_TASK_WORKER_ENABLED`, dan `FALA_TASK_TIMEOUT_SECONDS`.

Karakter khusus dalam kata sandi URL koneksi harus di-URL-encode, misalnya `@` menjadi `%40`. Jangan menulis kredensial di dokumentasi atau riwayat shell.

Dengan environment sudah dimuat:

```bash
go run ./cmd/fala-migrate
go run ./cmd/fala-core
```

Periksa layanan:

```bash
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/readyz
```

`/healthz` adalah liveness dan tidak bergantung pada PostgreSQL. `/readyz` mengembalikan 503 jika URL belum diatur atau basis data tidak tersedia, dan 200 jika basis data sehat.

## 4. Menjalankan AI Runtime

```bash
cd apps/ai-runtime
uv sync
uv run pytest
uv run ruff check .
uv run fala-ai-runtime
```

Runtime menggunakan Python 3.14 dan `uv.lock`. Konfigurasi `FALA_AI_RUNTIME_*` dapat berasal dari environment atau `.env` lokal yang dimuat `pydantic-settings`; environment proses memiliki prioritas.

`GET /healthz` tersedia pada `127.0.0.1:8001`. Endpoint `/v1/*` dan `/internal/*` memerlukan `X-Internal-Service-Token` yang cocok dengan `FALA_INTERNAL_SERVICE_TOKEN`. Jika token kosong, permintaan ditolak. UI dokumentasi API dinonaktifkan secara default dan hanya diaktifkan dengan `FALA_AI_RUNTIME_DOCS_ENABLED=true`.

Jika `FALA_AI_RUNTIME_PROVIDERS` kosong, penyedia lokal deterministik `echo` digunakan. Kebijakan penyedia dari Core hanya memuat metadata non-rahasia. Runtime mengambil kunci API dari variabel environment yang ditunjuk `api_key_env`, dengan pola `FALA_PROVIDER_[A-Z0-9_]+`.

## 5. Menjalankan Dashboard

Dari root repositori:

```bash
pnpm install
pnpm dev:dashboard
```

Validasi:

```bash
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build
```

Dashboard dapat dijalankan dari direktori aplikasinya setelah dependensi workspace terpasang:

```bash
cd apps/dashboard
pnpm dev
pnpm build
```

Klien API menggunakan origin sama `/api/v1`; Vite meneruskan `/api` ke `http://127.0.0.1:8080`. Tidak diperlukan variabel environment frontend. Jalankan Runtime dan Core terlebih dahulu. Kunjungan pertama mengarahkan pemilik ke `/setup` untuk membuat PIN.

Skrip lint hanya memeriksa, tidak menjalankan `--fix`. Perbaikan otomatis secara eksplisit dapat dijalankan dengan `pnpm --dir apps/dashboard exec eslint . --fix`.

## 6. E2E Core dan Runtime

Jalankan Runtime dan Core dengan nilai `FALA_INTERNAL_SERVICE_TOKEN` yang sama, lalu:

```bash
cd apps/core
go test -tags=e2e ./internal/app -run TestE2EPhase8FlowWithRealRuntime -v
```

## 7. Tes integrasi PostgreSQL

Tes di `apps/core/internal/integration` bersifat opt-in melalui build tag `integration` dan `FALA_TEST_DATABASE_URL`. Setiap tes membuat skema unik `fala_it_*`, menjalankan migrasi pada skema tersebut, lalu menghapus hanya skema miliknya.

```bash
cd apps/core
FALA_TEST_DATABASE_URL='postgres://fala_app:<password>@127.0.0.1:5432/fala_test?sslmode=disable' \
go test -tags=integration ./internal/integration -v
```

Jika variabel tidak tersedia, tes dilewati. Jangan arahkan harness ke basis data produksi.

## 8. Validasi lengkap

```bash
pnpm install --frozen-lockfile
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build

cd apps/core
gofmt -l .
go vet ./...
go test ./...
go build ./...

cd apps/ai-runtime
uv run pytest
uv run ruff check .
uv lock --check
```

## 9. Pemecahan masalah

- `pnpm install` memerlukan skrip build `esbuild` yang diizinkan di `pnpm-workspace.yaml`.
- Rantai dependensi klien tes FastAPI dapat menampilkan peringatan deprecasi Starlette terkait `httpx`/`httpx2`; periksa kembali saat dukungan upstream berubah.
- Jika `/readyz` menyatakan basis data belum dikonfigurasi, pastikan variabel telah diekspor ke proses Core.
- Jika Runtime menolak permintaan, pastikan token Core dan Runtime sama serta tidak kosong.
