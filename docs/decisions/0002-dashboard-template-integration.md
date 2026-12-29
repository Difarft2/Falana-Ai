# ADR 0002 — Integrasi Templat Dashboard

- **Status:** Diterima
- **Tanggal:** 29 Desember 2026

## Konteks

FALA membutuhkan fondasi admin Vue 3 yang dapat digunakan ulang, dengan Tailwind CSS 4, tema, navigasi, formulir, tabel, dialog, dan komponen aksesibel. TailAdmin menyediakan templat Vue gratis berlisensi MIT, tetapi menyertakan halaman demo bisnis, data palsu, skrip npm, dan `package-lock.json`.

## Keputusan

- Integrasikan templat TailAdmin Vue (`https://github.com/TailAdmin/vue-tailwind-admin-dashboard`) dengan menyalin sumber ke `apps/dashboard`, tanpa metadata `.git` atau submodule.
- Sumber yang diperiksa: commit `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce`, versi paket `2.5.1` pada branch `main`; saat pemeriksaan tidak tersedia rilis GitHub bertag.
- Pertahankan `apps/dashboard/LICENSE` (MIT, Hak Cipta 2026 TailAdmin) dan atribusi di `apps/dashboard/README.md` serta dokumentasi.
- Pertahankan komponen UI, layout, navigasi/sidebar, sistem tema, composable, ikon, formulir, tabel, dialog, dan pembungkus bersama yang dapat digunakan ulang.
- Hapus halaman demo, data bisnis palsu, dan aset contoh yang tidak digunakan. Gunakan daftar notifikasi kosong dan judul workspace netral, bukan pengguna atau notifikasi fiktif.
- Ganti branding TailAdmin dengan logo dan metadata FALA tanpa menghapus atribusi.
- Pindahkan pengelolaan dependensi ke pnpm; hapus `package-lock.json` dan gunakan `pnpm-lock.yaml` di akar workspace.
- Hapus dependensi yang terbukti tidak digunakan setelah halaman demo dihapus (grafik, kalender, peta, date picker, Sass, plugin Tailwind yang tidak digunakan, dan sebagainya).

## Konsekuensi

- FALA memperoleh fondasi UI yang kaya tanpa membawa halaman demo yang tidak diperlukan.
- Beberapa komposisi reusable khusus demo ikut dihapus bersama folder halamannya; primitive dasar di `src/components/ui/**` tetap tersedia.
- Pembaruan templat upstream harus ditinjau secara manual saat menyinkronkan komponen UI.
- Batas versi templat (misalnya Vite 6 dan TypeScript 5.7) dipertahankan demi kompatibilitas dan dijelaskan di `docs/development/dashboard.md`.
