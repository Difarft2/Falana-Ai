# Indeks Dokumentasi FALA

Direktori ini berisi dokumentasi publik Falana AI: implementasi saat ini, batas arsitektur, alur pengembangan, kontrol keamanan, keputusan teknis, dan celah validasi yang masih terbuka. Jangan menyimpan kredensial, data pribadi, atau catatan lokal privat di repositori.

## Arsitektur

- [Gambaran arsitektur](architecture/overview.md) — komponen sistem, tanggung jawab, batas kepercayaan, dan cakupan penerapan saat ini.
- [Batas modul Core](architecture/core-modules.md) — struktur Modular Monolith Go dan aturan dependensi.
- [Tahap 3 — Kontrak sistem, API, dan perilaku](architecture/STAGE-3-SYSTEM-API-BEHAVIORAL-CONTRACTS.md) — kontrak komponen, batas API, autentikasi pemilik, keamanan, dan aturan companion.
- [Tahap 4 — Arsitektur domain dan data](architecture/STAGE-4-DOMAIN-DATA-ARCHITECTURE.md) — kepemilikan domain, entitas logis, relasi, dan batas persistensi.

## Keputusan arsitektur

- [ADR 0001 — Modular Monolith dan fondasi lokal](decisions/0001-modular-monolith-and-local-foundation.md)
- [ADR 0002 — Integrasi templat Dashboard](decisions/0002-dashboard-template-integration.md)

## Pengembangan

- [Persiapan pengembangan lokal](development/setup.md)
- [Status implementasi](development/implementation-status.md) — fitur yang sudah diterapkan dan status pengujian unit, integrasi, E2E, serta validasi langsung.
- [Inventaris integrasi templat Dashboard](development/dashboard.md)

## Keamanan dan audit

- [Dasar keamanan](security/security-baseline.md)
- [Laporan audit integrasi](audit/integration-audit-report.md)
- [Audit fondasi Tahap 1](audit/phase-1-audit.md) — laporan historis; bukan gambaran kondisi kode terkini.

## Aturan dokumentasi

- Catat status implementasi berdasarkan kode yang benar-benar tersedia, sertakan tanggal atau versi bila relevan.
- Bedakan rancangan konseptual dari tabel yang benar-benar dibuat oleh migrasi.
- Jangan menyebut adapter platform, deployment, atau CI/CD sebagai fitur yang sudah diterapkan jika belum tersedia.
- Jangan memasukkan `docs/PERSONALITY_SPEC.md`, kredensial, data pribadi, atau catatan lokal privat ke repositori.
