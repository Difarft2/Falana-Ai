# Integrasi Template Dashboard

## Atribusi dan lisensi

- Sumber: [TailAdmin Vue Free](https://github.com/TailAdmin/vue-tailwind-admin-dashboard).
- Commit yang diperiksa: `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce` pada `main`, 23 Desember 2026.
- Versi paket sumber: `2.5.1`.
- Saat pemeriksaan belum ada tag/rilis GitHub; cabang `main` digunakan sebagai sumber stabil yang diperiksa.
- Lisensi MIT dan pemberitahuan hak cipta asli dipertahankan di `apps/dashboard/LICENSE`.

Branding TailAdmin diganti dengan identitas FALA pada logo, favicon, metadata, dan teks antarmuka. Atribusi sumber tetap ada pada lisensi, README aplikasi, footer halaman error, dan dokumentasi.

## Bagian yang dipertahankan

- Komponen UI yang dapat digunakan ulang: alert, avatar, badge, button, card, checkbox, dialog, dropdown, field, input, label, pagination, radio, select, sidebar, switch, table, textarea, video, dan komponen pendukung.
- Pembungkus bersama di `src/components/common/**`.
- Layout/navigasi: AdminLayout, AuthLayout, sidebar/header, penyedia tema, pengubah tema, dropdown notifikasi dan pengguna.
- Token tema Tailwind CSS 4, composable tema, dukungan RTL, utilitas class, dan helper formulir.
- Pustaka ikon layout, helper fokus, dan pembungkus Reka UI yang aksesibel.

## Bagian yang dihapus

- Halaman demo e-commerce, kalender, profil, showcase form/tabel/chart/elemen UI, blank page, dan halaman autentikasi demo.
- Komposisi demo pada `src/components/main/**` dan `src/components/others/**`.
- Data palsu order, metrik, pelanggan, produk, event, notifikasi, identitas pengguna, dan skema autentikasi demo.
- Aset demo seperti logo TailAdmin, gambar produk/pengguna, thumbnail, koleksi negara/bendera, dan ilustrasi yang tidak digunakan (komponen 404 dipertahankan).
- Metadata upstream seperti direktori `.git`, lockfile npm, README/banner sumber, dan konfigurasi editor duplikat.

## Pembersihan dependensi

Dependensi yang hanya dipakai halaman demo dan terbukti tidak lagi digunakan telah dihapus, termasuk FullCalendar, ApexCharts, jsVectorMap, Flatpickr, temporal-polyfill, plugin Tailwind yang tidak dipakai, dan Sass embedded. CSS terkait juga dibersihkan.

## Alasan kompatibilitas versi

- Vite 6 dan plugin Vue 5 dipertahankan agar sesuai dengan konfigurasi template yang diperiksa.
- TypeScript 5.7 dan `vue-tsc` dipertahankan karena telah sesuai dengan toolchain sumber; TypeScript 7 belum diverifikasi dengan template ini.
- Vue Router 4 dan `tailwind-merge` 2 dipertahankan sesuai API yang digunakan.
- ESLint diperbarui ke lini 10 dengan konfigurasi Vue yang mendukungnya.
- Paket lain mengikuti rentang stabil kompatibel dalam `pnpm-lock.yaml`.

Lockfile adalah sumber kebenaran versi aktual; angka di atas merupakan catatan keputusan pada saat integrasi.

## Pengelolaan paket

Workspace root `pnpm-workspace.yaml` mencakup `apps/dashboard` dan `packages/*`. Skrip tersedia pada `package.json` root maupun aplikasi. Gunakan pnpm; lockfile resmi berada di root sebagai `pnpm-lock.yaml`. Skrip build `esbuild` yang dibutuhkan Vite diizinkan secara eksplisit.

## Integrasi FALA

Rute/tampilan yang tersedia: setup PIN, masuk, overview, percakapan/chat, memori, kepribadian, perilaku, penyedia, tugas, dan sistem/audit. Klien API di `src/api/` menggunakan `/api/v1`; Vite mem-proxy `/api` ke `http://127.0.0.1:8080`. Store autentikasi berada di `src/stores/auth.ts`; cookie sesi backend tetap HttpOnly.

## Batasan

Dropdown notifikasi masih berupa UI template tanpa sumber data backend. Pemilih bahasa hanya mengubah arah RTL/LTR untuk pengujian, bukan sistem lokalisasi penuh. Pembaruan template upstream harus ditinjau manual.
