# Infrastruktur FALA

Direktori ini disiapkan untuk catatan infrastruktur lokal dan konfigurasi deployment di masa mendatang.

## Keadaan saat ini

- Belum ada Docker Compose, reverse proxy, atau definisi container.
- PostgreSQL 18.7 dipasang secara native oleh pengembang dan tidak dikelola repositori ini.
- Go Core, Python AI Runtime, dan Vue Dashboard dijalankan langsung pada mesin lokal.
- Jangan menambahkan Redis, Kafka, Kubernetes, atau infrastruktur lain tanpa kebutuhan nyata dan persetujuan.

## PostgreSQL lokal

Gunakan layanan PostgreSQL native yang sudah ada. Jangan menginisialisasi klaster lain atau mengubah konfigurasi sistem. Jangan menganggap role/basis data FALA sudah tersedia.

Dokumentasi menggunakan `fala_app` sebagai contoh role non-superuser dan `fala` sebagai contoh basis data. Periksa keadaan aktual sebagai administrator sebelum membuat objek. Lihat [Panduan Pengembangan Lokal](../docs/development/setup.md). Jangan commit kredensial; atur kata sandi interaktif dengan `\\password` dan simpan URL koneksi hanya pada berkas `.env` lokal.

## Keputusan terbuka

Topologi deployment akhir—misalnya container di belakang Nginx—belum diputuskan. Jangan menganggapnya sebagai implementasi saat ini.
