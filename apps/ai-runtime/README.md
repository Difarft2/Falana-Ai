# FALA AI Runtime

Python FastAPI Runtime untuk pemrosesan permintaan AI Falana.

## Fungsi saat ini

- Dikelola menggunakan `uv` dengan lingkungan virtual lokal proyek (Python 3.14).
- Membaca konfigurasi dari variabel lingkungan `FALA_AI_RUNTIME_*`. Saat dijalankan dari direktori ini, `pydantic-settings` juga memuat berkas `.env` lokal yang diabaikan Git; variabel lingkungan proses memiliki prioritas lebih tinggi. Lihat `.env.example`.
- Menyediakan log terstruktur JSON dan endpoint pemeriksaan kesehatan `/healthz`.
- Memiliki abstraksi penyedia AI, termasuk penyedia lokal `echo` dan penyedia kompatibel OpenAI (`openai_compatible`), beserta pemilihan rute, percobaan ulang terbatas, dan fallback.
- Menerima kebijakan penyedia non-rahasia dari Core dan mengambil kunci API hanya dari nama variabel lingkungan yang diizinkan.
- Tidak terhubung langsung ke PostgreSQL. Seluruh akses data persisten tetap menjadi tanggung jawab Go Core.
- Endpoint internal memerlukan `X-Internal-Service-Token`; layanan menolak permintaan jika token internal tidak dikonfigurasi.

## Batas tanggung jawab

Runtime memproses permintaan AI dan mengembalikan hasil atau kandidat memori. Runtime tidak menentukan kebijakan persistensi akhir, tidak mengelola autentikasi pemilik, dan tidak mengakses basis data Core.

## Menjalankan

```bash
cd apps/ai-runtime
uv sync
uv run pytest
uv run ruff check .
uv run fala-ai-runtime
```

Lihat [Panduan Pengembangan Lokal](../../docs/development/setup.md) untuk konfigurasi dan alur integrasi dengan Core.
