# Dashboard FALA

## Peran

Dashboard adalah antarmuka web untuk pemilik FALA. Aplikasi ini menyediakan halaman percakapan dan pengelolaan melalui API Go Core.

Dashboard bukan penyimpanan utama dan bukan otoritas kebijakan. Autentikasi, otorisasi, dan aturan domain tetap diputuskan oleh Core.

## Teknologi

Vue 3, Vite, TypeScript, Tailwind CSS 4, Vue Router, dan pnpm workspace.

## Tampilan yang tersedia

Setup PIN/masuk, overview, percakapan/chat, memori, kepribadian, perilaku, penyedia model, tugas, dan sistem/audit.

Klien API di `src/api/` menggunakan origin sama `/api/v1`. Pada pengembangan lokal, Vite meneruskan `/api` ke `http://127.0.0.1:8080`. Cookie sesi dikelola backend dan tetap HttpOnly.

## Menjalankan

Dari root repositori:

```bash
pnpm install
pnpm dev:dashboard
```

Pemeriksaan:

```bash
pnpm --dir apps/dashboard type-check
pnpm --dir apps/dashboard lint
pnpm --dir apps/dashboard build
```

## Asal template dan lisensi

Dashboard menggunakan komponen terpilih dari [TailAdmin Vue Free](https://github.com/TailAdmin/vue-tailwind-admin-dashboard), commit sumber `a1a5d44d5bf2ff2f3a97b93a44d28882e29547ce`, versi `2.5.1`.

Lisensi MIT asli dan pemberitahuan hak cipta dipertahankan pada [LICENSE](./LICENSE). Halaman demo, data palsu, dan dependensi yang tidak digunakan telah dibersihkan. Atribusi TailAdmin tetap dipertahankan sesuai lisensi. Lihat [dokumentasi integrasi dashboard](../../docs/development/dashboard.md).
