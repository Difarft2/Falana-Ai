# Dokumentasi Falana AI

Dokumentasi ini menjelaskan tujuan produk, arsitektur, batas komponen, cara menjalankan FALA, status implementasi, keputusan desain, dan aturan keamanan.

FALA adalah AI companion pribadi dengan filosofi **Friend First, Assistant Second**. Seluruh dokumen harus membedakan fitur yang telah diterapkan, rancangan yang disepakati, dan pekerjaan yang masih direncanakan.

## Mulai dari sini

1. [README utama](../README.md) — tujuan dan gambaran proyek.
2. [Gambaran Arsitektur](architecture/overview.md) — komponen dan alur komunikasi.
3. [Status Implementasi](development/implementation-status.md) — fitur dan hasil validasinya.
4. [Panduan Pengembangan Lokal](development/setup.md) — cara menjalankan layanan.

## Arsitektur

- [Gambaran Arsitektur](architecture/overview.md) — tanggung jawab komponen dan batas kepercayaan.
- [Batas Modul Core](architecture/core-modules.md) — struktur Go Core dan aturan dependensi.
- [Stage 3 — Kontrak Sistem, API, dan Perilaku](architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md) — komunikasi, autentikasi, percakapan, memori, kepribadian, perilaku, dan tugas.
- [Stage 4 — Arsitektur Domain dan Data](architecture/STAGE-4-DOMAIN-DATA-ARCHITECTURE.md) — kepemilikan domain, entitas logis, hubungan, dan persistensi.

## Keputusan arsitektur

- [ADR 0001 — Modular Monolith dan Fondasi Lokal](decisions/0001-modular-monolith-and-local-foundation.md).
- [ADR 0002 — Integrasi Template Dashboard](decisions/0002-dashboard-template-integration.md).

## Pengembangan

- [Panduan Pengembangan Lokal](development/setup.md).
- [Status Implementasi](development/implementation-status.md).
- [Integrasi Template Dashboard](development/dashboard.md).

## Keamanan dan audit

- [Baseline Keamanan](security/security-baseline.md).
- [Kebijakan Keamanan](../SECURITY.md).
- [Audit Integrasi dan Keamanan](audit/integration-audit-report.md) — laporan pada tanggal yang disebutkan di dalamnya.
- [Audit Penyelarasan Fondasi Tahap 1](audit/phase-1-audit.md) — catatan historis, bukan status terkini.

## Aturan pemeliharaan

- Gunakan Bahasa Indonesia untuk penjelasan, judul, dan panduan. Nama teknologi, API, kode, variabel, serta istilah baku dapat tetap dalam bahasa aslinya.
- Jangan menyatakan rancangan sebagai fitur yang sudah diterapkan.
- Jangan menyebut tes yang dilewati sebagai tes berhasil.
- Pisahkan hasil unit, integrasi, E2E, dan verifikasi langsung.
- Jika dokumentasi berbeda dari kode dan tes, periksa implementasi lalu perbarui dokumentasi.
- Tandai laporan lama sebagai historis.
- Jangan memasukkan `docs/PERSONALITY_SPEC.md`, kredensial, data pribadi, atau catatan lokal privat ke repositori publik.
