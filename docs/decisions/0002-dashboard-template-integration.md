# ADR 0002 — Integrasi Template Dashboard

- **Status:** Diterima
- **Tanggal:** 29 Desember 2026

## Konteks

FALA membutuhkan fondasi dashboard Vue 3 dengan Tailwind CSS 4, tema, navigasi, formulir, tabel, dialog, dan komponen aksesibel. TailAdmin menyediakan template Vue gratis berlisensi MIT, tetapi menyertakan halaman demo, data palsu, skrip npm, dan `package-lock.json`.

## Keputusan

- Integrasikan sumber TailAdmin Vue dengan menyalin kode ke `apps/dashboard`, tanpa metadata `.git` atau submodule.
- Sumber yang diperiksa: commit `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce`, versi `2.5.1` pada `main`; saat pemeriksaan belum ada rilis/tag GitHub.
- Pertahankan `apps/dashboard/LICENSE` (MIT, Copyright 2026 TailAdmin) dan atribusi pada README serta dokumentasi.
- Pertahankan komponen UI, layout, sidebar, navigasi, tema, composable, ikon, formulir, tabel, dialog, dan pembungkus bersama yang dapat digunakan ulang.
- Hapus halaman demo, data palsu, dan aset contoh yang tidak diperlukan.
- Ganti branding TailAdmin dengan identitas FALA tanpa menghapus atribusi lisensi.
- Gunakan pnpm; hapus `package-lock.json` dan gunakan `pnpm-lock.yaml` pada root workspace.
- Hapus dependensi yang terbukti tidak lagi digunakan setelah halaman demo dibuang.

## Konsekuensi

FALA memperoleh fondasi UI tanpa konten demo. Sebagian komposisi demo ikut dihapus, sedangkan komponen dasar `src/components/ui/**` tetap tersedia. Pembaruan dari upstream harus ditinjau manual. Batas versi Vite 6 dan TypeScript 5.7 dipertahankan demi kompatibilitas template yang diperiksa dan dijelaskan di [dokumentasi dashboard](../development/dashboard.md).
