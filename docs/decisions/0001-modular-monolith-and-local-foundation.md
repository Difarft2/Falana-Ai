# ADR 0001 — Modular Monolith dan Fondasi Lokal

- **Status:** Diterima
- **Tanggal:** 29 Desember 2026

## Konteks

FALA membutuhkan fondasi lokal yang mudah dipelihara, sehingga AI Runtime dapat berkembang berdampingan dengan pusat orkestrasi tanpa memperkenalkan kompleksitas sistem terdistribusi terlalu dini.

## Keputusan

- Gunakan **Modular Monolith** berpusat pada Go (`apps/core`) sebagai pusat orkestrasi, pemilik domain, dan satu-satunya komponen yang memiliki akses PostgreSQL.
- Tempatkan lapisan AI pada proses Python terpisah (`apps/ai-runtime`) agar kompatibel dengan ekosistem model/AI. Komunikasi dilakukan melalui kontrak eksplisit, bukan dengan berbagi akses basis data.
- Jadikan Dashboard sebagai SPA statis Vue 3 + Vite (`apps/dashboard`) dan pertahankan komponen UI TailAdmin Vue yang dapat digunakan ulang.
- Gunakan pnpm workspace di akar repositori untuk Dashboard dan paket JavaScript/TypeScript mendatang.
- Gunakan `uv` dengan lingkungan virtual Python 3.14 lokal proyek untuk AI Runtime.
- Gunakan PostgreSQL native untuk pengembangan lokal. Jangan menambahkan container, Redis, Kafka, Kubernetes, atau infrastruktur lain tanpa kebutuhan yang terbukti.
- Jangan memisahkan komponen menjadi layanan independen sebelum tekanan operasional benar-benar membutuhkannya.

## Konsekuensi

- Pengembangan lokal sederhana: satu proses Go, satu proses Python, satu frontend statis, dan satu basis data native.
- Pemisahan layanan di masa depan tetap memungkinkan karena batas tanggung jawab sudah eksplisit, tetapi saat ini belum ada service discovery, sistem antrean terdistribusi, atau transaksi terdistribusi.
- Topologi deployment (containerisasi, reverse proxy, dan pengelolaan proses) masih menjadi keputusan terbuka.
