# ADR 0001 — Modular Monolith dan Fondasi Lokal

- **Status:** Diterima
- **Tanggal:** 29 Desember 2026

## Konteks

FALA membutuhkan fondasi lokal yang mudah dipelihara. Runtime AI perlu berkembang bersama orkestrator pusat tanpa memperkenalkan kompleksitas sistem terdistribusi terlalu dini.

## Keputusan

- Gunakan **modular monolith** dengan Go (`apps/core`) sebagai orkestrator, pemilik domain, dan satu-satunya komponen yang mengakses PostgreSQL.
- Tempatkan lapisan AI pada proses Python terpisah (`apps/ai-runtime`) untuk kompatibilitas ekosistem AI. Komunikasi dilakukan melalui kontrak eksplisit, bukan akses basis data bersama.
- Gunakan dashboard Vue 3 + Vite berbentuk SPA (`apps/dashboard`) dan pertahankan komponen UI TailAdmin yang diperlukan.
- Gunakan pnpm workspace pada root untuk dashboard dan paket JavaScript/TypeScript yang diperlukan.
- Gunakan `uv` dengan virtual environment Python 3.14 lokal untuk Runtime.
- Gunakan PostgreSQL 18.7 native untuk pengembangan lokal. Jangan menambahkan container, Redis, Kafka, Kubernetes, atau infrastruktur lain tanpa kebutuhan nyata.
- Jangan memisahkan komponen menjadi layanan mandiri sebelum ada kebutuhan operasional yang membenarkannya.

## Konsekuensi

Pengembangan lokal terdiri dari satu proses Go, satu proses Python, frontend statis, dan satu basis data native. Batas komponen memungkinkan pemisahan di masa depan, tetapi saat ini tidak memerlukan service discovery, broker, atau transaksi terdistribusi. Topologi deployment tetap menjadi keputusan terbuka.
