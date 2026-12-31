# FALA AI Runtime

## Peran

AI Runtime adalah layanan Python untuk pemrosesan permintaan AI dan integrasi penyedia/model. Runtime berkomunikasi dengan Go Core melalui HTTP internal yang terautentikasi.

Runtime bukan pemilik data FALA: tidak boleh terhubung langsung ke PostgreSQL, mengelola autentikasi pemilik, atau memutuskan penyimpanan memori permanen.

## Tanggung jawab

- Menyusun konteks dan permintaan untuk model AI.
- Memilih penyedia/model berdasarkan kebijakan non-rahasia dari Core.
- Mengambil kredensial penyedia dari environment Runtime.
- Menjalankan inferensi dengan timeout, retry, dan fallback terbatas.
- Menormalisasi hasil model dan error penyedia.
- Mengusulkan kandidat memori; Core tetap memutuskan penyimpanan.
- Menghasilkan log terstruktur dengan redaksi data sensitif.

## Teknologi

Python 3.14, FastAPI, Uvicorn, Pydantic Settings, HTTPX, dan `uv`.

## Menjalankan

```bash
cd apps/ai-runtime
uv sync
uv run pytest
uv run ruff check .
uv run fala-ai-runtime
```

Konfigurasi memakai `FALA_AI_RUNTIME_*`. Jika dijalankan dari direktori ini, `pydantic-settings` juga memuat `.env` lokal yang diabaikan Git; environment proses lebih utama.

## Autentikasi dan endpoint

- `GET /healthz` tersedia untuk pemeriksaan kesehatan.
- Endpoint `/v1/*` dan `/internal/*` memerlukan `X-Internal-Service-Token`.
- Token harus cocok dengan `FALA_INTERNAL_SERVICE_TOKEN`; jika tidak tersedia, permintaan ditolak.
- UI dokumentasi API dinonaktifkan secara default dan hanya diaktifkan melalui konfigurasi eksplisit.

## Penyedia model dan rahasia

Kebijakan penyedia dari Core tidak memuat nilai rahasia. Runtime mengambil kunci API melalui nama variabel environment tervalidasi dengan pola `FALA_PROVIDER_[A-Z0-9_]+`. Jangan menulis kunci API ke payload, konfigurasi yang dicommit, atau log.

Lihat [Panduan Pengembangan Lokal](../../docs/development/setup.md), [Kontrak Stage 3](../../docs/architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md), dan [Status Implementasi](../../docs/development/implementation-status.md).
