# Integrasi Templat Dashboard

## Atribusi

- Proyek upstream: [TailAdmin Vue Free](https://github.com/TailAdmin/vue-tailwind-admin-dashboard)
- Commit upstream yang diperiksa: `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce` (`main`, 23 Desember 2026)
- Versi `package.json` upstream: `2.5.1`
- Saat pemeriksaan tidak tersedia tag atau rilis GitHub, sehingga branch `main` digunakan sebagai sumber stabil terbaru.
- Lisensi: MIT. Pemberitahuan hak cipta dan izin asli dipertahankan di `apps/dashboard/LICENSE`.

Branding FALA (logo, favicon, metadata, dan teks netral workspace/header) menggantikan branding TailAdmin. Atribusi tetap dicantumkan pada lisensi, README paket, footer halaman kesalahan, dan dokumentasi.

## Bagian upstream yang dipertahankan

- Primitive UI yang dapat digunakan ulang di `src/components/ui/**`: alert, avatar, badge, button, button-group, card, checkbox, collapsible, combobox, dialog, dropdown-menu, field, file-input, input, input-group, label, pagination, radio-group, scroll-area, select, sidebar, switch, table, textarea, dan video.
- Pembungkus bersama di `src/components/common/**`: `ComponentCard`, `PageBreadcrumb`, dan `CommonGridShape`.
- Layout dan navigasi: `AdminLayout`, `AuthLayout`, sidebar/header, penyedia sidebar, penyedia tema, pengubah tema, dropdown notifikasi, dan dropdown pengguna.
- Sistem tema: token desain Tailwind CSS 4, `useTheme`, dukungan RTL melalui `useRTL`, utilitas `cn`, helper fokus, validasi formulir, dan helper view model.
- Pustaka ikon layout, komponen halaman 404, pengubah tema autentikasi, divider, serta perilaku layout yang dapat digunakan ulang seperti sidebar, dropdown, dialog, select, dan combobox berbasis Reka UI.

## Bagian upstream yang dihapus

- Halaman demo: dashboard e-commerce, kalender, profil, showcase formulir, tabel, grafik, elemen UI, halaman kosong, dan halaman sign-in/sign-up demo.
- Folder komposisi khusus demo seperti `src/components/main/**` dan `src/components/others/**`.
- Data bisnis/pribadi palsu: pesanan, metrik, pelanggan, produk, event, notifikasi, identitas pengguna, dan skema formulir autentikasi demo.
- Aset demo seperti logo merek, gambar kartu/produk/pengguna/tugas, carousel/chat, negara/bendera, thumbnail video, ilustrasi tambahan, dan logo TailAdmin (diganti aset FALA; komponen 404 dipertahankan).
- Metadata repositori upstream: direktori `.git` bersarang, `package-lock.json`, README/banner upstream, pengaturan VS Code upstream, serta konfigurasi editor/Git duplikat.

## Pembersihan dependensi

Dependensi berikut dihapus setelah impor dan referensinya diperiksa: FullCalendar, ApexCharts, jsVectorMap, flatpickr, temporal-polyfill, plugin Tailwind forms/typography yang tidak dipakai, dan sass-embedded. Bagian CSS untuk pustaka tersebut juga dihapus dari `src/assets/main.css`.

## Batas versi dan alasan

- Vite 6 dan plugin Vue 5.x dipertahankan agar sesuai dengan konfigurasi templat. Peningkatan mayor tidak dilakukan tanpa peningkatan plugin dan konfigurasi secara bersamaan.
- TypeScript 5.7 dan `vue-tsc` dipertahankan mengikuti toolchain upstream; TypeScript 7 belum diverifikasi pada templat ini.
- vue-router 4 dan tailwind-merge 2 dipertahankan untuk kompatibilitas API helper `cn`.
- ESLint 10 dan eslint-plugin-vue 10 digunakan menggantikan ESLint 9 yang usang. `eslint.config.ts` dikecualikan dari daftar include `tsconfig.node.json` agar `vue-tsc --build` stabil; ESLint tetap memuat konfigurasi melalui jiti.
- Dependensi lain mengikuti versi stabil kompatibel yang terkunci di `pnpm-lock.yaml`.

## Konversi package manager

- Workspace root `pnpm-workspace.yaml` mencakup `apps/dashboard` dan `packages/*`.
- `package.json` root menyediakan skrip praktis; skrip Dashboard dapat dijalankan dari root atau melalui `pnpm --dir apps/dashboard`.
- `package-lock.json` dan `yarn.lock` tidak digunakan. Lockfile berada di root sebagai `pnpm-lock.yaml`.
- `pnpm-workspace.yaml` secara eksplisit mengizinkan skrip postinstall `esbuild` yang dibutuhkan Vite.

## Integrasi FALA saat ini

- Rute/halaman: sign-in, setup PIN, overview, percakapan/chat, memori, kepribadian, perilaku, penyedia, tugas, dan sistem/audit.
- Klien API di `src/api/` memanggil `/api/v1` pada origin yang sama. Server pengembangan Vite meneruskan `/api` ke `http://127.0.0.1:8080`.
- Status autentikasi berada di `src/stores/auth.ts`. Penjaga router mengarahkan pengguna yang belum terautentikasi ke setup atau sign-in, sementara cookie sesi tetap HttpOnly di backend.
- Navigasi sidebar mencakup halaman FALA yang sudah tersedia.

## Batasan saat ini

- Dropdown notifikasi masih berupa UI templat dan belum memiliki sumber data backend.
- Pemilih bahasa di header hanya mengubah arah RTL/LTR untuk pengujian templat; ini bukan sistem lokalisasi lengkap.
- Ketersediaan halaman Dashboard tidak dengan sendirinya membuktikan alur browser end-to-end telah diuji.
